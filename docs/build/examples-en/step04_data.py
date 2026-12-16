"""
Step 4 example: the data pipeline (normalize → dedupe → shuffle → memmap → bucket → fingerprint).

Usage:
    uv run python docs/build/examples-en/step04_data.py

Data is generated and cleaned up in a temporary directory, so the repository stays clean.
"""

from __future__ import annotations

import hashlib
import json
import random
import tempfile
from pathlib import Path

import numpy as np

SEED = 7
SEQ_BATCH = 8
VOCAB = 256


def build_raw(count: int = 120) -> list[dict]:
    """Raw records in three schemas, plus two exact duplicates."""
    generator = random.Random(SEED)
    words = ["model", "data", "gradient", "attention", "vocabulary", "inference", "batch", "memory"]
    records = []
    for index in range(count):
        text = "".join(generator.choice(words) for _ in range(generator.randint(3, 60)))
        style = index % 3
        if style == 0:
            records.append({"text": text})
        elif style == 1:
            records.append({"instruction": "Explain", "output": text})
        else:
            records.append(
                {
                    "messages": [
                        {"role": "user", "content": "Tell me"},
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
    raise ValueError(f"Unknown record format: {list(record)}")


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


def shuffle(records: list[dict], seed: int) -> list[dict]:
    ordered = list(records)
    random.Random(seed).shuffle(ordered)
    return ordered


def write_memmap(records: list[dict], root: Path) -> tuple[Path, Path, int]:
    tokens: list[int] = []
    index: list[list[int]] = []
    for record in records:
        ids = tokenize(normalize(record))
        index.append([len(tokens), len(ids)])
        tokens.extend(ids)
    bin_path = root / "tokens.bin"
    array = np.asarray(tokens, dtype=np.int32)
    memory = np.memmap(bin_path, dtype=np.int32, mode="w+", shape=array.shape)
    memory[:] = array
    memory.flush()
    del memory
    index_path = root / "index.json"
    index_path.write_text(json.dumps({"items": index}), encoding="utf-8")
    return bin_path, index_path, len(tokens)


def padding_stats(lengths: list[int], batches: list[list[int]]) -> tuple[int, int]:
    padding = slots = 0
    for batch in batches:
        widest = max(lengths[i] for i in batch)
        padding += widest * len(batch) - sum(lengths[i] for i in batch)
        slots += widest * len(batch)
    return padding, slots


def batches_of(order: list[int], size: int) -> list[list[int]]:
    return [order[i : i + size] for i in range(0, len(order), size)]


def fingerprint(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for block in iter(lambda: handle.read(1 << 20), b""):
            digest.update(block)
    return digest.hexdigest()[:12]


def main() -> int:
    print("=" * 62)
    print("  Step 4: Data pipeline")
    print("=" * 62)
    print()

    raw = build_raw()
    print(f"[1] {len(raw)} raw records across three schemas")

    unique = dedupe(raw)
    print(f"[2] {len(unique)} records after dedupe ({len(raw) - len(unique)} removed)")
    assert len(raw) - len(unique) == 2

    first = shuffle(unique, SEED)
    second = shuffle(unique, SEED)
    head = [normalize(item)[:6] for item in first[:5]]
    assert head == [normalize(item)[:6] for item in second[:5]]
    print(f"[3] Two shuffles with the same seed match: {head}")

    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        bin_path, index_path, total = write_memmap(first, root)
        size = bin_path.stat().st_size
        print(f"[4] Wrote {bin_path.name}: {size / 1024:.1f} KB, {total} tokens")
        assert size == 4 * total

        items = json.loads(index_path.read_text(encoding="utf-8"))["items"]
        lengths = [length for _, length in items]

        random_order = list(range(len(lengths)))
        random.Random(SEED).shuffle(random_order)
        random_pad, random_slots = padding_stats(lengths, batches_of(random_order, SEQ_BATCH))

        bucket_order = sorted(range(len(lengths)), key=lambda i: lengths[i])
        bucket_pad, bucket_slots = padding_stats(lengths, batches_of(bucket_order, SEQ_BATCH))

        random_ratio = random_pad / random_slots
        bucket_ratio = bucket_pad / bucket_slots
        print(f"[5] padding: random {random_ratio:.1%} vs bucketed {bucket_ratio:.1%}")
        assert bucket_ratio < random_ratio / 2, "Bucketing should significantly reduce padding"

        before = fingerprint(bin_path)
        with bin_path.open("r+b") as handle:
            original = handle.read(1)
            handle.seek(0)
            handle.write(bytes([(original[0] + 1) % 256]))
        after = fingerprint(bin_path)
        with bin_path.open("r+b") as handle:
            handle.seek(0)
            handle.write(original)
        print(
            f"[6] fingerprint: {before} → {after} "
            f"(restored after reverting: {fingerprint(bin_path) == before})"
        )
        assert before != after and fingerprint(bin_path) == before

    print()
    print(
        "✅ Pipeline passed: normalize / dedupe / reproducible shuffle / file size / bucketing / fingerprint"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
