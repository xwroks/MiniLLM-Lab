"""把教程图表的数据从 lab 里真实复算出来，写成 JSON 快照。

为什么要有这一步：图上的数如果靠人手抄进 SVG 或 JS，实验脚本改了图不会跟着变，
读者看到的数就会和图对不上。这里让「图上的数 = lab 跑出来的数」成为构造上的事实，
而不是一条约定。

用法::

    uv run python scripts/export_chart_data.py          # 生成
    uv run python scripts/export_chart_data.py --check   # 只校验（CI 用，非 0 即失败）
"""

from __future__ import annotations

import argparse
import importlib.util
import inspect
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
LABS = ROOT / "labs"
DATA_DIR = ROOT / "docs" / "v1" / "charts" / "data"

# 图表 id → 提供数据的实验脚本（相对仓库根）。
# 新增图表时在这里登记，导出脚本会检查 lab 是否提供了 chart_data() 钩子。
CHART_SOURCES = {
    "attention-mask": "labs/16_encoder_decoder.py",
    # C 组（ch20–ch26）
    "eval-threshold": "labs/23_evaluation.py",
    "confusion-matrix": "labs/23_evaluation.py",
    "threshold-cost": "labs/23_evaluation.py",
    "moe-activation-ratio": "experiments/03_moe_distillation.py",
    "data-quality-funnel": "experiments/05_data_quality.py",
    "scaling-budget": "experiments/04_scaling_laws.py",
    # D 组（ch10、ch27–ch38）
    "gradient-accumulation": "labs/09_neural_network.py",
    "rank-ladder": "labs/24_lora.py",
    "quantize-grid": "labs/28_quantization.py",
    "design-runtime-tiers": "labs/33_minimal_runnable.py",
    "design-ragged-layout": "labs/34_data_pipeline.py",
    "design-lr-warmup": "labs/35_training_core.py",
    "kv-cache-scaling": "labs/29_long_context.py",
    "rag-chunk-recall": "labs/25_rag.py",
    "loss-curves": "labs/07_loss_function.py",
    "moe-routing": "experiments/03_moe_distillation.py",
    "optimizer-comparison": "labs/22_optimizers.py",
    "vector-similarity": "labs/01_vector.py",
    # A 组（ch2–ch9）
    "vector-evolution": "labs/01_vector.py",
    "matrix-transform": "labs/02_matrix.py",
    "linear-transform-zoo": "labs/02_matrix.py",
    "two-linear-layers": "labs/02_matrix.py",
    "gradient-descent": "labs/03_gradient.py",
    "softmax-crossentropy": "labs/18_softmax.py",
    "softmax-temperature": "labs/18_softmax.py",
    "xor-hidden-layer": "labs/05_neuron.py",
    "xor-boundary": "labs/05_neuron.py",
    "activation-gradients": "labs/06_activation.py",
    "loss-logits-vs-prob": "labs/07_loss_function.py",
    # B 组（ch11–ch32）
    "ngram-window": "labs/10_ngram.py",
    "ngram-smoothing": "labs/10_ngram.py",
    "embedding-space": "labs/11_word_embedding.py",
    "window-vs-rnn": "labs/17_ffnn_lm.py",
    "grad-vanish-rnn": "labs/12_rnn_lstm.py",
    "attention-weights": "labs/13_attention.py",
    "attention-heatmap": "labs/13_attention.py",
    "multihead-weights": "labs/19_multihead_attention.py",
    "packing-bucketing": "labs/34_data_pipeline.py",
    "sliding-window": "labs/21_sparse_attention.py",
}


def load_lab(relative: str):
    """按路径导入一个 lab 或 experiment 模块。

    lab 之间用同目录导入（``from _common import ...``），所以先把 labs/ 放进 sys.path；
    experiment 会 import 仓库里的 ``core``，所以仓库根也要在 sys.path 上。
    """
    path = ROOT / relative
    for extra in (LABS, ROOT):
        if str(extra) not in sys.path:
            sys.path.insert(0, str(extra))
    spec = importlib.util.spec_from_file_location(path.stem, path)
    if spec is None or spec.loader is None:
        raise SystemExit(f"无法加载 {relative}")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


