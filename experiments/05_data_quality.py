"""数据质量最小实验：精确去重、PII 扫描、benchmark 5-gram 去污染。

样本是固定的合成数据，输出可复现；它演示的是检查口径，不是真实数据规模。
"""

from __future__ import annotations

import re

RECORDS = [
    "小猫喜欢在阳光下睡觉。",
    "小猫喜欢在阳光下睡觉。",  # 精确重复
    "联系我们：13800138000 或 user@example.com",
    "退款政策：7 天内可退，特殊情况除外。",
    "What is the capital of France? Paris is the capital of France.",
    "What is the capital of France? Paris is the capital of France.",  # 重复
    "这是一段普通的中文训练文本，用来演示去重和污染检查。",
]

BENCHMARK = "What is the capital of France? Paris is the capital of France."
PHONE = re.compile(r"1[3-9]\d{9}")
EMAIL = re.compile(r"[\w.+-]+@[\w-]+\.\w+")
TOKEN = re.compile(r"[一-鿿]|\w+")
N = 5


def ngrams(text: str, n: int = N) -> set[tuple[str, ...]]:
    tokens = TOKEN.findall(text.lower())
    return {tuple(tokens[i : i + n]) for i in range(max(0, len(tokens) - n + 1))}


def quality_stats() -> dict:
    """返回三条门禁的同一份统计，供 main 与图表共用。"""
    seen, kept = set(), []
    for record in RECORDS:
        if record in seen:
            continue
        seen.add(record)
        kept.append(record)

    phones = [m.group(0) for record in kept for m in PHONE.finditer(record)]
    emails = [m.group(0) for record in kept for m in EMAIL.finditer(record)]

    benchmark_ngrams = ngrams(BENCHMARK)
    contaminated = []
    ratios = []
    for record in kept:
        overlap = len(ngrams(record) & benchmark_ngrams)
        ratio = overlap / max(1, len(benchmark_ngrams))
        ratios.append(ratio)
        if overlap >= 2:
            contaminated.append((record[:36], overlap))

    return {
        "raw": len(RECORDS),
        "after_dedup": len(kept),
        "after_decontam": len(kept) - len(contaminated),
        "dedup_rate": round((len(RECORDS) - len(kept)) / len(RECORDS), 3),
        "phone_hits": len(phones),
        "email_hits": len(emails),
        "pii_hits": len(phones) + len(emails),
        "benchmark_overlap": round(max(ratios), 3),
        "contaminated": len(contaminated),
        "contaminated_samples": contaminated,
    }


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的同一份数据质量统计。"""
    return {"id": chart_id or "data-quality-funnel", **quality_stats()}


def main() -> None:
    print("数据质量最小实验：去重 / PII / 去污染")
    print("=" * 52)

    stats = quality_stats()
    print(f"原始条数: {stats['raw']}")
    print(f"精确去重后: {stats['after_dedup']}")
    print(f"去重率: {stats['dedup_rate']:.1%}")
    print(f"手机号命中: {stats['phone_hits']}；邮箱命中: {stats['email_hits']}")

    print(f"benchmark 5-gram 覆盖率最高: {stats['benchmark_overlap']:.0%}")
    print(f"疑似污染条数（重叠 >= 2 个 5-gram）: {stats['contaminated']}")
    for text, overlap in stats["contaminated_samples"]:
        print(f"  - 重叠 {overlap}: {text}")

    print()
    print("口径：去重前后条数 + PII 命中 + benchmark 重叠；三项都要进数据卡。")
    print("注意：这是规则演示，真实项目需要语言识别、质量分类器和人工抽检。")


if __name__ == "__main__":
    main()
