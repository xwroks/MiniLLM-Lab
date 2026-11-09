from __future__ import annotations

import subprocess
import sys

import pytest

from llm_lab.console.artifacts.indexer import ArtifactIndexer
from llm_lab.console.store.database import Database


def test_indexer_classifies_known_files_without_deserializing_checkpoint(tmp_path):
    checkpoints = tmp_path / "checkpoints"
    runs = tmp_path / "runs" / "run-1"
    checkpoints.mkdir()
    runs.mkdir(parents=True)
    (checkpoints / "latest.pth").write_bytes(b"not-loaded-by-indexer")
    (runs / "metrics.json").write_text('{"loss": 1.0}', encoding="utf-8")
    database = Database(tmp_path / "state.sqlite3")
    database.migrate()

    records = ArtifactIndexer(
        database, {"checkpoints": checkpoints, "runs": tmp_path / "runs"}
    ).scan()

    assert {record.kind for record in records} == {"checkpoint", "json"}
    assert all(record.fingerprint for record in records)


def test_fingerprint_cache_reuses_until_file_changes(tmp_path):
    """同 (size, mtime) 不重读文件;文件变更后键失效,必须重算指纹。"""
    checkpoints = tmp_path / "checkpoints"
    checkpoints.mkdir()
    target = checkpoints / "latest.pth"
    target.write_bytes(b"first-version")
    database = Database(tmp_path / "state.sqlite3")
    database.migrate()

    indexer = ArtifactIndexer(database, {"checkpoints": checkpoints})
    first = indexer.scan()[0].fingerprint
    again = indexer.scan()[0].fingerprint  # 未变更:命中缓存
    assert again == first

    target.write_bytes(b"first-version-and-more-bytes")  # 尺寸变化 → 键失效
    changed = indexer.scan()[0].fingerprint
    assert changed != first
    assert changed is not None
    # 每个路径只保留最新一版：反复改写不会把缓存做成「一版一键」而涨满
    from llm_lab.console.artifacts.indexer import ArtifactIndexer as _Indexer

    assert sum(1 for key in _Indexer._FINGERPRINT_CACHE if key == str(target.resolve())) == 1


def test_indexer_ignores_temporary_checkpoint_files(tmp_path):
    checkpoints = tmp_path / "checkpoints"
    checkpoints.mkdir()
    completed = checkpoints / "latest.pth"
    temporary = checkpoints / ".latest.pth.tmp"
    completed.write_bytes(b"completed-checkpoint")
    temporary.write_bytes(b"checkpoint-still-being-written")
    database = Database(tmp_path / "state.sqlite3")
    database.migrate()

    records = ArtifactIndexer(database, {"checkpoints": checkpoints}).scan()

    assert {record.canonical_path for record in records} == {str(completed.resolve())}


def test_indexer_prunes_files_deleted_outside_the_console(tmp_path):
    runs = tmp_path / "runs"
    runs.mkdir()
    target = runs / "metrics.json"
    target.write_text('{"loss": 1.0}', encoding="utf-8")
    database = Database(tmp_path / "state.sqlite3")
    database.migrate()
    indexer = ArtifactIndexer(database, {"runs": runs})

    assert [record.name for record in indexer.scan()] == ["metrics.json"]

    target.unlink()

    assert indexer.scan() == []
    assert indexer.list() == []


def test_indexer_does_not_follow_links_outside_the_root(tmp_path):
    outside = tmp_path / "outside"
    outside.mkdir()
    (outside / "secret.txt").write_text("OUTSIDE", encoding="utf-8")
    runs = tmp_path / "runs"
    runs.mkdir()
    link = runs / "linked"
    if sys.platform == "win32":
        created = subprocess.run(
            ["cmd", "/c", "mklink", "/J", str(link), str(outside)],
            capture_output=True,
            text=True,
        )
        if created.returncode != 0:
            pytest.skip("当前环境不允许创建目录联接")
    else:
        try:
            link.symlink_to(outside, target_is_directory=True)
        except OSError:
            pytest.skip("当前环境不允许创建符号链接")

    database = Database(tmp_path / "state.sqlite3")
    database.migrate()
    records = ArtifactIndexer(database, {"runs": runs}).scan()

    assert records == []
