"""统一生成引擎测试。"""

from __future__ import annotations

import sys
from pathlib import Path
from unittest.mock import patch

import torch
from transformers import AutoTokenizer

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def tiny_engine(max_seq_len=32):
    from llm_lab.inference import GenerationEngine
    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM

    tokenizer = AutoTokenizer.from_pretrained(str(ROOT_DIR / "llm_lab" / "model"))
    config = LLMConfig(
        hidden_size=32,
        num_layers=1,
        num_heads=4,
        num_kv_heads=2,
        vocab_size=len(tokenizer),
        max_seq_len=max_seq_len,
    )
    return GenerationEngine(LLMForCausalLM(config), tokenizer)


def test_generation_request_validates_sampling_bounds():
    from llm_lab.inference import GenerationRequest

    invalid = [
        {"temperature": -0.1},
        {"temperature": 2.1},
        {"top_p": 0},
        {"top_p": 1.1},
        {"max_tokens": 0},
    ]
    for override in invalid:
        try:
            GenerationRequest(prompt="x", **override)
        except ValueError:
            pass
        else:
            raise AssertionError(f"非法采样参数未被拒绝: {override}")


def test_full_context_returns_length_without_overflow():
    from llm_lab.inference import GenerationRequest

    engine = tiny_engine(max_seq_len=4)
    result = engine.generate(GenerationRequest(input_ids=[1, 2, 3, 4], max_tokens=3))
    assert result.output_token_ids == []
    assert result.finish_reason == "length"
    assert result.prompt_tokens == 4


def test_context_budget_keeps_system_and_recent_messages():
    from llm_lab.inference.context import fit_messages_to_context

    tokenizer = AutoTokenizer.from_pretrained(str(ROOT_DIR / "llm_lab" / "model"))
    messages = [
        {"role": "system", "content": "规则"},
        {"role": "user", "content": "很早的问题" * 20},
        {"role": "assistant", "content": "很早的回答" * 20},
        {"role": "user", "content": "最新问题"},
    ]
    fitted, token_ids = fit_messages_to_context(tokenizer, messages, max_tokens=32)
    assert fitted[0]["role"] == "system"
    assert fitted[-1]["content"] == "最新问题"
    assert len(token_ids) <= 32
    assert len(fitted) < len(messages)


def test_stream_does_not_leak_multi_token_stop_string():
    from llm_lab.inference import GenerationEngine, GenerationRequest

    class Tokenizer:
        eos_token_id = 9

        def decode(self, ids, skip_special_tokens=True):
            return {1: "a", 2: "b", 3: "c"}.get(ids[0], "")

    class Model(torch.nn.Module):
        def __init__(self):
            super().__init__()
            self.anchor = torch.nn.Parameter(torch.zeros(1))
            self.config = type("Config", (), {"max_seq_len": 8})()

        def forward(self, input_ids, past_key_values=None, use_cache=False):
            return {"logits": torch.zeros(1, input_ids.shape[1], 10), "past_key_values": []}

    values = iter([torch.tensor([[1]]), torch.tensor([[2]]), torch.tensor([[3]])])
    with patch(
        "llm_lab.inference.generation._sample_next_token", side_effect=lambda *args: next(values)
    ):
        chunks = list(
            GenerationEngine(Model(), Tokenizer()).stream(
                GenerationRequest(input_ids=[0], max_tokens=3, stop="ab")
            )
        )
    assert "".join(chunk.text for chunk in chunks) == ""
    assert chunks[-1].finish_reason == "stop"
    assert chunks[-1].prompt_tokens == 1
    assert chunks[-1].completion_tokens == 2


def test_seeded_generation_is_reproducible_and_keeps_global_rng_untouched():
    """带 seed 的生成必须可复现，且不能改动进程级随机源。

    早前用 `torch.manual_seed` 改的是全局 RNG：并发请求会互相重置随机源，
    同一个 seed 在不同并发下可能得到不同结果。
    """
    from llm_lab.inference import GenerationRequest

    engine = tiny_engine(max_seq_len=32)
    state_before = torch.random.get_rng_state()
    first = engine.generate(GenerationRequest(prompt="你好", seed=7, max_tokens=8))
    state_after = torch.random.get_rng_state()
    second = engine.generate(GenerationRequest(prompt="你好", seed=7, max_tokens=8))

    assert torch.equal(state_before, state_after), "带 seed 的生成不应改动进程级 RNG"
    assert first.output_token_ids == second.output_token_ids


def test_different_seeds_sample_differently():
    from llm_lab.inference import GenerationRequest

    engine = tiny_engine(max_seq_len=32)
    first = engine.generate(GenerationRequest(prompt="你好", seed=1, max_tokens=12))
    second = engine.generate(GenerationRequest(prompt="你好", seed=2, max_tokens=12))

    assert first.output_token_ids != second.output_token_ids


def test_stop_truncation_keeps_the_original_token_ids():
    """stop 截断后必须保留原始 token：重新分词会让 token 计数对不上。"""
    engine = tiny_engine()
    ids = engine.tokenizer.encode("今天天气不错", add_special_tokens=False)

    kept = engine._truncate_ids_at(ids, "今天")

    assert kept == ids[: len(kept)]
    assert engine.tokenizer.decode(kept, skip_special_tokens=True) == "今天"


def main():
    tests = [
        test_generation_request_validates_sampling_bounds,
        test_full_context_returns_length_without_overflow,
        test_context_budget_keeps_system_and_recent_messages,
        test_stream_does_not_leak_multi_token_stop_string,
        test_seeded_generation_is_reproducible_and_keeps_global_rng_untouched,
        test_different_seeds_sample_differently,
        test_stop_truncation_keeps_the_original_token_ids,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} generation engine tests")


if __name__ == "__main__":
    main()
