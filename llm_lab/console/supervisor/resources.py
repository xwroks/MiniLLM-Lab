"""本机任务资源租约。

租约带 TTL：worker 崩溃或控制面重启时，没有人会调用 release，
无 TTL 的租约会把这个资源类永久占住，同类任务全部无法派发。
活跃任务的租约由调度循环周期性续约；超过 TTL 没有续约的租约
视为孤儿，可以被安全回收（Reconciler 启动时也会显式清理一次）。
"""

from __future__ import annotations

import sqlite3
import uuid
from dataclasses import dataclass
from datetime import datetime, timedelta, timezone

from llm_lab.console.domain.models import ResourceClass
from llm_lab.console.store.database import Database


@dataclass(frozen=True)
class Lease:
    task_id: str
    resource_class: ResourceClass
    token: str
    persistent: bool


class ResourceArbiter:
    # 宽松值：调度 tick 每 50ms 续约一次，90s 意味着 worker 进程被
    # 外部强杀 90 秒后租约必定可回收；太快会在系统挂起误杀。
    LEASE_TTL_SECONDS = 90.0

    def __init__(self, database: Database):
        self.database = database

    @staticmethod
    def _now() -> datetime:
        return datetime.now(timezone.utc)

    def try_acquire(
        self,
        task_id: str,
        resource_class: ResourceClass,
    ) -> Lease | None:
        token = str(uuid.uuid4())
        if resource_class is ResourceClass.LIGHTWEIGHT:
            return Lease(task_id, resource_class, token, False)

        now = self._now()
        expires = (now + timedelta(seconds=self.LEASE_TTL_SECONDS)).isoformat()
        try:
            with self.database.transaction() as connection:
                # 先回收过期租约（孤儿），再决定是否还能发新租约
                connection.execute(
                    "DELETE FROM resource_leases WHERE expires_at <= ?",
                    (now.isoformat(),),
                )
                row = connection.execute(
                    "SELECT task_id, token FROM resource_leases "
                    "WHERE resource_class = ?",
                    (resource_class.value,),
                ).fetchone()
                if row is not None:
                    return None
                connection.execute(
                    "INSERT INTO resource_leases "
                    "(resource_class, task_id, token, acquired_at, expires_at) "
                    "VALUES (?, ?, ?, ?, ?)",
                    (
                        resource_class.value,
                        task_id,
                        token,
                        now.isoformat(),
                        expires,
                    ),
                )
        except sqlite3.IntegrityError:
            # 并发竞争兜底：另一个连接在同一瞬间持有了该类租约
            return None
        return Lease(task_id, resource_class, token, True)

    def renew(self, lease: Lease) -> bool:
        """活跃租约续期；返回 False 表示租约已被回收（token 不存在）。"""
        if not lease.persistent:
            return True
        expires = (
            self._now() + timedelta(seconds=self.LEASE_TTL_SECONDS)
        ).isoformat()
        with self.database.transaction() as connection:
            cursor = connection.execute(
                "UPDATE resource_leases SET expires_at = ? "
                "WHERE token = ? AND task_id = ?",
                (expires, lease.token, lease.task_id),
            )
            return cursor.rowcount == 1

    def purge_expired(self) -> int:
        """显式清理过期租约（Reconciler 启动 / 需要时调用）。"""
        now_iso = self._now().isoformat()
        with self.database.transaction() as connection:
            cursor = connection.execute(
                "DELETE FROM resource_leases WHERE expires_at <= ?",
                (now_iso,),
            )
            return cursor.rowcount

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
        """对账恢复路径：按 (class, task_id) 查回已持有租约并续期。"""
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
        renewed = Lease(task_id, resource_class, row["token"], True)
        self.renew(renewed)
        return renewed

    def release_for_task(self, task_id: str) -> None:
        with self.database.transaction() as connection:
            connection.execute("DELETE FROM resource_leases WHERE task_id=?", (task_id,))
