"""本机任务资源租约。"""

from __future__ import annotations

import sqlite3
import uuid
from dataclasses import dataclass
from datetime import datetime, timezone

from llm_lab.console.domain.models import ResourceClass
from llm_lab.console.store.database import Database


@dataclass(frozen=True)
class Lease:
    task_id: str
    resource_class: ResourceClass
    token: str
    persistent: bool


class ResourceArbiter:
    def __init__(self, database: Database):
        self.database = database

    def try_acquire(
        self,
        task_id: str,
        resource_class: ResourceClass,
    ) -> Lease | None:
        token = str(uuid.uuid4())
        if resource_class is ResourceClass.LIGHTWEIGHT:
            return Lease(task_id, resource_class, token, False)

        try:
            with self.database.transaction() as connection:
                connection.execute(
                    "INSERT INTO resource_leases "
                    "(resource_class, task_id, token, acquired_at) "
                    "VALUES (?, ?, ?, ?)",
                    (
                        resource_class.value,
                        task_id,
                        token,
                        datetime.now(timezone.utc).isoformat(),
                    ),
                )
        except sqlite3.IntegrityError:
            return None
        return Lease(task_id, resource_class, token, True)

    def release(self, lease: Lease) -> bool:
        if not lease.persistent:
            return True
        with self.database.transaction() as connection:
            cursor = connection.execute(
                "DELETE FROM resource_leases "
                "WHERE resource_class = ? AND task_id = ? AND token = ?",
                (
                    lease.resource_class.value,
                    lease.task_id,
                    lease.token,
                ),
            )
            return cursor.rowcount == 1

    def lease_for_task(self, task_id: str, resource_class: ResourceClass) -> Lease:
        if resource_class is ResourceClass.LIGHTWEIGHT:
            return Lease(task_id, resource_class, "reconciled-lightweight", False)
        with self.database.connect() as connection:
            row = connection.execute(
                "SELECT token FROM resource_leases WHERE resource_class=? AND task_id=?",
                (resource_class.value, task_id),
            ).fetchone()
        if row is None:
            acquired = self.try_acquire(task_id, resource_class)
            if acquired is None:
                raise RuntimeError("无法恢复任务资源租约")
            return acquired
        return Lease(task_id, resource_class, row["token"], True)

    def release_for_task(self, task_id: str) -> None:
        with self.database.transaction() as connection:
            connection.execute("DELETE FROM resource_leases WHERE task_id=?", (task_id,))
