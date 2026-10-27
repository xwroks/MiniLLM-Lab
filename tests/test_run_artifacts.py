"""运行产物唯一性与生命周期测试。"""

from __future__ import annotations

import json
import sys
import tempfile
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def test_run_directories_are_unique_and_atomic_json_is_preserved():
    from llm_lab.training.artifacts import RunArtifacts

    with tempfile.TemporaryDirectory() as directory:
        first = RunArtifacts.create(directory, "sft")
        second = RunArtifacts.create(directory, "sft")
        assert first.run_id != second.run_id and first.path != second.path
        first.write_json("resolved_config.json", {"value": 1})
        assert json.loads((first.path / "resolved_config.json").read_text("utf-8")) == {"value": 1}
        assert not list(first.path.glob("*.tmp"))


def test_lifecycle_records_failure_interrupt_and_environment():
    from llm_lab.training.artifacts import RunArtifacts

    with tempfile.TemporaryDirectory() as directory:
        failed = RunArtifacts.create(directory, "dpo")
        try:
            with failed:
                raise ValueError("bad input")
        except ValueError:
            pass
        summary = json.loads((failed.path / "summary.json").read_text("utf-8"))
        assert summary["status"] == "failed" and summary["error_type"] == "ValueError"
        environment = json.loads((failed.path / "environment.json").read_text("utf-8"))
        # git 存在性跟随实际仓库状态:仓库存在时必须记录真实 commit 且 dirty 为布尔
        if (ROOT_DIR / ".git").exists():
            assert environment["git"]["available"] is True
            assert environment["git"]["commit"] and isinstance(environment["git"]["dirty"], bool)
        else:
            assert environment["git"]["available"] is False

        interrupted = RunArtifacts.create(directory, "pretrain")
        try:
            with interrupted:
                raise KeyboardInterrupt()
        except KeyboardInterrupt:
            pass
        summary = json.loads((interrupted.path / "summary.json").read_text("utf-8"))
        assert summary["status"] == "interrupted"


if __name__ == "__main__":
    tests = [
        test_run_directories_are_unique_and_atomic_json_is_preserved,
        test_lifecycle_records_failure_interrupt_and_environment,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} run artifact tests")
