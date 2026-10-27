"""可恢复长度分桶测试。"""

from __future__ import annotations

import random
import sys
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def flatten(batches):
    return [item for batch in batches for item in batch]


def test_sampler_covers_once_is_deterministic_and_resumable():
    from llm_lab.data.batching import LengthBucketBatchSampler

    lengths = [3, 9, 2, 8, 5, 1, 7, 4, 6, 10, 11]
    first = LengthBucketBatchSampler(lengths, 3, seed=17, bucket_size=6)
    second = LengthBucketBatchSampler(lengths, 3, seed=17, bucket_size=6)
    epoch0 = list(first)
    assert epoch0 == list(second)
    assert sorted(flatten(epoch0)) == list(range(len(lengths)))
    first.set_epoch(1)
    assert list(first) != epoch0
    assert (
        list(LengthBucketBatchSampler(lengths, 3, seed=17, bucket_size=6).batches_from(2))
        == epoch0[2:]
    )


def test_bucketing_reduces_padding_against_random_batches():
    from llm_lab.data.batching import LengthBucketBatchSampler, padding_tokens

    lengths = [1, 50, 2, 49, 3, 48, 4, 47, 5, 46, 6, 45]
    indices = list(range(len(lengths)))
    random.Random(4).shuffle(indices)
    random_batches = [indices[i : i + 3] for i in range(0, len(indices), 3)]
    bucketed = list(LengthBucketBatchSampler(lengths, 3, seed=4, bucket_size=12))
    assert padding_tokens(lengths, bucketed) < padding_tokens(lengths, random_batches)


def test_sampler_accepts_numpy_length_arrays():
    import numpy as np

    from llm_lab.data.batching import LengthBucketBatchSampler

    sampler = LengthBucketBatchSampler(np.asarray([3, 1, 2]), 2)
    assert sorted(flatten(list(sampler))) == [0, 1, 2]


def test_sampler_len_matches_actual_batches_at_bucket_boundaries():
    """桶边界处 drop_last 的损失按桶累计,__len__ 若按整除估算就会虚报。"""
    from llm_lab.data.batching import LengthBucketBatchSampler

    lengths = [5] * 16  # bucket_size=4、batch_size=3:每个桶尾部 1 个样本被丢弃
    sampler = LengthBucketBatchSampler(lengths, 3, seed=5, bucket_size=4, drop_last=True)
    assert len(sampler) == 4
    assert len(list(sampler)) == 4

    sampler = LengthBucketBatchSampler(lengths, 3, seed=5, bucket_size=4, drop_last=False)
    assert len(sampler) == 8
    assert len(list(sampler)) == 8


if __name__ == "__main__":
    tests = [
        test_sampler_covers_once_is_deterministic_and_resumable,
        test_bucketing_reduces_padding_against_random_batches,
        test_sampler_len_matches_actual_batches_at_bucket_boundaries,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} length bucketing tests")
