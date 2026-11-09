"""推理入口在 checkpoint 与配置不匹配时必须给出可执行的错误。"""

from __future__ import annotations

import sys
from pathlib import Path

import torch

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def test_checkpoint_shape_mismatch_suggests_training_config(tmp_path):
    from llm_lab.api.server import load_generation_engine
    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM

    tiny = LLMForCausalLM(
        LLMConfig(
            hidden_size=32,
            num_layers=1,
            num_heads=2,
            num_kv_heads=1,
            vocab_size=64,
            max_seq_len=16,
        )
    )
    checkpoint = tmp_path / "tiny.pth"
    torch.save(tiny.state_dict(), checkpoint)

    config = tmp_path / "config.yaml"
    config.write_text(
        "model:\n"
        "  size_preset: custom\n"
        "  custom:\n"
        "    hidden_size: 64\n"
        "    num_layers: 1\n"
        "    num_heads: 2\n"
        "    num_kv_heads: 1\n"
        "    vocab_size: 64\n",
        encoding="utf-8",
    )

    try:
        load_generation_engine(str(checkpoint), str(config))
    except ValueError as exc:
        message = str(exc)
        assert "不匹配" in message
        assert "--config" in message
    else:
        raise AssertionError("checkpoint 与配置结构不一致时必须报错")
