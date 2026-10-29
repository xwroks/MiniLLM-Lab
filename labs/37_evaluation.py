"""
Lab 37: 评估

实验目标：
- 看到"按 batch 平均"与"按有效 token 加权"的差异
- 正确计算 perplexity，并给指数设上限
- 计算偏好准确率，并写出可复现的报告

用法：
    uv run python labs/37_evaluation.py
"""

import json
import math
import tempfile
from pathlib import Path

from _common import banner, check, configure_console_output, expect, key_points, next_step

LOSSES = [1.0, 3.0]
TOKENS = [100, 10]
PPL_LIMIT = 20.0


def naive_mean(losses):
    return sum(losses) / len(losses)


def token_weighted(losses, tokens):
    return sum(loss * n for loss, n in zip(losses, tokens, strict=True)) / sum(tokens)


def safe_perplexity(loss: float, limit: float = PPL_LIMIT) -> float:
    return math.exp(min(loss, limit))


def preference_accuracy(chosen, rejected) -> float:
    return sum(1 for c, r in zip(chosen, rejected, strict=True) if c > r) / len(chosen)


def main():
    configure_console_output()
    banner("Lab 37: 评估")
    print("模型好不好，一半取决于模型，一半取决于口径。")
    print()

    naive = naive_mean(LOSSES)
    weighted = token_weighted(LOSSES, TOKENS)
    print(f"[1] loss：按 batch 平均 {naive:.4f} vs 按 token 加权 {weighted:.4f}")
    check(abs(weighted - 1.181818) < 1e-5, "100/10 token 的加权结果为 1.18")
    check(weighted < naive, "短样本不该和长样本等权")

    ppl = safe_perplexity(weighted)
    print(f"[2] perplexity = exp({weighted:.4f}) = {ppl:.4f}")
    check(abs(ppl - math.exp(weighted)) < 1e-9, "perplexity 是 loss 的指数")

    capped = safe_perplexity(50.0)
    print(f"[3] loss=50 截断为 {capped:.2f}")
    check(capped == math.exp(PPL_LIMIT), "超大 loss 被截断而不是溢出")

    chosen = [1.2, 0.8, 2.1, 0.3]
    rejected = [0.4, 1.0, 1.5, 0.9]
    accuracy = preference_accuracy(chosen, rejected)
    print(f"[4] 偏好准确率 {accuracy:.0%}")
    check(accuracy == 0.5, "4 对里 2 对 chosen 更高")

    report = {
        "stage": "eval-demo",
        "samples": len(LOSSES),
        "valid_tokens": sum(TOKENS),
        "loss": round(weighted, 6),
        "perplexity": round(ppl, 6),
        "preference_accuracy": accuracy,
    }
    with tempfile.TemporaryDirectory() as tmp:
        path = Path(tmp) / "metrics.json"
        path.write_text(json.dumps(report, ensure_ascii=False), encoding="utf-8")
        loaded = json.loads(path.read_text(encoding="utf-8"))
    check(set(loaded) >= {"loss", "perplexity", "valid_tokens"}, "报告字段齐全")
    check(loaded["valid_tokens"] == 110, "有效 token 数是 110")

    expect(
        [
            "按 token 加权 1.18，按 batch 平均 2.00",
            "perplexity = exp(loss)，超大 loss 被截断",
            "偏好准确率 = chosen 严格更高的占比",
            "报告可落盘并读回",
        ]
    )
    key_points(
        [
            "分母是有效 token（labels != -100），不是 batch×seq",
            "perplexity 是 loss 的指数，必须防溢出",
            "偏好准确率用严格大于，相等不算学会",
            "指标要写成产物，而不是日志",
        ]
    )
    print()
    next_step("跑 labs/38_serving.py，把模型变成可调用的接口")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `TOKENS` 改成 `[10, 100]`"""
EXPECT = """加权结果不变，说明交换顺序不影响加权平均"""
