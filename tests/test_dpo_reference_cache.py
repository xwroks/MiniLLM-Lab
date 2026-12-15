"""DPO 冻结参考分数缓存测试。"""

from __future__ import annotations

import json
import sys
import tempfile
from pathlib import Path

import torch

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


class Pairs:
    def __init__(self):
        self.rows = [
            (
                torch.tensor([1, 2, 3, 4]),
                torch.tensor([-100, -100, 3, 4]),
                torch.tensor([1, 2, 5, 6]),
                torch.tensor([-100, -100, 5, 6]),
            ),
            (
                torch.tensor([1, 7, 8, 9]),
                torch.tensor([-100, -100, 8, 9]),
                torch.tensor([1, 7, 10, 11]),
                torch.tensor([-100, -100, 10, 11]),
            ),
        ]

    def __len__(self):
        return len(self.rows)

    def __getitem__(self, index):
        return self.rows[index]


def tiny_model():
    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM

    torch.manual_seed(5)
    return LLMForCausalLM(
        LLMConfig(
            hidden_size=16, num_layers=1, num_heads=2, num_kv_heads=1, vocab_size=32, max_seq_len=8
        )
    )


def compatibility(**overrides):
    from llm_lab.training.reference_cache import ReferenceCacheCompatibility

    values = {
        "checkpoint_fingerprint": "model",
        "data_fingerprint": "data",
        "tokenizer_fingerprint": "tok",
        "max_seq_len": 8,
    }
    values.update(overrides)
    return ReferenceCacheCompatibility(**values)


def test_cache_matches_online_reference_scores():
    from llm_lab.training.reference_cache import ReferenceLogProbCache
    from llm_lab.training.strategies import sequence_log_probs

    model, data = tiny_model().eval(), Pairs()
    with tempfile.TemporaryDirectory() as directory:
        cache = ReferenceLogProbCache.build(directory, model, data, compatibility())
        chosen, rejected = cache.get(torch.tensor([0, 1]))
        batch = [torch.stack([row[i] for row in data.rows]) for i in range(4)]
        with torch.no_grad():
            expected_chosen = sequence_log_probs(model, batch[0], batch[1])
            expected_rejected = sequence_log_probs(model, batch[2], batch[3])
        assert torch.allclose(chosen, expected_chosen.float(), atol=1e-6)
        assert torch.allclose(rejected, expected_rejected.float(), atol=1e-6)


def test_cache_rejects_fingerprint_changes_and_incomplete_state():
    from llm_lab.training.reference_cache import ReferenceLogProbCache

    with tempfile.TemporaryDirectory() as directory:
        ReferenceLogProbCache.build(directory, tiny_model().eval(), Pairs(), compatibility())
        for field in (
            "checkpoint_fingerprint",
            "data_fingerprint",
            "tokenizer_fingerprint",
            "max_seq_len",
        ):
            value = 9 if field == "max_seq_len" else "changed"
            try:
                ReferenceLogProbCache.load(directory, compatibility(**{field: value}))
            except ValueError:
                pass
            else:
                raise AssertionError(f"变更 {field} 后缓存应失效")
        (Path(directory) / "metadata.json").write_text('{"status":"building"}', encoding="utf-8")
        try:
            ReferenceLogProbCache.load(directory, compatibility())
        except ValueError as exc:
            assert "完整" in str(exc)
        else:
            raise AssertionError("未完成缓存不得加载")


