"""训练阶段策略测试。"""

from __future__ import annotations

import math
import sys
from pathlib import Path

import torch

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


class FixedLogitModel(torch.nn.Module):
    def __init__(self, vocab_size=8):
        super().__init__()
        self.bias = torch.nn.Parameter(torch.zeros(vocab_size))

    def forward(self, input_ids, labels=None):
        logits = self.bias.view(1, 1, -1).expand(input_ids.shape[0], input_ids.shape[1], -1)
        result = {"logits": logits}
        if labels is not None:
            shifted = labels[:, 1:]
            if not shifted.ne(-100).any():
                loss = logits.sum() * 0 + torch.tensor(float("nan"))
            else:
                loss = torch.nn.functional.cross_entropy(
                    logits[:, :-1].reshape(-1, logits.shape[-1]),
                    shifted.reshape(-1),
                    ignore_index=-100,
                )
            result["loss"] = loss
        return result


def test_pretrain_strategy_returns_loss_and_metrics():
    from llm_lab.training import PretrainStrategy

    ids = torch.tensor([[1, 2, 3]])
    output = PretrainStrategy().compute(FixedLogitModel(), (ids, ids.clone()), None)
    assert output.loss.item() > 0
    assert output.metrics["loss"] == output.loss.item()


def test_strategy_rejects_batch_without_target_tokens():
    from llm_lab.training import SFTStrategy

    ids = torch.tensor([[1, 2, 3]])
    labels = torch.full_like(ids, -100)
    try:
        SFTStrategy().compute(FixedLogitModel(), (ids, labels), None)
    except ValueError as exc:
        assert "SFT" in str(exc)
    else:
        raise AssertionError("空 assistant mask 未被拒绝")


def test_dpo_initial_loss_is_log_two():
    from llm_lab.training import DPOContext, DPOStrategy

    model = FixedLogitModel()
    reference = FixedLogitModel()
    ids = torch.tensor([[1, 2, 3]])
    labels = torch.tensor([[-100, 2, 3]])
    batch = (ids, labels, ids.clone(), labels.clone())
    output = DPOStrategy(beta=0.1).compute(model, batch, DPOContext(reference_model=reference))
    assert abs(output.loss.item() - math.log(2)) < 1e-6
    assert output.metrics["reward_margin"] == 0.0


def main():
    tests = [
        test_pretrain_strategy_returns_loss_and_metrics,
        test_strategy_rejects_batch_without_target_tokens,
        test_dpo_initial_loss_is_log_two,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} strategy tests")


if __name__ == "__main__":
    main()
