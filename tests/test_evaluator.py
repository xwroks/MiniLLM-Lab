"""阶段评估器测试。"""

from __future__ import annotations

import json
import math
import sys
import tempfile
from pathlib import Path

import torch

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


class FixedStrategy:
    name = "Pretrain"

    def compute(self, model, batch, context=None):
        from llm_lab.training import StageOutput

        _, labels = batch
        value = float(labels[0, 1].item())
        loss = torch.tensor(value)
        return StageOutput(loss=loss, metrics={"loss": value})


class NaNLossStrategy:
    name = "Pretrain"

    def compute(self, model, batch, context=None):
        from llm_lab.training import StageOutput

        return StageOutput(loss=torch.tensor(float("nan")), metrics={"loss": float("nan")})


def test_perplexity_is_bounded():
    from llm_lab.evaluation.metrics import safe_perplexity

    assert safe_perplexity(1000, limit=20) == math.exp(20)


def test_perplexity_rejects_non_finite_loss():
    from llm_lab.evaluation.metrics import safe_perplexity

    for bad in (float("nan"), float("inf"), float("-inf")):
        try:
            safe_perplexity(bad)
        except ValueError as exc:
            assert "有限" in str(exc)
        else:
            raise AssertionError(f"{bad!r} 应被拒绝，而不是生成非有限 perplexity")


def test_evaluator_weights_loss_by_valid_tokens_and_writes_report():
    from llm_lab.evaluation import Evaluator

    batches = [
        (torch.ones(1, 4, dtype=torch.long), torch.tensor([[-100, 1, -100, -100]])),
        (torch.ones(1, 4, dtype=torch.long), torch.tensor([[-100, 3, 3, 3]])),
    ]
    with tempfile.TemporaryDirectory() as directory:
        result = Evaluator(output_dir=directory).evaluate(None, batches, FixedStrategy())
        assert result.metrics["loss"] == 2.5
        assert result.metrics["perplexity_truncated"] is False
        assert result.resource_metrics["total_tokens"] == 4
        report = json.loads((Path(directory) / "metrics.json").read_text("utf-8"))
        assert report["schema_version"] == 1
        assert report["stage"] == "Pretrain"
        assert (Path(directory) / "metrics.txt").exists()
        text = (Path(directory) / "metrics.txt").read_text("utf-8")
        assert "perplexity_truncated: false" in text


def test_perplexity_truncation_is_flagged():
    from llm_lab.evaluation import Evaluator

    batches = [(torch.ones(1, 2, dtype=torch.long), torch.tensor([[-100, 30]]))]
    result = Evaluator().evaluate(None, batches, FixedStrategy())
    assert result.metrics["perplexity"] == math.exp(20)
    assert result.metrics["perplexity_truncated"] is True


def test_evaluator_rejects_non_finite_loss():
    from llm_lab.evaluation import Evaluator

    batches = [(torch.ones(1, 2, dtype=torch.long), torch.tensor([[-100, 1]]))]
    try:
        Evaluator().evaluate(None, batches, NaNLossStrategy())
    except ValueError as exc:
        assert "有限" in str(exc)
    else:
        raise AssertionError("NaN loss 不应生成评估报告")


def test_preference_accuracy_and_empty_dataset_failure():
    from llm_lab.evaluation import Evaluator
    from llm_lab.evaluation.metrics import preference_accuracy

    assert preference_accuracy([1.0, 0.0], [0.0, 1.0]) == 0.5
    try:
        Evaluator().evaluate(None, [], FixedStrategy())
    except ValueError as exc:
        assert "空" in str(exc)
    else:
        raise AssertionError("空评估集必须失败")


if __name__ == "__main__":
    tests = [
        test_perplexity_is_bounded,
        test_perplexity_rejects_non_finite_loss,
        test_evaluator_weights_loss_by_valid_tokens_and_writes_report,
        test_perplexity_truncation_is_flagged,
        test_evaluator_rejects_non_finite_loss,
        test_preference_accuracy_and_empty_dataset_failure,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} evaluator tests")