def test_cached_strategy_matches_online_loss_and_policy_gradients():
    from llm_lab.training import DPOContext, DPOStrategy
    from llm_lab.training.reference_cache import ReferenceLogProbCache

    reference, data = tiny_model().eval(), Pairs()
    online_policy, cached_policy = tiny_model(), tiny_model()
    batch4 = tuple(torch.stack([row[i] for row in data.rows]) for i in range(4))
    with tempfile.TemporaryDirectory() as directory:
        cache = ReferenceLogProbCache.build(directory, reference, data, compatibility())
        online = DPOStrategy(reference_mode="online").compute(
            online_policy, batch4, DPOContext(reference_model=reference)
        )
        cached = DPOStrategy(reference_mode="cache").compute(
            cached_policy,
            batch4 + (torch.tensor([0, 1]),),
            DPOContext(reference_cache=cache),
        )
        online.loss.backward()
        cached.loss.backward()
        assert torch.allclose(online.loss, cached.loss, atol=1e-6)
        for left, right in zip(online_policy.parameters(), cached_policy.parameters(), strict=True):
            assert torch.allclose(left.grad, right.grad, atol=1e-6)


class ResumablePairs:
    def __init__(self, rows, fail_at=None):
        self.rows = rows
        self.fail_at = fail_at
        self.seen: list[int] = []

    def __len__(self):
        return len(self.rows)

    def __getitem__(self, index):
        if self.fail_at is not None and index == self.fail_at:
            raise RuntimeError("simulated crash")
        self.seen.append(index)
        return self.rows[index]


def three_rows():
    return Pairs().rows + [
        (
            torch.tensor([1, 2, 3, 5]),
            torch.tensor([-100, -100, 3, 5]),
            torch.tensor([1, 2, 4, 6]),
            torch.tensor([-100, -100, 4, 6]),
        )
    ]


def test_incomplete_build_resumes_from_last_completed_chunk():
    from llm_lab.training.reference_cache import ReferenceLogProbCache

    model = tiny_model().eval()
    rows = three_rows()
    with tempfile.TemporaryDirectory() as directory:
        failing = ResumablePairs(rows, fail_at=1)
        try:
            ReferenceLogProbCache.build(directory, model, failing, compatibility(), chunk_size=1)
        except RuntimeError as exc:
            assert "simulated" in str(exc)
        else:
            raise AssertionError("模拟中断应失败")
        metadata = json.loads((Path(directory) / "metadata.json").read_text(encoding="utf-8"))
        assert metadata["status"] == "building"
        assert metadata["completed"] == 1
        assert failing.seen == [0]
        try:
            ReferenceLogProbCache.load(directory, compatibility())
        except ValueError as exc:
            assert "完整" in str(exc)
        else:
            raise AssertionError("未完成缓存不得加载")

        resumed = ResumablePairs(rows)
        cache = ReferenceLogProbCache.build(
            directory, model, resumed, compatibility(), chunk_size=1
        )
        assert resumed.seen == [1, 2], "续建必须跳过已完成的样本"

        fresh = ReferenceLogProbCache.build(
            Path(directory) / "fresh", model, ResumablePairs(rows), compatibility()
        )
        indices = torch.tensor([0, 1, 2])
        for left, right in zip(cache.get(indices), fresh.get(indices), strict=True):
            assert torch.equal(left, right)


def test_incomplete_build_with_changed_compatibility_starts_over():
    from llm_lab.training.reference_cache import ReferenceLogProbCache

    model = tiny_model().eval()
    rows = three_rows()
    with tempfile.TemporaryDirectory() as directory:
        failing = ResumablePairs(rows, fail_at=1)
        try:
            ReferenceLogProbCache.build(directory, model, failing, compatibility(), chunk_size=1)
        except RuntimeError:
            pass
        else:
            raise AssertionError("模拟中断应失败")

        tracker = ResumablePairs(rows)
        ReferenceLogProbCache.build(
            directory,
            model,
            tracker,
            compatibility(data_fingerprint="changed"),
            chunk_size=1,
        )
        assert tracker.seen == [0, 1, 2], "指纹变化时必须从第一个样本重建"


if __name__ == "__main__":
    tests = [
        test_cache_matches_online_reference_scores,
        test_cache_rejects_fingerprint_changes_and_incomplete_state,
        test_cached_strategy_matches_online_loss_and_policy_gradients,
        test_incomplete_build_resumes_from_last_completed_chunk,
        test_incomplete_build_with_changed_compatibility_starts_over,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} DPO reference cache tests")