# ---- 没有 lab 的图表：直接从生产代码推导 ----------------------------------
# pretrain-shift / sft-loss-mask / sft-template-diff 的数据来自
# llm_lab/data/prepare.py 的标签规则与 llm_lab/model/tokenizer.json 的真实分词；
# kv-cache-growth 来自 llm_lab/model/architecture.py 的 LLMConfig。

SFT_SAMPLE = [
    {"role": "system", "content": "你是 MiniLLM-Lab 的助教。"},
    {"role": "user", "content": "什么是梯度下降？"},
    {"role": "assistant", "content": "沿梯度反方向走一步。"},
]


def _tokenizer():
    """加载仓库自带的 tokenizer（与 labs/15 使用同一份）。"""
    from transformers import AutoTokenizer

    return AutoTokenizer.from_pretrained(str(ROOT / "llm_lab" / "model"))


def _chat_ids(tokenizer, messages, add_generation_prompt=False) -> list[int]:
    """apply_chat_template(tokenize=True) 返回 BatchEncoding，这里只取 input_ids。"""
    encoded = tokenizer.apply_chat_template(
        messages, tokenize=True, add_generation_prompt=add_generation_prompt
    )
    if hasattr(encoded, "keys") and "input_ids" in encoded:
        return list(encoded["input_ids"])
    return list(encoded)


def build_pretrain_shift() -> dict:
    """预训练的自监督信号：同一个序列左移一位，输入 x[:-1]、标签 x[1:]。"""
    tokenizer = _tokenizer()
    text = "人工智能将改变世界。"
    ids = tokenizer(text, add_special_tokens=False).input_ids
    # 逐 id 解码成可读片段：convert_ids_to_tokens 给的是字节级占位符，会显示成乱码。
    pieces = [tokenizer.decode([token_id]) for token_id in ids]
    return {
        "id": "pretrain-shift",
        "text": text,
        "tokens": pieces,
        "input_ids": ids,
        "x": ids[:-1],
        "y": ids[1:],
        "shift": 1,
    }


def build_sft_loss_mask() -> dict:
    """SFT：只对 assistant 回复计算 loss，system 与 user 段 label 置 -100。

    规则与 prepare.py 一致：prompt 的 token 记 -100，新增的回复 token 记原 id。
    """
    tokenizer = _tokenizer()
    prompt_ids = _chat_ids(tokenizer, SFT_SAMPLE[:-1], add_generation_prompt=True)
    full_ids = _chat_ids(tokenizer, SFT_SAMPLE)
    labels = [-100] * len(prompt_ids) + full_ids[len(prompt_ids) :]
    return {
        "id": "sft-loss-mask",
        "tokens": [tokenizer.decode([token_id]) for token_id in full_ids],
        "ids": full_ids,
        "labels": labels,
        "prompt_len": len(prompt_ids),
        "reply_len": len(full_ids) - len(prompt_ids),
        "ignore_index": -100,
    }


def build_sft_template_diff() -> dict:
    """模板差值法：整句一次前向，prompt 段 label=-100，只在助手段计 loss。"""
    tokenizer = _tokenizer()
    full_ids = _chat_ids(tokenizer, SFT_SAMPLE)
    prompt_ids = _chat_ids(tokenizer, SFT_SAMPLE[:-1], add_generation_prompt=True)
    labels = [-100] * len(prompt_ids) + full_ids[len(prompt_ids) :]
    counted = sum(1 for value in labels if value != -100)
    return {
        "id": "sft-template-diff",
        "full_len": len(full_ids),
        "prompt_len": len(prompt_ids),
        "reply_len": len(full_ids) - len(prompt_ids),
        "counted": counted,
        "ignored": len(labels) - counted,
        "labels": labels,
    }


