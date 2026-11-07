"""
第 7 步示例：评估口径与报告。

运行：
    uv run python docs/build/examples/step07_eval.py
"""

from __future__ import annotations

import json
import math
import tempfile
from pathlib import Path

LOSSES = [1.0, 3.0]
TOKENS = [100, 10]
PPL_LIMIT = 20.0


def naive_mean(losses: list[float]) -> float:
    return sum(losses) / len(losses)


def token_weighted(losses: list[float], tokens: list[int]) -> float:
    return sum(loss * n for loss, n in zip(losses, tokens, strict=True)) / sum(tokens)


def safe_perplexity(loss: float, limit: float = PPL_LIMIT) -> float:
    return math.exp(min(loss, limit))


def preference_accuracy(chosen: list[float], rejected: list[float]) -> float:
    assert len(chosen) == len(rejected) and chosen
    return sum(1 for c, r in zip(chosen, rejected, strict=True) if c > r) / len(chosen)


def build_report() -> dict:
    weighted = token_weighted(LOSSES, TOKENS)
    return {
        "schema_version": 1,
        "stage": "eval-demo",
        "samples": len(LOSSES),
        "valid_tokens": sum(TOKENS),
        "loss": round(weighted, 6),
        "perplexity": round(safe_perplexity(weighted), 6),
        "perplexity_truncated": weighted > PPL_LIMIT,
        "preference_accuracy": preference_accuracy([1.2, 0.8, 2.1, 0.3], [0.4, 1.0, 1.5, 0.9]),
    }


def main() -> int:
    print("=" * 62)
    print("  第 7 步：评估")
    print("=" * 62)
    print()

    # [1] 两种平均
    naive = naive_mean(LOSSES)
    weighted = token_weighted(LOSSES, TOKENS)
    print(f"[1] loss：按 batch 平均 {naive:.4f} vs 按 token 加权 {weighted:.4f}")
    assert abs(weighted - 1.181818) < 1e-5, "100/10 token 的加权结果应为 1.18"
    assert weighted < naive, "短样本不该和长样本等权"

    # [2] perplexity
    ppl = safe_perplexity(weighted)
    print(f"[2] perplexity = exp({weighted:.4f}) = {ppl:.4f}")
    assert abs(ppl - math.exp(weighted)) < 1e-9

    capped = safe_perplexity(50.0)
    print(f"    loss=50 时截断为 exp({PPL_LIMIT}) = {capped:.2f}")
    assert capped == math.exp(PPL_LIMIT), "超大 loss 应被截断，而不是溢出"

    # [3] 偏好准确率
    chosen = [1.2, 0.8, 2.1, 0.3]
    rejected = [0.4, 1.0, 1.5, 0.9]
    accuracy = preference_accuracy(chosen, rejected)
    print(f"[3] 偏好准确率 = {accuracy:.0%}（4 对里 2 对 chosen 更高）")
    assert accuracy == 0.5

    # [4] 报告落盘并读回
    report = build_report()
    with tempfile.TemporaryDirectory() as tmp:
        path = Path(tmp) / "metrics.json"
        path.write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
        loaded = json.loads(path.read_text(encoding="utf-8"))
    print(f"[4] 报告字段：{sorted(loaded)}")
    for key in ("stage", "samples", "valid_tokens", "loss", "perplexity", "preference_accuracy"):
        assert key in loaded, f"报告缺少 {key}"
    assert loaded["valid_tokens"] == 110

    print()
    print("✅ 评估通过：加权口径、perplexity、偏好准确率、报告可读回")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
