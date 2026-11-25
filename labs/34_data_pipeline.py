"""
Lab 34: 数据管线

实验目标：
- 把三种 schema 的原始记录规范化、去重、按 seed 打散
- 用 memmap + 索引落盘，并用文件大小验证
- 用长度分桶把 padding 浪费压下来
- 用指纹发现"数据被改过"

用法：
    uv run python labs/34_data_pipeline.py
"""

import hashlib
import json
import random
import tempfile
from pathlib import Path

import numpy as np
from _common import banner, check, configure_console_output, expect, key_points, next_step

# 语料内容与打散顺序用两个独立种子：
# 只改 SHUFFLE_SEED 时，文本、去重条数和 token 总数都不变，只有顺序/指纹变；
# 想换一批合成文本才改 CORPUS_SEED。
CORPUS_SEED = 7
SHUFFLE_SEED = 7
SEQ_BATCH = 8
VOCAB = 256


def build_raw(count: int = 120) -> list[dict]:
    generator = random.Random(CORPUS_SEED)
    words = ["模型", "数据", "梯度", "注意力", "词表", "推理", "批", "显存"]
    records = []
    for index in range(count):
        text = "".join(generator.choice(words) for _ in range(generator.randint(3, 60)))
        style = index % 3
        if style == 0:
            records.append({"text": text})
        elif style == 1:
            records.append({"instruction": "解释", "output": text})
        else:
            records.append(
                {
                    "messages": [
                        {"role": "user", "content": "讲"},
                        {"role": "assistant", "content": text},
                    ]
                }
            )
    records.append(dict(records[5]))
    records.append(dict(records[9]))
    return records


def normalize(record: dict) -> str:
    if "text" in record:
        return record["text"]
    if "output" in record:
        return record["output"]
    if "messages" in record:
        return record["messages"][-1]["content"]
    raise ValueError(f"未知记录格式: {list(record)}")


def tokenize(text: str) -> list[int]:
    return [(ord(char) % VOCAB) + 1 for char in text if not char.isspace()]


def dedupe(records: list[dict]) -> list[dict]:
    seen, kept = set(), []
    for record in records:
        text = normalize(record)
        if text in seen:
            continue
        seen.add(text)
        kept.append(record)
    return kept


def shuffled(records: list[dict], seed: int) -> list[dict]:
    ordered = list(records)
    random.Random(seed).shuffle(ordered)
    return ordered


def write_memmap(records: list[dict], root: Path) -> tuple[Path, list[list[int]], int]:
    tokens: list[int] = []
    index: list[list[int]] = []
    for record in records:
        ids = tokenize(normalize(record))
        index.append([len(tokens), len(ids)])
        tokens.extend(ids)
    path = root / "tokens.bin"
    array = np.asarray(tokens, dtype=np.int32)
    memory = np.memmap(path, dtype=np.int32, mode="w+", shape=array.shape)
    memory[:] = array
    memory.flush()
    del memory
    (root / "index.json").write_text(json.dumps({"items": index}), encoding="utf-8")
    return path, index, len(tokens)


def padding_ratio(lengths: list[int], order: list[int]) -> float:
    padding = slots = 0
    for start in range(0, len(order), SEQ_BATCH):
        batch = order[start : start + SEQ_BATCH]
        widest = max(lengths[i] for i in batch)
        padding += widest * len(batch) - sum(lengths[i] for i in batch)
        slots += widest * len(batch)
    return padding / slots