def build_kv_cache_growth() -> dict:
    """KV Cache 随生成步数增长：每 token 的字节数来自 LLMConfig 真实配置。"""
    from llm_lab.model.architecture import LLMConfig

    config = LLMConfig()
    # 每 token 的 KV：K 与 V 各 num_layers × num_kv_heads × head_dim 个元素。
    elements = 2 * config.num_layers * config.num_kv_heads * config.head_dim
    bytes_fp16 = elements * 2
    seq_points = list(range(0, config.max_seq_len + 1, 32))
    curve = [[n, round(n * bytes_fp16 / 1024**2, 6)] for n in seq_points]
    return {
        "id": "kv-cache-growth",
        "hidden_size": config.hidden_size,
        "num_layers": config.num_layers,
        "num_kv_heads": config.num_kv_heads,
        "head_dim": config.head_dim,
        "bytes_per_token": bytes_fp16,
        "max_seq_len": config.max_seq_len,
        "curve": curve,
        "at_full": round(config.max_seq_len * bytes_fp16 / 1024**2, 6),
    }


def build_dpo_margin() -> dict:
    """DPO 的 margin：chosen 与 rejected 的对数概率差。

    口径与 llm_lab/training/strategies.py 的 dpo_loss 相同：
    logits = beta * ((pi_c - pi_r) - (ref_c - ref_r))，margin 越接近 0 样本越难。
    """
    import torch

    from llm_lab.training.strategies import dpo_loss

    # 一批合成偏好对：margin 从易到难排列。
    margins = [-2.0, -1.0, -0.5, -0.2, -0.05, 0.0, 0.05, 0.2, 0.5, 1.0, 2.0]
    rows = []
    for margin in margins:
        policy_chosen = torch.tensor([margin])
        policy_rejected = torch.tensor([0.0])
        ref_chosen = torch.tensor([0.0])
        ref_rejected = torch.tensor([0.0])
        loss, chosen_reward, rejected_reward = dpo_loss(
            policy_chosen, policy_rejected, ref_chosen, ref_rejected, beta=1.0
        )
        rows.append(
            {
                "margin": margin,
                "loss": round(float(loss.item()), 6),
                "chosen_reward": round(float(chosen_reward.item()), 6),
            }
        )
    return {
        "id": "dpo-margin",
        "rows": rows,
        "beta": 1.0,
        "hardest": 0.0,
    }


def build_dpo_beta() -> dict:
    """DPO 的 β 三档：0.1 / 0.3 / 0.7 对同一个 margin 的损失影响。

    用的还是 dpo_loss 本身，只是换 beta。
    """
    import torch

    from llm_lab.training.strategies import dpo_loss

    betas = [0.1, 0.3, 0.7]
    margins = [0.0, 0.5, 1.0, 2.0, 4.0]
    rows = []
    for beta in betas:
        points = []
        for margin in margins:
            loss, _, _ = dpo_loss(
                torch.tensor([margin]),
                torch.tensor([0.0]),
                torch.tensor([0.0]),
                torch.tensor([0.0]),
                beta=beta,
            )
            points.append([margin, round(float(loss.item()), 6)])
        rows.append({"beta": beta, "points": points})
    return {
        "id": "dpo-beta",
        "betas": betas,
        "rows": rows,
        "margins": margins,
    }


