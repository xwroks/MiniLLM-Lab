from __future__ import annotations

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
