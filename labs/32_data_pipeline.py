"""
Lab 32: 数据管线

实验目标：
- 把格式混乱的原始记录（三种 schema）统一成训练格式，并按内容去重
- 用固定 seed 打散，验证「同 seed 两次结果一致」
- 把变长序列写进 memmap + 索引，验证文件大小 = 4 字节 × token 数
- 对比「随机取样」与「长度分桶」的 padding 浪费
- 给产物算指纹，验证改一个字节就能被发现

用法：
    uv run python labs/32_data_pipeline.py
"""

import hashlib
import json
import random
from pathlib import Path

import numpy as np
from _common import banner, check, configure_console_output, expect, key_points, next_step

SEED = 42
SEQ_BATCH = 8
VOCAB = 500
WORK = Path("data") / "processed" / "lab32_demo"


# ============================================
# 原始数据：故意做成三种 schema + 重复
# ============================================
def build_raw_records(count: int = 200) -> list[dict]:
    """造三种格式的"脏数据"：纯文本、instruction/output、messages。"""
    generator = random.Random(SEED)
    words = [
        "模型",
        "训练",
        "数据",
        "梯度",
        "注意力",
        "词表",
        "loss",
        "推理",
        "批次",
        "归一化",
        "残差",
        "采样",
        "解码",
        "显存",
        "对齐",
    ]
    records: list[dict] = []
    for index in range(count):
        length = generator.randint(3, 60)
        text = "".join(generator.choice(words) for _ in range(length))
        style = index % 3
        if style == 0:
            records.append({"text": text})
        elif style == 1:
            records.append({"instruction": "解释一下", "output": text})
        else:
            records.append(
                {
                    "messages": [
                        {"role": "user", "content": "讲讲"},
                        {"role": "assistant", "content": text},
                    ]
                }
            )
    # 塞两条完全重复的记录，模拟真实语料里的重复样本
    records.append(dict(records[7]))
    records.append(dict(records[11]))
    return records


def tokenize(text: str) -> list[int]:
    """字符级"分词"：不依赖外部 tokenizer，但保留变长特征。"""
    return [(ord(char) % VOCAB) + 1 for char in text if not char.isspace()]


def normalize(record: dict) -> tuple[str, list[int]]:
    """把三种 schema 统一成 (纯文本, token ids)。"""
    if "text" in record:
        text = record["text"]
    elif "output" in record:
        text = record["output"]
    elif "messages" in record:
        text = record["messages"][-1]["content"]
    else:
        raise ValueError(f"无法识别的记录格式: {list(record)}")
    return text, tokenize(text)


# ============================================
# 管线步骤
# ============================================
def dedupe(records: list[dict]) -> list[dict]:
    """按规范化后的整条内容去重，保留第一次出现的顺序。"""
    seen: set[str] = set()
    unique: list[dict] = []
    for record in records:
        text, _ = normalize(record)
        if text in seen:
            continue
        seen.add(text)
        unique.append(record)
    return unique


def shuffle(records: list[dict], seed: int) -> list[dict]:
    """固定 seed 打散；同一份数据 + 同一个 seed = 同一个顺序。"""
    ordered = list(records)
    random.Random(seed).shuffle(ordered)
    return ordered


def write_memmap(records: list[dict], root: Path) -> tuple[Path, Path, int]:
    """把所有 token 写成一个 int32 数组，索引单独存 offset/length。"""
    root.mkdir(parents=True, exist_ok=True)
    bin_path = root / "tokens.bin"
    index_path = root / "index.json"

    tokens: list[int] = []
    index: list[list[int]] = []
    for record in records:
        _, ids = normalize(record)
        index.append([len(tokens), len(ids)])
        tokens.extend(ids)

    array = np.asarray(tokens, dtype=np.int32)
    memory = np.memmap(bin_path, dtype=np.int32, mode="w+", shape=array.shape)
    memory[:] = array
    memory.flush()
    del memory

    index_path.write_text(json.dumps({"count": len(index), "items": index}), encoding="utf-8")
    return bin_path, index_path, len(tokens)


def load_sequence(bin_path: Path, offset: int, length: int) -> np.ndarray:
    """按索引从 memmap 里读一条序列，不把整个文件读进内存。"""
    memory = np.memmap(bin_path, dtype=np.int32, mode="r")
    sequence = np.array(memory[offset : offset + length])
    del memory
    return sequence


def padding_stats(lengths: list[int], batches: list[list[int]]) -> tuple[int, int]:
    """返回 (padding token 数, 总槽位数)。"""
    padding = 0
    slots = 0
    for batch in batches:
        widest = max(lengths[index] for index in batch)
        padding += widest * len(batch) - sum(lengths[index] for index in batch)
        slots += widest * len(batch)
    return padding, slots


def make_batches(order: list[int], size: int) -> list[list[int]]:
    return [order[index : index + size] for index in range(0, len(order), size)]


