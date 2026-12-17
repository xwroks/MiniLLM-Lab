"""V1 工程卷（ch34–ch43）依赖的生产契约。

这些断言把教程里容易写错的“真实行为”固定下来：

- 配置是 schema 默认值 + 用户字段覆盖，不是递归深合并；
- 运行档位的 4/32/128 是 ``auto_tune_max_batch`` 上限，不是默认 micro batch；
- 对话上下文按 ``max_seq_len - max_tokens`` 的 token 预算裁剪消息，不估算显存；
- 评估报告字段按 stage 条件出现（DPO 没有 perplexity/tokens_per_second）；
- 生产 HTTP 服务在超限时确实返回 429（真实 FastAPI/TestClient 请求）。
"""

from __future__ import annotations

import json
import threading
from pathlib import Path
from types import SimpleNamespace

import pytest
import torch
from fastapi.testclient import TestClient

from core.config_loader import load_experiment_config
from core.config_schema import DEFAULT_DATASET_FILES, ExperimentConfig
from core.hardware import HardwareProfile
from llm_lab.evaluation import Evaluator
from llm_lab.inference.context import ContextLengthError, fit_messages_to_context
from llm_lab.inference.generation import GenerationRequest
from llm_lab.runtime.profiles import PROFILE_DEFAULTS, ResourceProfile, resolve_runtime_plan


def test_config_is_schema_defaults_plus_explicit_field_overrides(tmp_path):
    path = tmp_path / "user_config.yaml"
    path.write_text(
        """
hardware:
  vram_limit_gb: 6
  device: cpu
  memory_safety:
    warn_threshold: 0.5
    on_oom: error
    surprise: ignored
training:
  pretrain:
    epochs: 5
    learning_rate: 0.001
data:
  files:
    pretrain: my_pretrain.jsonl
unknown_section:
  x: 1
""",
        encoding="utf-8",
    )

    config = load_experiment_config(path)

    # 用户写了的字段被覆盖；没写的字段回落到 schema 默认值。
    assert config.hardware.vram_limit_gb == 6.0
    assert config.hardware.device == "cpu"
    assert config.hardware.precision == "auto"
    assert config.hardware.auto_tune is True
    assert config.hardware.warn_threshold == 0.5
    assert config.hardware.on_oom == "error"
    assert config.pretrain.epochs == 5
    assert config.pretrain.learning_rate == 0.001
    assert config.pretrain.seq_len == 512
    assert config.sft.epochs == 3
    assert config.sft.learning_rate == 2e-5
    assert config.dpo.learning_rate == 5e-7
    assert config.hardware.explicit_fields == ("device", "vram_limit_gb")

    # data.files 是唯一逐键更新默认映射的例外，不是整段替换。
    assert config.data.files["pretrain"] == "my_pretrain.jsonl"
    assert config.data.files["sft"] == "sft.jsonl"
    assert config.data.files["dpo"] == "dpo.jsonl"

    # 未知键不会被递归合并进 dataclass。
    assert not hasattr(config, "unknown_section")
    assert not hasattr(config.hardware, "surprise")


def test_config_mapping_does_not_deep_merge_other_sections():
    config = ExperimentConfig.from_mapping({"training": {"sft": {"epochs": 7}}})

    assert config.sft.epochs == 7
    assert config.pretrain.epochs == 3
    assert config.dpo.epochs == 3
    assert config.sft.micro_batch_size is None
    assert config.data.files == DEFAULT_DATASET_FILES

    defaults = ExperimentConfig.from_mapping({})
    assert defaults.pretrain.learning_rate == 5e-4
    assert defaults.sft.learning_rate == 2e-5
    assert defaults.dpo.learning_rate == 5e-7


def test_auto_tune_max_batch_is_a_cap_not_the_micro_batch():
    expected = {"minimal": 4, "balanced": 32, "throughput": 128}
    hardware = HardwareProfile(has_cuda=True, device="cuda", total_vram_gb=1024.0)
    for name, cap in expected.items():
        assert PROFILE_DEFAULTS[ResourceProfile(name)].auto_tune_max_batch == cap
        config = ExperimentConfig.from_mapping({"hardware": {"profile": name}})
        plan = resolve_runtime_plan(config, hardware)
        assert plan.auto_tune_max_batch == cap
        # 1024GB 的理论 batch 是 256，被档位上限截断到 4/32/128。
        assert plan.micro_batch_size == cap

    small = HardwareProfile(has_cuda=True, device="cuda", total_vram_gb=4.0)
    below_cap = resolve_runtime_plan(
        ExperimentConfig.from_mapping({"hardware": {"profile": "throughput"}}), small
    )
    assert below_cap.micro_batch_size == 1
    assert below_cap.micro_batch_size < below_cap.auto_tune_max_batch

    # 用户显式写 micro_batch_size 时既不截断、也不做自动校准。
    manual = ExperimentConfig.from_mapping(
        {
            "hardware": {"profile": "minimal"},
            "training": {"pretrain": {"micro_batch_size": 64}},
        }
    )
    manual_plan = resolve_runtime_plan(manual, hardware)
    assert manual_plan.micro_batch_size == 64
    assert manual_plan.auto_tune_max_batch == 4


class _NoTemplateTokenizer:
    """没有 chat template 的分词器：走字符级回退编码，便于精确控制长度。"""

    def encode(self, text: str, add_special_tokens: bool = True) -> list[int]:
        return [1] * len(text)


