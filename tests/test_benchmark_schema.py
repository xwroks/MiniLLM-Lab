"""可重复资源基准结构测试。"""

from __future__ import annotations

import json
import sys
import tempfile
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def test_cpu_benchmark_writes_versioned_complete_schema():
    from llm_lab.evaluation.benchmark import run_benchmark

    calls = []
    with tempfile.TemporaryDirectory() as directory:
        result = run_benchmark(
            lambda: calls.append(1) or 8,
            output_path=Path(directory) / "benchmark.json",
            profile="minimal",
            model_parameters=123,
            sequence_length=16,
            micro_batch=1,
            effective_batch=8,
            warmup_steps=2,
            measured_steps=3,
            device="cpu",
            toggles={"amp": False, "length_bucketing": True},
        )
        assert len(calls) == 5
        assert result["schema_version"] == 1 and result["available"] is True
        assert result["metrics"]["tokens_per_second"] > 0
        assert result["measurement"]["warmup_steps"] == 2
        assert result["measurement"]["measured_steps"] == 3
        saved = json.loads((Path(directory) / "benchmark.json").read_text("utf-8"))
        for key in ("hardware", "software", "profile", "model", "batch", "toggles", "metrics"):
            assert key in saved


def test_unavailable_cuda_metric_is_not_faked_as_zero():
    from llm_lab.evaluation.benchmark import run_benchmark

    result = run_benchmark(
        lambda: 1,
        profile="minimal",
        model_parameters=1,
        sequence_length=1,
        micro_batch=1,
        effective_batch=1,
        warmup_steps=0,
        measured_steps=1,
        device="cpu",
        cuda_only=True,
    )
    assert result["available"] is False
    assert result["metrics"] is None
    assert result["reason"]


if __name__ == "__main__":
    tests = [
        test_cpu_benchmark_writes_versioned_complete_schema,
        test_unavailable_cuda_metric_is_not_faked_as_zero,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} benchmark tests")
