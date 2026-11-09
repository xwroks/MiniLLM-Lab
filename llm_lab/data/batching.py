"""确定性、可恢复的局部长度分桶。"""

from __future__ import annotations

import random
from collections.abc import Iterator, Sequence

import torch
from torch.utils.data import Sampler


class LengthBucketBatchSampler(Sampler[list[int]]):
    """按序列长度分桶的 batch 采样器：减少 padding，且给定 seed 后可复现。"""

    def __init__(
        self,
        lengths: Sequence[int],
        batch_size: int,
        *,
        seed: int = 42,
        bucket_size: int | None = None,
        drop_last: bool = False,
    ):
        if len(lengths) == 0 or batch_size <= 0:
            raise ValueError("lengths 不能为空且 batch_size 必须大于 0")
        self.lengths = [int(value) for value in lengths]
        self.batch_size = batch_size
        self.seed = seed
        self.bucket_size = bucket_size or batch_size * 20
        self.drop_last = drop_last
        if self.bucket_size < batch_size:
            raise ValueError("bucket_size 不能小于 batch_size")
        self.epoch = 0

    def set_epoch(self, epoch: int) -> None:
        self.epoch = int(epoch)

    def _batches(self) -> list[list[int]]:
        rng = random.Random(self.seed + self.epoch)
        indices = list(range(len(self.lengths)))
        rng.shuffle(indices)
        batches: list[list[int]] = []
        for offset in range(0, len(indices), self.bucket_size):
            bucket = indices[offset : offset + self.bucket_size]
            bucket.sort(key=self.lengths.__getitem__)
            for start in range(0, len(bucket), self.batch_size):
                batch = bucket[start : start + self.batch_size]
                if len(batch) == self.batch_size or not self.drop_last:
                    batches.append(batch)
        rng.shuffle(batches)
        return batches

    def __iter__(self) -> Iterator[list[int]]:
        return iter(self._batches())

    def __len__(self) -> int:
        # 必须与 _batches() 的真实产出一致:runner 用它推 total_updates,
        # 进而排 LR warmup/衰减曲线。按整除估算会在桶边界处偏差
        # (每个桶尾部不足 batch_size 的部分被 drop 掉,按桶累计)。
        return len(self._batches())

    def batches_from(self, batch_index: int) -> Iterator[list[int]]:
        return iter(self._batches()[batch_index:])


def padding_tokens(lengths: Sequence[int], batches: Sequence[Sequence[int]]) -> int:
    """统计按给定分桶打包后需要补多少 padding token（不修改原序列）。"""
    total = 0
    for batch in batches:
        maximum = max(lengths[index] for index in batch)
        total += maximum * len(batch) - sum(lengths[index] for index in batch)
    return total


def move_batch_to_device(batch, device):
    """把 batch 里的张量递归搬到指定设备，其余结构原样保留。

    训练与评估必须走同一份实现：只搬模型不搬输入，在有 CUDA 的机器上
    会直接报 "input is on cpu, different from other tensors on cuda"。
    """
    if torch.is_tensor(batch):
        return batch.to(device)
    if isinstance(batch, tuple):
        return tuple(move_batch_to_device(item, device) for item in batch)
    if isinstance(batch, list):
        return [move_batch_to_device(item, device) for item in batch]
    if isinstance(batch, dict):
        return {key: move_batch_to_device(item, device) for key, item in batch.items()}
    return batch


def crop_to_content(batch):
    """把 batch 的行宽裁到「本批最长有效内容」。

    被裁掉的列全部是标签为 -100 的 padding：它们不进 loss，也不会
    被有效位置注意力看到（padding 是尾部补齐）。行级分桶之后
    同批长度相近，这个裁剪能省掉大部分无效列的算力；形状不变时原样返回。
    """
    first = batch[0] if batch else None
    if not torch.is_tensor(first) or first.ndim < 2:
        return batch
    width = int(first.shape[-1])
    crop_width = 0
    found = False
    for value in batch:
        if not (
            torch.is_tensor(value)
            and value.ndim >= 2
            and value.shape[-1] == width
            and value.dtype == torch.long
        ):
            continue
        # 只扫描出一张 bool 掩码,has-pad 与列内容都从它归约:
        # 没有 -100 的张量(完全 packed 的 input/无 pad 标签)不参与定宽
        invalid = value.eq(-100)
        if not bool(invalid.any()):
            continue
        valid_col = ~invalid.all(dim=0)
        if not bool(valid_col.any()):
            continue
        crop_width = max(crop_width, int(torch.nonzero(valid_col)[-1]) + 1)
        found = True
    if not found or crop_width >= width:
        return batch
    return tuple(
        value[:, :crop_width]
        if torch.is_tensor(value) and value.ndim >= 2 and value.shape[-1] == width
        else value
        for value in batch
    )
