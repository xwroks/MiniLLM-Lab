"""控制台任务与事件仓储。"""

from __future__ import annotations

import json
import sqlite3
import uuid
from dataclasses import dataclass
from datetime import datetime, timezone
from typing import Any

from llm_lab.console.domain.models import TaskSpec, TaskState

from .database import Database


def _now() -> str:
    return datetime.now(timezone.utc).isoformat()


class IdempotencyConflict(ValueError):
    """同一个 Idempotency-Key 被用于不同的任务请求。"""


@dataclass(frozen=True)
class TaskRecord:
    id: str
    type: str
    display_name: str
    state: TaskState
    resource_class: str
    spec: dict[str, Any]
    run_id: str | None
    created_at: str
    updated_at: str


@dataclass(frozen=True)
class AttemptRecord:
    id: str
    task_id: str
    attempt_no: int
    pid: int | None = None
    process_identity: str | None = None


@dataclass(frozen=True)
class EventRecord:
    id: int
    task_id: str
    attempt_id: str
    sequence: int
    event_type: str
    level: str
    occurred_at: str
    payload: dict[str, Any]


class TaskRepository:
    def __init__(self, database: Database):
        self.database = database

    @staticmethod
    def _task(row: sqlite3.Row) -> TaskRecord:
        return TaskRecord(
            id=row["id"],
            type=row["type"],
            display_name=row["display_name"],
            state=TaskState(row["state"]),
            resource_class=row["resource_class"],
            spec=json.loads(row["spec_json"]),
            run_id=row["run_id"],
            created_at=row["created_at"],
            updated_at=row["updated_at"],
        )

    def create(self, spec: TaskSpec, idempotency_key: str) -> TaskRecord:
        if not idempotency_key.strip():
            raise ValueError("idempotency_key 不能为空")
        now = _now()
        task_id = str(uuid.uuid4())
        payload = spec.model_dump(mode="json")
        with self.database.transaction() as connection:
            try:
                connection.execute(
                    "INSERT INTO tasks "
                    "(id, type, display_name, state, resource_class, spec_json, "
                    "idempotency_key, created_at, updated_at) "
                    "VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
                    (
                        task_id,
                        spec.type,
                        spec.display_name,
                        TaskState.QUEUED.value,
                        spec.resource_class.value,
                        json.dumps(payload, ensure_ascii=False),
                        idempotency_key,
                        now,
                        now,
                    ),
                )
            except sqlite3.IntegrityError:
                row = connection.execute(
                    "SELECT * FROM tasks WHERE idempotency_key = ?",
                    (idempotency_key,),
                ).fetchone()
                if row is None:
                    raise
                # 幂等键必须绑定同一份请求：同键不同 body 若静默返回旧任务，
                # 调用方会以为自己创建了新任务，实际拿到的是别的东西。
                if row["type"] != spec.type or json.loads(row["spec_json"]) != payload:
                    raise IdempotencyConflict(
                        "同一 Idempotency-Key 不能用于不同的任务请求"
                    ) from None
                return self._task(row)
            row = connection.execute("SELECT * FROM tasks WHERE id = ?", (task_id,)).fetchone()
            return self._task(row)

    def get(self, task_id: str) -> TaskRecord:
        with self.database.connect() as connection:
            row = connection.execute("SELECT * FROM tasks WHERE id = ?", (task_id,)).fetchone()
        if row is None:
            raise KeyError(task_id)
        return self._task(row)

    def list(self) -> list[TaskRecord]:
        with self.database.connect() as connection:
            rows = connection.execute("SELECT * FROM tasks ORDER BY created_at, id").fetchall()
        return [self._task(row) for row in rows]

    def compare_and_set_state(
        self,
        task_id: str,
        expected: TaskState,
        target: TaskState,
    ) -> bool:
        with self.database.transaction() as connection:
            cursor = connection.execute(
                "UPDATE tasks SET state = ?, updated_at = ? WHERE id = ? AND state = ?",
                (target.value, _now(), task_id, expected.value),
            )
            return cursor.rowcount == 1

    def create_attempt(self, task_id: str) -> AttemptRecord:
        with self.database.transaction() as connection:
            number = connection.execute(
                "SELECT COALESCE(MAX(attempt_no), 0) + 1 FROM task_attempts WHERE task_id = ?",
                (task_id,),
            ).fetchone()[0]
            attempt_id = str(uuid.uuid4())
            connection.execute(
                "INSERT INTO task_attempts(id, task_id, attempt_no) VALUES (?, ?, ?)",
                (attempt_id, task_id, number),
            )
        return AttemptRecord(attempt_id, task_id, number)

    def latest_attempt(self, task_id: str) -> AttemptRecord | None:
        with self.database.connect() as connection:
            row = connection.execute(
                "SELECT * FROM task_attempts WHERE task_id = ? ORDER BY attempt_no DESC LIMIT 1",
                (task_id,),
            ).fetchone()
        if row is None:
            return None
        return AttemptRecord(
            id=row["id"],
            task_id=row["task_id"],
            attempt_no=row["attempt_no"],
            pid=row["pid"],
            process_identity=row["process_identity"],
        )

    def latest_attempt_result(self, task_id: str) -> dict[str, Any] | None:
        with self.database.connect() as connection:
            row = connection.execute(
                "SELECT result_json FROM task_attempts WHERE task_id = ? "
                "AND result_json IS NOT NULL ORDER BY attempt_no DESC LIMIT 1",
                (task_id,),
            ).fetchone()
        return json.loads(row["result_json"]) if row is not None else None

    def set_attempt_process(
        self,
        attempt_id: str,
        *,
        pid: int,
        process_identity: str,
        started_at: str,
    ) -> None:
        with self.database.transaction() as connection:
            connection.execute(
                "UPDATE task_attempts SET pid = ?, process_identity = ?, "
                "started_at = ? WHERE id = ?",
                (pid, process_identity, started_at, attempt_id),
            )

    def finish_attempt(
        self,
        attempt_id: str,
        *,
        exit_code: int | None,
        result: dict[str, Any],
    ) -> None:
        with self.database.transaction() as connection:
            connection.execute(
                "UPDATE task_attempts SET ended_at = ?, exit_code = ?, "
                "result_json = ? WHERE id = ?",
                (
                    _now(),
                    exit_code,
                    json.dumps(result, ensure_ascii=False),
                    attempt_id,
                ),
            )

    def append_event(
        self,
        task_id: str,
        attempt_id: str,
        sequence: int,
        event_type: str,
        level: str,
        payload: dict[str, Any],
        occurred_at: str | None = None,
    ) -> EventRecord:
        timestamp = occurred_at or _now()
        with self.database.transaction() as connection:
            # 先查后插：``INSERT OR IGNORE`` 遇到重复虽然不新增行，但会消耗
            # AUTOINCREMENT id，导致全局事件游标出现空洞。控制台重启后
            # 重放 events.jsonl 会触发大量重复插入，空洞会被前端误判成丢事件。
            existing = connection.execute(
                "SELECT * FROM events WHERE attempt_id = ? AND sequence = ?",
                (attempt_id, sequence),
            ).fetchone()
            if existing is not None:
                return self._event(existing)
            connection.execute(
                "INSERT INTO events "
                "(task_id, attempt_id, sequence, event_type, level, "
                "occurred_at, payload_json) VALUES (?, ?, ?, ?, ?, ?, ?)",
                (
                    task_id,
                    attempt_id,
                    sequence,
                    event_type,
                    level,
                    timestamp,
                    json.dumps(payload, ensure_ascii=False),
                ),
            )
            row = connection.execute(
                "SELECT * FROM events WHERE attempt_id = ? AND sequence = ?",
                (attempt_id, sequence),
            ).fetchone()
        return self._event(row)

    @staticmethod
    def _event(row: sqlite3.Row) -> EventRecord:
        return EventRecord(
            id=row["id"],
            task_id=row["task_id"],
            attempt_id=row["attempt_id"],
            sequence=row["sequence"],
            event_type=row["event_type"],
            level=row["level"],
            occurred_at=row["occurred_at"],
            payload=json.loads(row["payload_json"]),
        )

    def events_after(self, cursor: int, limit: int = 1000) -> list[EventRecord]:
        with self.database.connect() as connection:
            rows = connection.execute(
                "SELECT * FROM events WHERE id > ? ORDER BY id LIMIT ?",
                (cursor, limit),
            ).fetchall()
        return [self._event(row) for row in rows]

    def task_events_after(
        self,
        task_id: str,
        cursor: int,
        limit: int = 1000,
    ) -> list[EventRecord]:
        with self.database.connect() as connection:
            rows = connection.execute(
                "SELECT * FROM events WHERE task_id = ? AND id > ? ORDER BY id LIMIT ?",
                (task_id, cursor, limit),
            ).fetchall()
        return [self._event(row) for row in rows]

    def max_event_cursor(self) -> int:
        with self.database.connect() as connection:
            return int(connection.execute("SELECT COALESCE(MAX(id), 0) FROM events").fetchone()[0])

    def append_action(
        self,
        task_id: str,
        attempt_id: str | None,
        action: str,
    ) -> int:
        with self.database.transaction() as connection:
            revision = int(
                connection.execute(
                    "SELECT COALESCE(MAX(revision), 0) + 1 FROM task_actions WHERE task_id = ?",
                    (task_id,),
                ).fetchone()[0]
            )
            connection.execute(
                "INSERT INTO task_actions "
                "(task_id, attempt_id, action, revision, requested_at) "
                "VALUES (?, ?, ?, ?, ?)",
                (task_id, attempt_id, action, revision, _now()),
            )
            return revision
