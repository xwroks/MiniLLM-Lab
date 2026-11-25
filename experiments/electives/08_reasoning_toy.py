"""推理 toy：合成算术题 + verifier 的 test-time compute（纯 Python，CPU）。

不是 LLM 推理，也不训练策略；它只演示：多采样 + verifier 如何提高正确率，成本如何上升。
"""

from __future__ import annotations

import random
from collections import Counter

SEED = 7
QUESTIONS = 24
K_VALUES = (1, 2, 4, 8)


def candidates(a: int, b: int) -> list[int]:
    correct = a + b
    return [
        correct,
        correct + 1,
        correct - 1,
        correct + 2,
        correct - 2,
        correct + 10,
        correct - 10,
        correct + 3,
    ]


def main() -> None:
    print("推理 toy：算术题 + verifier 的 test-time compute（simulation）")
    print("=" * 62)
    rng = random.Random(SEED)
    problems = [(rng.randint(1, 20), rng.randint(1, 20)) for _ in range(QUESTIONS)]

    print(f"{'k':>2}  {'best-of-k':>10}  {'majority':>9}  {'调用次数':>8}")
    for k in K_VALUES:
        best_hits = 0
        majority_hits = 0
        for a, b in problems:
            pool = candidates(a, b)
            correct = a + b
            sampled = [pool[rng.randrange(len(pool))] for _ in range(k)]
            if any(value == correct for value in sampled):
                best_hits += 1
            majority = Counter(sampled).most_common(1)[0][0]
            if majority == correct:
                majority_hits += 1
        print(
            f"{k:>2}  {best_hits / QUESTIONS:>10.1%}  "
            f"{majority_hits / QUESTIONS:>9.1%}  {k * QUESTIONS:>8}"
        )

    print()
    print("best-of-k：采样 k 个候选，verifier 只要发现一个正确就通过。")
    print("majority：不看 verifier，直接取多数答案；错误模式一致时会被带偏。")
    print("边界：这是合成候选与规则 verifier，不是 LLM；真实推理模型需要策略、奖励和任务评估。")


if __name__ == "__main__":
    main()