def build_training_memory() -> dict:
    """训练显存的四部分：权重 / 梯度 / 优化器状态 / 激活值。

    口径：参数量取 LLMConfig 默认配置下的真实模型；
    字节数按 AdamW + 混合精度的通行算法（权重 bf16、梯度与优化器状态 fp32）。
    """

    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM

    config = LLMConfig()
    model = LLMForCausalLM(config)
    params = sum(parameter.numel() for parameter in model.parameters())
    weights = params * 2  # bf16
    grads = params * 4  # fp32 主梯度
    optimizer_states = params * 8  # AdamW 的 m 与 v，各 fp32
    # 激活值：每层每 token 保留若干中间量，粗略按 hidden × 层 × batch × seq 估算。
    batch, seq = 1, config.max_seq_len
    activations = batch * seq * config.hidden_size * config.num_layers * 2 * 4
    parts = [
        {"name": "权重（bf16）", "bytes": weights, "tone": "default"},
        {"name": "梯度（fp32）", "bytes": grads, "tone": "default"},
        {"name": "优化器状态（fp32 ×2）", "bytes": optimizer_states, "tone": "warn"},
        {"name": "激活值（估算）", "bytes": activations, "tone": "default"},
    ]
    total = sum(part["bytes"] for part in parts)
    for part in parts:
        part["mb"] = round(part["bytes"] / 1024**2, 4)
        part["ratio"] = round(part["bytes"] / total, 6)
    return {
        "id": "training-memory",
        "optimizer_over_weights": round(optimizer_states / weights, 4),
        "grad_over_weights": round(grads / weights, 4),
        "params": params,
        "hidden_size": config.hidden_size,
        "num_layers": config.num_layers,
        "max_seq_len": config.max_seq_len,
        "parts": parts,
        "total_mb": round(total / 1024**2, 4),
    }


TOKENIZER_COUNT_SAMPLES = [
    ("中文常用", "我喜欢人工智能"),
    ("英文短语", "hello world"),
    ("年份", "2026"),
    ("小数", "3.14159"),
    ("emoji", "😊"),
    ("含生僻字", "猫坐在垫子上，龘软。"),
]


def build_tokenizer_counts() -> dict:
    """字符数 vs token 数：用项目自带 tokenizer 的真实编码结果。

    选样覆盖中文常见词、英文、数字、emoji 和含生僻字中文（龘）；
    这样读者能看到「token 数和字符数没有固定比例」，而不是凭直觉估算。
    """
    tokenizer = _tokenizer()
    samples = []
    for label, text in TOKENIZER_COUNT_SAMPLES:
        ids = tokenizer(text, add_special_tokens=False).input_ids
        samples.append(
            {
                "label": label,
                "text": text,
                "chars": len(text),
                "tokens": len(ids),
            }
        )
    return {
        "id": "tokenizer-counts",
        "vocab_size": len(tokenizer),
        "samples": samples,
    }


def build_token_budget() -> dict:
    """1000 字文档在不同切分粒度下的 token 数与 8K 窗口容量。

    纯估算图：不依赖具体 tokenizer，只展示「同样字数，token 数可以差很多」
    对窗口预算的影响。假设写在 payload 里，图注与正文引用同一组数字。
    """
    chars = 1000
    window_tokens = 8192
    ratios = [0.5, 0.7, 1.0, 1.2]
    rows = []
    for ratio in ratios:
        tokens = round(chars * ratio)
        rows.append(
            {
                "ratio": ratio,
                "tokens": tokens,
                "docs_fit": window_tokens // tokens,
            }
        )
    return {
        "id": "token-budget",
        "chars": chars,
        "window_tokens": window_tokens,
        "window_k": 8,
        "ratio_max_over_min": round(ratios[-1] / ratios[0], 1),
        # 本章 Lab 三句的实测区间（字符数 ÷ token 数换算成 token/字）；
        # 1.0–1.2 是代码/罕见符号的保守估计，图上用 label 区分。
        "measured_tokens_per_char_min": 0.45,
        "measured_tokens_per_char_max": 0.71,
        "rows": rows,
    }


BUILT_CHARTS = {
    "token-budget": build_token_budget,
    "tokenizer-counts": build_tokenizer_counts,
    "pretrain-shift": build_pretrain_shift,
    "dpo-margin": build_dpo_margin,
    "dpo-beta": build_dpo_beta,
    "training-memory": build_training_memory,
    "sft-loss-mask": build_sft_loss_mask,
    "sft-template-diff": build_sft_template_diff,
    "kv-cache-growth": build_kv_cache_growth,
}