def fingerprint(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for block in iter(lambda: handle.read(1 << 20), b""):
            digest.update(block)
    return digest.hexdigest()[:12]


def main():
    configure_console_output()
    banner("Lab 34: 数据管线")
    print("原始文本 → 规范化 → 去重 → 打散 → 落盘 → 分桶 → 指纹。")
    print()

    raw = build_raw()
    print(f"[1] 原始记录 {len(raw)} 条，三种 schema")
    unique = dedupe(raw)
    removed = len(raw) - len(unique)
    print(f"[2] 去重后 {len(unique)} 条（去掉 {removed} 条）")
    check(removed == 2, "按内容去重去掉 2 条重复")

    first = shuffled(unique, SHUFFLE_SEED)
    second = shuffled(unique, SHUFFLE_SEED)
    check(
        [normalize(item)[:6] for item in first[:5]] == [normalize(item)[:6] for item in second[:5]],
        "同 seed 两次打散结果一致",
    )

    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        path, index, total = write_memmap(first, root)
        size = path.stat().st_size
        print(f"[3] 落盘 {size / 1024:.1f} KB / token {total}")
        check(size == 4 * total, "int32 落盘大小 = 4 字节 × token 数")

        lengths = [length for _, length in index]
        random_order = list(range(len(lengths)))
        random.Random(SHUFFLE_SEED).shuffle(random_order)
        random_ratio = padding_ratio(lengths, random_order)
        bucket_ratio = padding_ratio(lengths, sorted(range(len(lengths)), key=lambda i: lengths[i]))
        print(f"[4] padding：随机 {random_ratio:.1%} vs 分桶 {bucket_ratio:.1%}")
        check(bucket_ratio < random_ratio / 2, "分桶把 padding 浪费至少减半")

        before = fingerprint(path)
        with path.open("r+b") as handle:
            original = handle.read(1)
            handle.seek(0)
            handle.write(bytes([(original[0] + 1) % 256]))
        after = fingerprint(path)
        with path.open("r+b") as handle:
            handle.seek(0)
            handle.write(original)
        print(f"[5] 指纹 {before} → {after}")
        check(before != after, "改一个字节指纹就变")
        check(fingerprint(path) == before, "改回后指纹恢复")

    expect(
        [
            "三种 schema 统一，2 条重复被去掉",
            "同 seed 打散可复现",
            "memmap 大小 = 4 × token 数",
            "分桶显著降低 padding",
            "改一个字节指纹变化",
        ]
    )
    key_points(
        [
            "管线 = 规范化 → 去重 → 打散 → 落盘 → 分桶 → 指纹",
            "memmap + 索引让内存与数据总量解耦",
            "分桶省的是无效 padding，不是算法复杂度",
            "指纹让'换了数据'无法悄悄发生",
        ]
    )
    print()
    next_step("跑 labs/35_training_core.py，把数据接进真实前向与反向")


if __name__ == "__main__":
    main()


def _ragged_offsets(lengths: list[int]) -> list[list[int]]:
    """变长布局的 offsets：第 i 条样本占 [start, end) 这段平铺 token。"""
    offsets = []
    cursor = 0
    for length in lengths:
        offsets.append([cursor, cursor + length])
        cursor += length
    return offsets


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：随机取样与长度分桶的 padding 比例。

    与正文 [4] 同口径：同一份数据、同一个 SEQ_BATCH、同一个 padding_ratio。
    """
    raw = build_raw()
    unique = dedupe(raw)
    first = shuffled(unique, SHUFFLE_SEED)
    lengths = []
    for record in first:
        lengths.append(len(tokenize(normalize(record))))
    random_order = list(range(len(lengths)))
    random.Random(SHUFFLE_SEED).shuffle(random_order)
    random_ratio = padding_ratio(lengths, random_order)
    bucket_ratio = padding_ratio(lengths, sorted(range(len(lengths)), key=lambda i: lengths[i]))
    bucket_sizes = sorted(lengths)
    return {
        "id": chart_id or "packing-bucketing",
        # 变长布局：token 首尾相接平铺，offsets 记录每条样本的起止。
        "offsets": _ragged_offsets(lengths[:12]),
        "flat_tokens": sum(lengths),
        "records": len(lengths),
        "seq_batch": SEQ_BATCH,
        "random_ratio": round(random_ratio, 6),
        "bucket_ratio": round(bucket_ratio, 6),
        "min_len": min(lengths),
        "max_len": max(lengths),
        "bucket_samples": bucket_sizes[:40],
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `SEQ_BATCH` 从 `8` 改成 `2`"""
EXPECT = """随机取样与分桶的 padding 差距发生变化"""
