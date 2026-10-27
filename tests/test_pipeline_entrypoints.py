"""训练脚本层三个入口（`python -m pipeline.train.*`）的契约。

`pipeline/` 只做“解析参数 + 调用统一训练核心”，本身不含训练逻辑。
这里在不真正训练的前提下检查：

1. 三个入口都暴露 `main(argv)`，并把 `--config` / `--resume` 原样转给
   `run_training_stage`；
2. 默认 `--resume` 为真、`--no-resume` 为假；
3. 脚本层不再反向再导出 `llm_lab` 的训练实现（保持 `core ← llm_lab ← pipeline`）。
"""

from __future__ import annotations

import pytest

import pipeline.train._entry as entry_module
from llm_lab.training import TrainerState, TrainingSummary
from pipeline.train import dpo, pretrain, sft

ENTRIES = [
    (pretrain, "pretrain", "预训练"),
    (sft, "sft", "SFT"),
    (dpo, "dpo", "DPO"),
]


def summary(update_step: int = 3) -> TrainingSummary:
    return TrainingSummary(state=TrainerState(update_step=update_step), metrics={})


@pytest.mark.parametrize(("module", "stage", "label"), ENTRIES, ids=["pretrain", "sft", "dpo"])
def test_entry_delegates_to_training_core(module, stage, label, monkeypatch, capsys):
    calls: list[tuple[str, str | None, bool]] = []

    def fake_run_training_stage(received_stage, *, config_path=None, resume=True):
        calls.append((received_stage, config_path, resume))
        return summary()

    monkeypatch.setattr(entry_module, "run_training_stage", fake_run_training_stage)

    result = module.main(["--config", "custom.yaml", "--no-resume"])

    assert calls == [(stage, "custom.yaml", False)]
    assert result.state.update_step == 3
    assert label in capsys.readouterr().out, f"{stage} 入口没有打印阶段名「{label}」"


def test_entry_defaults_resume_to_true(monkeypatch):
    captured: dict[str, object] = {}

    def fake_run_training_stage(stage, *, config_path=None, resume=True):
        captured.update(stage=stage, config_path=config_path, resume=resume)
        return summary()

    monkeypatch.setattr(entry_module, "run_training_stage", fake_run_training_stage)
    pretrain.main([])

    assert captured == {"stage": "pretrain", "config_path": None, "resume": True}


def test_script_layer_does_not_reexport_training_internals():
    """脚本层只应暴露 main，不应把 llm_lab 的内部实现再导出一次。"""
    for module in (pretrain, sft, dpo):
        exported = getattr(module, "__all__", [])
        assert exported == [], f"{module.__name__} 不应有 __all__ 再导出：{exported}"
        assert not hasattr(module, "dpo_loss")
        assert not hasattr(module, "sequence_log_probs")
