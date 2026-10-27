"""去重、可恢复的本地告警存储。"""

from __future__ import annotations

import hashlib
import json
from dataclasses import dataclass
from datetime import datetime, timezone

from llm_lab.console.store.database import Database
from llm_lab.console.telemetry.models import TelemetrySample

from .rules import disk_alert


def _now() -> str:
    return datetime.now(timezone.utc).isoformat()


@dataclass(frozen=True)
class AlertRecord:
    id: str
    code: str
    severity: str
    state: str
    first_seen_at: str
    last_seen_at: str
    details: dict
    task_id: str | None = None


class AlertService:
    def __init__(self, database: Database):
        self.database = database

    def evaluate(self, value) -> None:
        if isinstance(value, TelemetrySample) and value.scope == "host":
            finding = disk_alert(value.metrics)
            if finding is None:
                self.resolve("disk_low", value.scope, value.scope_id)
                return
            severity, message = finding
            self.raise_alert(
                "disk_low",
                severity,
                value.scope,
                value.scope_id,
                {"message": message, "metrics": value.metrics},
            )

    def raise_alert(
        self, code: str, severity: str, scope: str, scope_id: str, details: dict
    ) -> AlertRecord:
        alert_id = hashlib.sha256(f"{code}|{scope}|{scope_id}".encode()).hexdigest()[:24]
        now = _now()
        enriched = {**details, "scope": scope, "scope_id": scope_id}
        with self.database.transaction() as connection:
            connection.execute(
                "INSERT INTO alerts(id, task_id, code, severity, state, first_seen_at, last_seen_at, details_json) "
                "VALUES(?,NULL,?,?, 'active',?,?,?) "
                "ON CONFLICT(id) DO UPDATE SET severity=excluded.severity, state='active', "
                "last_seen_at=excluded.last_seen_at, details_json=excluded.details_json",
                (alert_id, code, severity, now, now, json.dumps(enriched, ensure_ascii=False)),
            )
        return self.get(alert_id)

    def resolve(self, code: str, scope: str, scope_id: str) -> None:
        alert_id = hashlib.sha256(f"{code}|{scope}|{scope_id}".encode()).hexdigest()[:24]
        with self.database.transaction() as connection:
            connection.execute(
                "UPDATE alerts SET state='resolved', last_seen_at=? WHERE id=? AND state='active'",
                (_now(), alert_id),
            )

    def get(self, alert_id: str) -> AlertRecord:
        with self.database.connect() as connection:
            row = connection.execute("SELECT * FROM alerts WHERE id=?", (alert_id,)).fetchone()
        if row is None:
            raise KeyError(alert_id)
        return self._record(row)

    def active(self, code: str | None = None) -> list[AlertRecord]:
        query = "SELECT * FROM alerts WHERE state='active'"
        params = ()
        if code:
            query += " AND code=?"
            params = (code,)
        query += " ORDER BY last_seen_at DESC"
        with self.database.connect() as connection:
            rows = connection.execute(query, params).fetchall()
        return [self._record(row) for row in rows]

    def list(self) -> list[AlertRecord]:
        with self.database.connect() as connection:
            rows = connection.execute("SELECT * FROM alerts ORDER BY last_seen_at DESC").fetchall()
        return [self._record(row) for row in rows]

    @staticmethod
    def _record(row) -> AlertRecord:
        return AlertRecord(
            row["id"],
            row["code"],
            row["severity"],
            row["state"],
            row["first_seen_at"],
            row["last_seen_at"],
            json.loads(row["details_json"]),
            row["task_id"],
        )
