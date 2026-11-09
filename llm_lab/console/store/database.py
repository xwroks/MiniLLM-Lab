"""SQLite 连接和迁移。"""

from __future__ import annotations

import sqlite3
from contextlib import contextmanager
from datetime import datetime, timezone
from pathlib import Path

from .schema import MIGRATIONS


class Database:
    _wal_initialized: set[str] = set()

    def __init__(self, path: str | Path):
        self.path = Path(path)

    @contextmanager
    def connect(self):
        """打开连接并在退出时关闭。

        用 contextmanager 而不是直接返回 Connection：`with connection:` 只
        负责提交/回滚，不会关闭连接；在 Windows 上长期运行会积累句柄。
        WAL 只需对每个数据库文件设置一次，反复执行 `PRAGMA journal_mode`
        会在并发连接下制造不必要的写锁竞争。
        """
        self.path.parent.mkdir(parents=True, exist_ok=True)
        connection = sqlite3.connect(
            self.path,
            timeout=5,
            isolation_level=None,
        )
        connection.row_factory = sqlite3.Row
        connection.execute("PRAGMA foreign_keys=ON")
        key = str(self.path.resolve(strict=False))
        if key not in self._wal_initialized:
            connection.execute("PRAGMA journal_mode=WAL")
            self._wal_initialized.add(key)
        try:
            yield connection
        finally:
            connection.close()

    @contextmanager
    def transaction(self):
        with self.connect() as connection:
            connection.execute("BEGIN IMMEDIATE")
            try:
                yield connection
            except BaseException:
                connection.rollback()
                raise
            else:
                connection.commit()

    def migrate(self) -> None:
        with self.transaction() as connection:
            connection.execute(
                "CREATE TABLE IF NOT EXISTS schema_migrations "
                "(version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)"
            )
            applied = {
                row["version"]
                for row in connection.execute("SELECT version FROM schema_migrations")
            }
            for version, sql in MIGRATIONS:
                if version in applied:
                    continue
                connection.executescript(sql)
                connection.execute(
                    "INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)",
                    (version, datetime.now(timezone.utc).isoformat()),
                )