def test_context_fitter_trims_messages_by_token_budget_only():
    tokenizer = _NoTemplateTokenizer()
    messages = [
        {"role": "system", "content": "s" * 5},
        {"role": "user", "content": "u" * 30},
        {"role": "assistant", "content": "a" * 10},
    ]

    fitted, token_ids = fit_messages_to_context(tokenizer, messages, max_tokens=60)
    assert len(token_ids) <= 60
    # 系统消息与最新消息受保护，中间的历史被整条裁掉。
    assert fitted == [messages[0], messages[2]]

    with pytest.raises(ContextLengthError):
        fit_messages_to_context(tokenizer, [messages[0], messages[2]], max_tokens=10)

    from inspect import signature

    assert list(signature(fit_messages_to_context).parameters) == [
        "tokenizer",
        "messages",
        "max_tokens",
    ]


def test_generation_reserves_max_tokens_from_max_seq_len(monkeypatch):
    import llm_lab.inference.generation as generation

    captured: dict[str, int] = {}

    def fake_fit(tokenizer, messages, max_tokens):
        captured["max_tokens"] = max_tokens
        return [dict(message) for message in messages], [7, 8, 9]

    monkeypatch.setattr(generation, "fit_messages_to_context", fake_fit)
    engine = generation.GenerationEngine(
        SimpleNamespace(config=SimpleNamespace(max_seq_len=100)), object()
    )
    request = GenerationRequest(messages=[{"role": "user", "content": "hi"}], max_tokens=17)

    assert engine._prompt_ids(request) == [7, 8, 9]
    assert captured["max_tokens"] == 100 - 17


class _FixedStrategy:
    def __init__(self, name: str, metrics: dict[str, float]) -> None:
        self.name = name
        self._metrics = metrics

    def compute(self, model, batch, context=None):
        return SimpleNamespace(metrics=dict(self._metrics))


def _lm_batches():
    return [(torch.ones(1, 4, dtype=torch.long), torch.tensor([[-100, 1, -100, -100]]))]


def _dpo_batches():
    chosen_ids = torch.ones(1, 4, dtype=torch.long)
    chosen_labels = torch.tensor([[-100, -100, 2, 3]])
    rejected_ids = torch.ones(1, 4, dtype=torch.long)
    rejected_labels = torch.tensor([[-100, -100, 4, 5]])
    return [(chosen_ids, chosen_labels, rejected_ids, rejected_labels)]


def test_evaluation_report_fields_are_conditional_on_stage(tmp_path):
    lm_metrics = {"loss": 2.0}
    lm = Evaluator(output_dir=tmp_path / "lm").evaluate(
        None, _lm_batches(), _FixedStrategy("SFT", lm_metrics)
    )
    assert {"loss", "perplexity", "perplexity_truncated", "tokens_per_second"} <= set(lm.metrics)
    assert "preference_accuracy" not in lm.metrics
    assert lm.schema_version == 1

    dpo_metrics = {
        "loss": 0.5,
        "chosen_reward": 1.0,
        "rejected_reward": 0.2,
        "reward_margin": 0.8,
        "preference_accuracy": 0.75,
    }
    dpo = Evaluator(output_dir=tmp_path / "dpo").evaluate(
        None, _dpo_batches(), _FixedStrategy("DPO", dpo_metrics)
    )
    assert set(dpo.metrics) == set(dpo_metrics)
    assert "perplexity" not in dpo.metrics
    assert "perplexity_truncated" not in dpo.metrics
    assert "tokens_per_second" not in dpo.metrics
    assert dpo.resource_metrics["total_tokens"] == 4  # chosen 2 + rejected 2

    report = json.loads((tmp_path / "dpo" / "metrics.json").read_text(encoding="utf-8"))
    assert report["stage"] == "DPO"
    assert "perplexity" not in report["metrics"]


class _BlockingEngine:
    """第一次 generate 会卡住，用来稳定占满并发槽位。"""

    def __init__(self) -> None:
        self.started = threading.Event()
        self.release = threading.Event()

    def generate(self, request):
        from llm_lab.inference import GenerationResult

        self.started.set()
        self.release.wait(10)
        return GenerationResult("ok", [1], 1, 1, "stop")


@pytest.mark.parametrize(
    "admission",
    [{"reject_on_full": True}, {"queue_timeout": 0.05}],
    ids=["reject-on-full", "queue-timeout"],
)
def test_over_capacity_returns_429_from_a_real_http_request(admission):
    from llm_lab.api import create_app

    engine = _BlockingEngine()
    client = TestClient(create_app(engine, "tiny-model", max_concurrency=1, **admission))
    payload = {"messages": [{"role": "user", "content": "x"}], "max_tokens": 1}
    first: dict[str, object] = {}

    def call_first() -> None:
        first["response"] = client.post("/v1/chat/completions", json=payload)

    worker = threading.Thread(target=call_first)
    worker.start()
    try:
        assert engine.started.wait(10), "第一个请求没有进入生成阶段"
        second = client.post("/v1/chat/completions", json=payload)
        assert second.status_code == 429
    finally:
        engine.release.set()
        worker.join(10)

    assert not worker.is_alive()
    response = first["response"]
    assert response is not None
    assert response.status_code == 200  # type: ignore[attr-defined]


def test_engineering_contract_files_are_v1_sources():
    """契约测试锚定 V1 内容源；ch34 的教材质量链接也必须存在。"""
    root = Path(__file__).resolve().parents[1]
    assert (root / "docs" / "v1" / "content" / "ch34.md").is_file()
    assert (root / "docs" / "v1" / "QUALITY.md").is_file()
