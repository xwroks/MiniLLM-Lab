"""教学版注意力必须与生产用的 SDPA 数值等价。

`manual_self_attention` 是 labs/13 与 experiments/02 演示用的实现，注释里
写着"与 flash 数学上等价"。没有测试守着的话，两边一旦漂移没人会发现。
"""

from __future__ import annotations

import sys
from pathlib import Path

import torch

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def test_manual_attention_matches_sdpa():
    from llm_lab.model.architecture import flash_self_attention, manual_self_attention

    torch.manual_seed(0)
    q = torch.randn(2, 4, 6, 8)
    k = torch.randn(2, 4, 6, 8)
    v = torch.randn(2, 4, 6, 8)

    manual = manual_self_attention(q, k, v)
    fast = flash_self_attention(q, k, v, num_heads=4, num_kv_heads=4, is_causal=True)

    assert torch.allclose(manual, fast, atol=1e-5)


def test_gqa_path_matches_expanded_reference():
    """GQA（KV 头更少）与"把 KV 头显式重复"的结果必须一致。"""
    from llm_lab.model.architecture import flash_self_attention, manual_self_attention

    torch.manual_seed(1)
    q = torch.randn(2, 4, 6, 8)
    k = torch.randn(2, 2, 6, 8)
    v = torch.randn(2, 2, 6, 8)

    fast = flash_self_attention(q, k, v, num_heads=4, num_kv_heads=2, is_causal=True)
    reference = manual_self_attention(
        q, k.repeat_interleave(2, dim=1), v.repeat_interleave(2, dim=1)
    )

    assert torch.allclose(fast, reference, atol=1e-5)


def test_incremental_decode_matches_prefill_output():
    """KV cache 增量解码的结果必须与一次性前向一致。"""
    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM

    torch.manual_seed(2)
    config = LLMConfig(
        hidden_size=32,
        num_layers=2,
        num_heads=4,
        num_kv_heads=2,
        vocab_size=64,
        max_seq_len=16,
    )
    model = LLMForCausalLM(config).eval()
    tokens = torch.randint(0, 64, (1, 6))

    with torch.no_grad():
        full = model(tokens)["logits"][:, -1, :]
        prefix = model(tokens[:, :-1], use_cache=True)
        cache = prefix["past_key_values"]
        step = model(tokens[:, -1:], past_key_values=cache, use_cache=True)["logits"][:, -1, :]

    assert torch.allclose(full, step, atol=1e-4)
