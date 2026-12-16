"""
Step 7 example: evaluation conventions and reports.

Usage:
    uv run python docs/build/examples-en/step07_eval.py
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
    print("  Step 7: Evaluation")
    print("=" * 62)
    print()

    # [1] Two averaging methods
    naive = naive_mean(LOSSES)
    weighted = token_weighted(LOSSES, TOKENS)
    print(f"[1] loss: batch average {naive:.4f} vs token-weighted {weighted:.4f}")
    assert abs(weighted - 1.181818) < 1e-5, "The weighted result for 100/10 tokens should be 1.18"
    assert weighted < naive, "Short samples should not carry the same weight as long samples"

    # [2] perplexity
    ppl = safe_perplexity(weighted)
    print(f"[2] perplexity = exp({weighted:.4f}) = {ppl:.4f}")
    assert abs(ppl - math.exp(weighted)) < 1e-9

    capped = safe_perplexity(50.0)
    print(f"    loss=50 capped to exp({PPL_LIMIT}) = {capped:.2f}")
    assert capped == math.exp(PPL_LIMIT), "An oversized loss should be capped, not overflow"

    # [3] Preference accuracy
    chosen = [1.2, 0.8, 2.1, 0.3]
    rejected = [0.4, 1.0, 1.5, 0.9]
    accuracy = preference_accuracy(chosen, rejected)
    print(f"[3] preference accuracy = {accuracy:.0%} (2 of 4 pairs have a higher chosen score)")
    assert accuracy == 0.5

    # [4] Write the report to disk and read it back
    report = build_report()
    with tempfile.TemporaryDirectory() as tmp:
        path = Path(tmp) / "metrics.json"
        path.write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
        loaded = json.loads(path.read_text(encoding="utf-8"))
    print(f"[4] Report fields: {sorted(loaded)}")
    for key in ("stage", "samples", "valid_tokens", "loss", "perplexity", "preference_accuracy"):
        assert key in loaded, f"Report is missing {key}"
    assert loaded["valid_tokens"] == 110

    print()
    print(
        "✅ Evaluation passed: weighted convention, perplexity, preference accuracy, readable report"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