def fingerprint(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for block in iter(lambda: handle.read(1 << 20), b""):
            digest.update(block)
    return digest.hexdigest()[:16]


def main():
    configure_console_output()
    banner("Lab 32: 数据管线")
    print("一份语料要经过：转换 → 去重 → 打散 → 切分 → 落盘 → 分桶 → 指纹。")
    print("这个实验把每一步都跑一遍，并且给每一步一个可验证的判据。")
    print()

    # [1] 原始数据
    raw = build_raw_records()
    print(f"[1] 原始记录：{len(raw)} 条，三种 schema")
    print(f"  例 1: {list(raw[0])}")
    print(f"  例 2: {list(raw[1])}")
    print(f"  例 3: {list(raw[2])}")
    print()

    # [2] 统一格式 + 去重
    print("[2] 统一格式并去重")
    unique = dedupe(raw)
    removed = len(raw) - len(unique)
    print(f"  {len(raw)} 条 → {len(unique)} 条（去掉 {removed} 条重复）")
    check(removed == 2, "按内容去重去掉了 2 条重复样本")
    print()

    # [3] 可复现打散
    print("[3] 固定 seed 打散两次，比较前 5 条")
    first = shuffle(unique, SEED)
    second = shuffle(unique, SEED)
    head_first = [normalize(item)[0][:6] for item in first[:5]]
    head_second = [normalize(item)[0][:6] for item in second[:5]]
    print(f"  第一次: {head_first}")
    print(f"  第二次: {head_second}")
    check(head_first == head_second, "同 seed 两次打散结果一致")
    print()

    # [4] 落盘：memmap + 索引
    print("[4] 写 memmap 与索引")
    bin_path, index_path, total_tokens = write_memmap(first, WORK)
    size = bin_path.stat().st_size
    print(f"  {bin_path.as_posix()}：{size / 1024:.1f} KB")
    print(f"  {index_path.as_posix()}：{len(unique)} 条索引")
    check(size == 4 * total_tokens, "int32 落盘大小 = 4 字节 × token 数")
    index = json.loads(index_path.read_text(encoding="utf-8"))
    offset, length = index["items"][0]
    restored = load_sequence(bin_path, offset, length)
    expected = normalize(first[0])[1]
    check(list(restored) == expected, "按索引读回的序列与原始 token 一致")
    print(f"  抽查第 1 条：offset={offset} length={length}，读回 {len(restored)} 个 token")
    print()

    # [5] padding 浪费：随机 vs 分桶
    print("[5] 随机取样 vs 长度分桶，比较 padding 浪费")
    lengths = [item[1] for item in index["items"]]
    random_order = list(range(len(lengths)))
    random.Random(SEED).shuffle(random_order)
    random_batches = make_batches(random_order, SEQ_BATCH)
    random_pad, random_slots = padding_stats(lengths, random_batches)

    bucketed_order = sorted(range(len(lengths)), key=lambda i: lengths[i])
    bucketed_batches = make_batches(bucketed_order, SEQ_BATCH)
    bucket_pad, bucket_slots = padding_stats(lengths, bucketed_batches)

    random_ratio = random_pad / random_slots
    bucket_ratio = bucket_pad / bucket_slots
    print(f"  随机取样：padding {random_pad}/{random_slots} = {random_ratio:.1%}")
    print(f"  长度分桶：padding {bucket_pad}/{bucket_slots} = {bucket_ratio:.1%}")
    check(bucket_ratio < random_ratio / 2, "长度分桶把 padding 浪费至少减半")
    print()

    # [6] 指纹
    print("[6] 指纹：改一个字节就能发现")
    before = fingerprint(bin_path)
    with bin_path.open("r+b") as handle:
        original = handle.read(1)
        handle.seek(0)
        handle.write(bytes([(original[0] + 1) % 256]))
    after = fingerprint(bin_path)
    with bin_path.open("r+b") as handle:
        handle.seek(0)
        handle.write(original)
    restored_fp = fingerprint(bin_path)
    print(f"  原始: {before}")
    print(f"  改动: {after}")
    check(before != after, "内容改动后指纹变化")
    check(restored_fp == before, "改回原字节后指纹恢复")
    print()

    # [7] 结论
    expect(
        [
            "三种 schema 被统一，2 条重复被去掉",
            "同 seed 两次打散顺序完全一致",
            "memmap 文件大小 = 4 × token 数，按索引可精确读回",
            "长度分桶把 padding 浪费压到随机取样的一半以下",
            "改一个字节，文件指纹立刻变化",
        ]
    )
    key_points(
        [
            "数据管线 = 统一格式 → 去重 → 可复现打散 → 定长/变长组织 → 落盘 → 分桶",
            "memmap 让「读第 i 条」变成一次 seek，不用把全量数据读进内存",
            "分桶不是「更快的算法」，而是「更少的无效 padding」",
            "指纹是数据版本的身份证：换了数据就不该复用同一个 checkpoint",
        ]
    )
    print()
    next_step("跑 labs/33_control_plane.py，看任务状态与中断是怎么被管住的")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `SEQ_BATCH` 从 `8` 改成 `4`"""
EXPECT = """分桶的 padding 比例更低，但两种方式的差距变小"""
