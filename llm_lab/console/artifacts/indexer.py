"""只读取文件元数据和字节指纹的产物索引器。"""

from __future__ import annotations

import hashlib
import json
import os
from collections import OrderedDict
from collections.abc import Mapping
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

from llm_lab.console.store.database import Database

_TEXT_KINDS = {
    ".json": "json",
    ".jsonl": "jsonl",
    ".csv": "csv",
    ".txt": "text",
    ".log": "log",
    ".yaml": "yaml",
    ".yml": "yaml",
    ".md": "markdown",
}


@dataclass(frozen=True)
class ArtifactRecord:
    id: str
    task_id: str | None
    kind: str
    canonical_path: str
    fingerprint: str | None
    metadata: dict[str, Any]
    observed_at: str

    @property
    def name(self) -> str:
        return Path(self.canonical_path).name


def _fingerprint(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for block in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(block)
    return digest.hexdigest()


class ArtifactIndexer:
    # 指纹缓存：每个路径只保留最新一版 {path: (size, mtime_ns, fingerprint)}，
    # 命中时移到队尾，超限从队首淘汰（LRU）。不用 (path,size,mtime) 当键：
    # 持续追加的 events.jsonl/日志每轮都会产生新键，旧键永不淘汰，涨满后
    # 只能整表清空——恰好让所有大 checkpoint 周期性重算 sha256。
    # 口径取舍：size+mtime_ns 相同的改写（如保留时间戳的备份还原）不会被发现。
    _FINGERPRINT_CACHE: OrderedDict[str, tuple[int, int, str]] = OrderedDict()
    _CACHE_LIMIT = 4096

    def __init__(self, database: Database, roots: Mapping[str, str | Path]):
        self.database = database
        self.roots = {
            alias: Path(path).resolve(strict=False) for alias, path in roots.items()
        }

    @classmethod
    def _cached_fingerprint(cls, path: Path, stat: os.stat_result) -> str:
        key = str(path)
        cached = cls._FINGERPRINT_CACHE.get(key)
        if (
            cached is not None
            and cached[0] == stat.st_size
            and cached[1] == stat.st_mtime_ns
        ):
            cls._FINGERPRINT_CACHE.move_to_end(key)
            return cached[2]
        value = _fingerprint(path)
        cls._FINGERPRINT_CACHE[key] = (stat.st_size, stat.st_mtime_ns, value)
        cls._FINGERPRINT_CACHE.move_to_end(key)
        while len(cls._FINGERPRINT_CACHE) > cls._CACHE_LIMIT:
            cls._FINGERPRINT_CACHE.popitem(last=False)
        return value

    def scan(self) -> list[ArtifactRecord]:
        records: list[ArtifactRecord] = []
        for alias, root in self.roots.items():
            if not root.exists():
                continue
            for path in sorted(item for item in root.rglob("*") if item.is_file()):
                if path.suffix.lower() == ".tmp":
                    continue
                canonical = path.resolve(strict=True)
                suffix = canonical.suffix.lower()
                kind = (
                    "checkpoint"
                    if alias == "checkpoints" and suffix in {".pt", ".pth", ".safetensors"}
                    else _TEXT_KINDS.get(suffix, "binary")
                )
                stat = canonical.stat()
                artifact_id = hashlib.sha256(str(canonical).encode("utf-8")).hexdigest()[:24]
                record = ArtifactRecord(
                    id=artifact_id,
                    task_id=None,
                    kind=kind,
                    canonical_path=str(canonical),
                    fingerprint=self._cached_fingerprint(canonical, stat),
                    metadata={
                        "root": alias,
                        "name": canonical.name,
                        "size": stat.st_size,
                        "modified_at": stat.st_mtime,
                    },
                    observed_at=datetime.now(timezone.utc).isoformat(),
                )
                self._upsert(record)
                records.append(record)
        return records

    def _upsert(self, record: ArtifactRecord) -> None:
        with self.database.transaction() as connection:
            connection.execute(
                "INSERT INTO artifact_index "
                "(id, task_id, kind, canonical_path, fingerprint, metadata_json, observed_at) "
                "VALUES (?, ?, ?, ?, ?, ?, ?) "
                "ON CONFLICT(canonical_path) DO UPDATE SET kind=excluded.kind, "
                "fingerprint=excluded.fingerprint, metadata_json=excluded.metadata_json, "
                "observed_at=excluded.observed_at",
                (
                    record.id,
                    record.task_id,
                    record.kind,
                    record.canonical_path,
                    record.fingerprint,
                    json.dumps(record.metadata, ensure_ascii=False),
                    record.observed_at,
                ),
            )

    def list(self, kind: str | None = None) -> list[ArtifactRecord]:
        query = "SELECT * FROM artifact_index"
        parameters: tuple[Any, ...] = ()
        if kind is not None:
            query += " WHERE kind = ?"
            parameters = (kind,)
        query += " ORDER BY observed_at DESC, id"
        with self.database.connect() as connection:
            rows = connection.execute(query, parameters).fetchall()
        return [self._record(row) for row in rows]

    def get(self, artifact_id: str) -> ArtifactRecord:
        with self.database.connect() as connection:
            row = connection.execute(
                "SELECT * FROM artifact_index WHERE id = ?", (artifact_id,)
            ).fetchone()
        if row is None:
            raise KeyError(artifact_id)
        return self._record(row)

    def remove(self, artifact_id: str) -> None:
        with self.database.transaction() as connection:
            connection.execute("DELETE FROM artifact_index WHERE id = ?", (artifact_id,))

    @staticmethod
    def _record(row) -> ArtifactRecord:
        return ArtifactRecord(
            id=row["id"],
            task_id=row["task_id"],
            kind=row["kind"],
            canonical_path=row["canonical_path"],
            fingerprint=row["fingerprint"],
            metadata=json.loads(row["metadata_json"]),
            observed_at=row["observed_at"],
        )
