from __future__ import annotations

from dataclasses import dataclass

from llm_lab.console.domain.models import BenchmarkTaskSpec, GenerateTaskSpec
from llm_lab.console.workers.benchmark import run_benchmark_worker
from llm_lab.console.workers.generate import GenerationWorkerContext, run_generate_worker


class ClosableIterator:
    def __init__(self, values):
        self._values = iter(values)
        self.closed = False

    def __iter__(self):
        return self

    def __next__(self):
        return next(self._values)

    def close(self):
        self.closed = True


@dataclass
class Chunk:
    text: str
    finish_reason: str | None = None


class FakeEngine:
    def __init__(self, iterator):
        self.iterator = iterator

    def stream(self, request):
        return self.iterator


def test_generate_cancel_closes_iterator_and_releases_context():
    iterator = ClosableIterator([Chunk("a"), Chunk("b")])
    emitted = []
    polls = iter([False, True])
    released = []
    context = GenerationWorkerContext(
        should_terminate=lambda: next(polls, True),
        emit=lambda name, payload: emitted.append((name, payload)),
        release=lambda: released.append(True),
    )

    result = run_generate_worker(
        GenerateTaskSpec(type="generate", checkpoint_id="cp", prompt="你好"),
        context,
        engine=FakeEngine(iterator),
    )

    assert result.status == "terminated"
    assert iterator.closed is True
    assert released == [True]
    assert emitted[0][0] == "generation.chunk"


def test_benchmark_rejects_cuda_only_without_cuda():
    result = run_benchmark_worker(
        BenchmarkTaskSpec(type="benchmark", cuda_only=True),
        has_cuda=False,
        invoke=lambda spec: {},
    )

    assert result.status == "failed"
    assert result.error_code == "cuda_unavailable"


def test_evaluate_worker_passes_reference_checkpoint_field(tmp_path, monkeypatch):
    import llm_lab.console.workers.evaluate as worker
    from llm_lab.console.domain.models import EvaluateTaskSpec

    monkeypatch.setattr(worker, "_checkpoint_path", lambda _id: tmp_path / "cp.pth")
    seen: dict = {}

    def fake_evaluate(args):
        seen.update(vars(args))
        return 0

    monkeypatch.setattr("llm_lab.cli._evaluate", fake_evaluate)
    result = worker.run_evaluate_worker(
        EvaluateTaskSpec(type="evaluate", stage="dpo", checkpoint_id="cp.pth")
    )

    assert result.status == "completed"
    assert seen["reference_checkpoint"] is None
