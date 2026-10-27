"""十秒对齐遥测汇总和有界查询。"""

from __future__ import annotations

import json
from datetime import datetime, timezone

from llm_lab.console.telemetry.models import TelemetrySample

from .database import Database


class TelemetryRepository:
    def __init__(self, database: Database):
        self.database = database

    def insert(self, sample: TelemetrySample) -> None:
        timestamp = sample.occurred_at.timestamp()
        bucket = int(timestamp // 10) * 10
        bucket_start = datetime.fromtimestamp(bucket, tz=timezone.utc).isoformat()
        with self.database.transaction() as connection:
            existing = connection.execute(
                "SELECT metrics_json FROM telemetry_rollups WHERE scope=? AND scope_id=? AND bucket_start=?",
                (sample.scope, sample.scope_id, bucket_start),
            ).fetchone()
            payload = (
                json.loads(existing["metrics_json"])
                if existing
                else {"count": 0, "metrics": {}, "capabilities": []}
            )
            count = int(payload["count"])
            for name, value in sample.metrics.items():
                if value is None:
                    continue
                current = payload["metrics"].get(name)
                numeric = float(value)
                if current is None:
                    payload["metrics"][name] = {
                        "min": numeric,
                        "max": numeric,
                        "mean": numeric,
                        "last": numeric,
                    }
                else:
                    current["min"] = min(current["min"], numeric)
                    current["max"] = max(current["max"], numeric)
                    current["mean"] = (current["mean"] * count + numeric) / (count + 1)
                    current["last"] = numeric
            payload["count"] = count + 1
            payload["capabilities"] = sorted(set(payload["capabilities"]) | sample.capabilities)
            connection.execute(
                "INSERT INTO telemetry_rollups(scope, scope_id, bucket_start, metrics_json) VALUES(?,?,?,?) "
                "ON CONFLICT(scope,scope_id,bucket_start) DO UPDATE SET metrics_json=excluded.metrics_json",
                (
                    sample.scope,
                    sample.scope_id,
                    bucket_start,
                    json.dumps(payload, ensure_ascii=False),
                ),
            )

    def query(
        self,
        scope: str,
        scope_id: str,
        *,
        start: datetime | None,
        end: datetime | None,
        max_points: int = 600,
    ) -> list[TelemetrySample]:
        clauses = ["scope = ?", "scope_id = ?"]
        parameters: list[object] = [scope, scope_id]
        if start is not None:
            clauses.append("bucket_start >= ?")
            parameters.append(start.isoformat())
        if end is not None:
            clauses.append("bucket_start <= ?")
            parameters.append(end.isoformat())
        with self.database.connect() as connection:
            rows = connection.execute(
                f"SELECT * FROM telemetry_rollups WHERE {' AND '.join(clauses)} ORDER BY bucket_start",
                parameters,
            ).fetchall()
        samples = []
        for row in rows:
            payload = json.loads(row["metrics_json"])
            samples.append(
                TelemetrySample(
                    occurred_at=datetime.fromisoformat(row["bucket_start"]),
                    scope=scope,
                    scope_id=scope_id,
                    metrics={name: values["last"] for name, values in payload["metrics"].items()},
                    capabilities=set(payload.get("capabilities", [])),
                )
            )
        if len(samples) <= max_points:
            return samples
        indexes = (
            sorted(
                {
                    round(index * (len(samples) - 1) / (max_points - 1))
                    for index in range(max_points)
                }
            )
            if max_points > 1
            else [len(samples) - 1]
        )
        return [samples[index] for index in indexes]