def collect() -> dict[str, dict]:
    """跑一遍所有 lab 的 chart_data()，收集图表数据。

    一个 lab 可以提供多张图的数据：``chart_data()`` 接受图表 id，
    按 id 返回对应的 payload；只有一张图的 lab 可以忽略这个参数。
    """
    payload: dict[str, dict] = {}
    for chart_id, relative in sorted(CHART_SOURCES.items()):
        module = load_lab(relative)
        hook = getattr(module, "chart_data", None)
        if hook is None:
            raise SystemExit(f"{relative} 缺少 chart_data() 钩子")
        # 用签名判断，而不是 try/except TypeError——后者会把钩子内部的
        # 真实 TypeError 也吞掉，变成"看起来能跑"的错误数据。
        takes_id = bool(inspect.signature(hook).parameters)
        payload[chart_id] = hook(chart_id) if takes_id else hook()
    for chart_id, builder in sorted(BUILT_CHARTS.items()):
        payload[chart_id] = builder()
    return payload


# 快照统一规范化浮点数：常规数值保留 5 位小数，极小数值（<1e-4）保留 4 位
# 有效数字。不同平台的 torch/BLAS 构建在 float32 末位可能相差几个 ULP
# （如 Windows +cu128 与 Linux +cu130 的 0.501697 / 0.501696，或接近边界的
# -0.070103 / -0.070104）；固定精度既保留图注所需的 3 位有效数字精度，
# 又避免把小梯度（如 4.5e-05）抹成 0，同时让导出产物跨平台逐字节一致。
def _canonical_floats(value):
    """递归把浮点数规范化为固定精度，跨平台导出结果保持逐字节一致。"""
    if isinstance(value, float):
        if abs(value) >= 1e-4:
            rounded = round(value, 5)
        else:
            rounded = float(f"{value:.4g}")
        return 0.0 if rounded == 0 else rounded
    if isinstance(value, dict):
        return {key: _canonical_floats(item) for key, item in value.items()}
    if isinstance(value, (list, tuple)):
        return [_canonical_floats(item) for item in value]
    return value


def dumps(payload: dict) -> str:
    """统一的序列化格式：键排序 + 2 空格缩进 + 结尾换行，便于逐字节比对。"""
    canonical = _canonical_floats(payload)
    return json.dumps(canonical, ensure_ascii=False, indent=2, sort_keys=True) + "\n"


def write_all(payload: dict) -> list[Path]:
    DATA_DIR.mkdir(parents=True, exist_ok=True)
    written = []
    for chart_id, data in sorted(payload.items()):
        path = DATA_DIR / f"{chart_id}.json"
        path.write_text(dumps(data), encoding="utf-8", newline="\n")
        written.append(path)
    return written


def check_all(payload: dict) -> list[str]:
    """比对快照与 lab 当前输出，返回问题列表（空列表 = 一致）。"""
    problems: list[str] = []
    for chart_id, data in sorted(payload.items()):
        path = DATA_DIR / f"{chart_id}.json"
        if not path.is_file():
            problems.append(f"缺少数据快照：{path.relative_to(ROOT).as_posix()}")
            continue
        if path.read_text(encoding="utf-8") != dumps(data):
            problems.append(
                f"数据快照与 lab 不一致：{path.relative_to(ROOT).as_posix()}"
                "（跑 uv run python scripts/export_chart_data.py 重新生成）"
            )
    for path in sorted(DATA_DIR.glob("*.json")):
        if path.stem not in CHART_SOURCES and path.stem not in BUILT_CHARTS:
            problems.append(f"数据快照没有登记对应的 lab：{path.relative_to(ROOT).as_posix()}")
    return problems


def main() -> int:
    parser = argparse.ArgumentParser(description="导出教程图表的数据快照")
    parser.add_argument("--check", action="store_true", help="只校验快照是否与 lab 一致")
    args = parser.parse_args()

    payload = collect()
    if args.check:
        problems = check_all(payload)
        for problem in problems:
            print(problem)
        if problems:
            print(f"FAILED: {len(problems)} 个数据快照问题")
            return 1
        print(f"OK: {len(payload)} 份数据快照与 lab 一致")
        return 0

    for path in write_all(payload):
        print(f"wrote {path.relative_to(ROOT).as_posix()}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
