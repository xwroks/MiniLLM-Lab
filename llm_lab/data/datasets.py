"""基于 memmap 的训练数据集。

数据落盘有两种布局（meta 里的 `layout` 字段区分）：

- `ragged`（当前）：token 平铺存放 + `*_offsets.bin` 索引，第 i 条样本是
  `[offsets[i], offsets[i+1])` 区间。读取时按样本原长返回，padding 留到
  batch 阶段按「batch 内最长」补齐——短文本语料与异构语料都不浪费。
- `fixed`（旧格式，兼容读取）：`count × seq_len` 的定宽数组。

数据划分说明（train / val）：
- prepare 阶段按样本内容哈希把样本确定性划入验证集，行号存在
  `{stage}_val_indices.bin`（uint32 升序）。
- MemmapDataset(split="train") 读的是「验证集之外的全部样本」（默认），
  MemmapDataset(split="val") 读的恰好是验证集（评估专用，见 llm_lab/cli.py）。
- 没有划分索引文件说明数据是旧格式，直接报错并要求重新 prepare，
  避免旧数据混入新的评估语义。
"""

from __future__ import annotations

import json
from pathlib import Path

import numpy as np
import torch
from torch.utils.data import Dataset

_VALID_SPLITS = ("train", "val")

LAYOUT_FIXED = "fixed"
LAYOUT_RAGGED = "ragged"

# batch 里第几列是 labels：补齐时填 -100（不计 loss），其余列填 0。
_LABEL_COLUMNS = {1, 3}


def dynamic_collate(batch):
    """把变长样本补齐到 batch 内最长。

    ids 列用 0 兜底（tokenizer 没有 pad_token 时同样是 0），labels 列用
    -100（这些位置不进 loss）。DPO 的样本下标是 0 维张量，直接堆叠。
    定宽数据走这里也不会变形（每行本来就一样长）。
    """
    if not batch:
        return batch
    columns = list(zip(*batch, strict=False))
    result = []
    for position, column in enumerate(columns):
        first = column[0]
        if first.ndim == 1:
            width = max(int(item.shape[0]) for item in column)
            fill = -100 if position in _LABEL_COLUMNS else 0
            padded = []
            for item in column:
                missing = width - int(item.shape[0])
                if missing == 0:
                    padded.append(item)
                else:
                    padded.append(torch.cat([item, item.new_full((missing,), fill)]))
            result.append(torch.stack(padded))
        else:
            result.append(torch.stack([item.reshape(()) for item in column]))
    return tuple(result)


class _RaggedStore:
    """变长布局的读取端：token 平铺 + offsets 索引。"""

    def __init__(
        self,
        root: Path,
        ids_file: str,
        labels_file: str,
        offsets_file: str,
        count: int,
    ):
        offsets = np.memmap(root / offsets_file, dtype="<u4", mode="r", shape=(count + 1,))
        self.offsets = np.asarray(offsets)
        total = int(self.offsets[-1]) if count else 0
        self.ids = np.memmap(root / ids_file, dtype=np.int32, mode="r", shape=(total,))
        self.labels = np.memmap(root / labels_file, dtype=np.int32, mode="r", shape=(total,))

    def row(self, index: int) -> tuple[np.ndarray, np.ndarray]:
        start = int(self.offsets[index])
        end = int(self.offsets[index + 1])
        return self.ids[start:end], self.labels[start:end]


def _load_val_indices(root: Path, meta: dict, stage: str) -> np.ndarray:
    split = meta.get("split")
    if not isinstance(split, dict):
        raise ValueError(
            f"{stage} 数据清单缺少 train/val 划分字段；"
            "这是旧格式数据（或尚未运行过 prepare），请重新运行 MiniLLM-Lab prepare"
        )
    indices_file = split.get("indices_file")
    if not indices_file:
        raise ValueError(f"{stage} 数据清单的 split 缺少 indices_file 字段")
    path = root / indices_file
    if not path.exists():
        raise FileNotFoundError(f"找不到划分索引文件 {path}；请重新运行 MiniLLM-Lab prepare")
    if path.stat().st_size == 0:
        # 验证集为空是合法情况（小数据集按 5% 抽样可能一条都抽不到）：
        # 空文件不能 memmap，直接返回空数组，由 _SplitView 决定
        # 「val 不可用」还是「train 用全量」。
        return np.empty(0, dtype="<u4")
    indices = np.memmap(path, dtype="<u4", mode="r")[:]
    expected = int(split.get("val_count", indices.size))
    if int(indices.size) != expected:
        raise ValueError(
            f"{stage} 划分索引文件与 meta 不一致: {indices.size} != {expected}；"
            "请重新运行 MiniLLM-Lab prepare"
        )
    return np.asarray(indices)


class _SplitView:
    """根据 val 索引选出 train（补集）或 val（子集）的全局行号。"""

    def __init__(self, total: int, val_indices: np.ndarray, split: str):
        val = np.asarray(val_indices, dtype=np.int64)
        mask = np.ones(total, dtype=bool)
        if val.size:
            mask[val] = False
        if split == "val":
            indices = val
        else:
            indices = np.flatnonzero(mask)
        if indices.size == 0:
            kind = "验证集" if split == "val" else "训练集"
            raise ValueError(
                f"{kind} 为空（总样本 {total}），无法继续；请重新运行 MiniLLM-Lab prepare"
            )
        self.indices = indices


class MemmapDataset(Dataset):
    """从 memmap `.bin` + 索引读取 token 序列的数据集（变长或定宽）。"""

    def __init__(self, processed_dir: str | Path, stage: str, split: str = "train"):
        if split not in _VALID_SPLITS:
            raise ValueError(f"split 只能是 {' / '.join(_VALID_SPLITS)}，收到: {split}")
        root = Path(processed_dir)
        meta_path = root / f"{stage}_meta.json"
        if not meta_path.exists():
            raise FileNotFoundError(f"未找到数据清单: {meta_path}")
        self.meta = json.loads(meta_path.read_text(encoding="utf-8"))
        if self.meta.get("stage") != stage:
            raise ValueError(f"数据 stage 不一致: {self.meta.get('stage')} != {stage}")
        self.split = split
        count = int(self.meta["count"])
        files = self.meta.get("files", {})
        self.layout = str(self.meta.get("layout", LAYOUT_FIXED))
        if self.layout == LAYOUT_RAGGED:
            self.store = _RaggedStore(
                root,
                files["input_ids"],
                files["labels"],
                files["offsets"],
                count,
            )
        else:
            shape = (count, int(self.meta["seq_len"]))
            input_file = files.get("input_ids", self.meta.get("input_ids_file"))
            labels_file = files.get("labels", self.meta.get("labels_file"))
            self.input_ids = np.memmap(root / input_file, dtype=np.int32, mode="r", shape=shape)
            self.labels = np.memmap(root / labels_file, dtype=np.int32, mode="r", shape=shape)
        lengths_file = files.get("lengths")
        self.lengths = (
            np.memmap(root / lengths_file, dtype=np.int32, mode="r", shape=(count,))
            if lengths_file
            else None
        )
        view = _SplitView(
            count,
            _load_val_indices(root, self.meta, stage),
            split,
        )
        self.global_indices = view.indices
        # 长度分桶采样器要拿到的是「划分后的顺序长度」，不是全量的
        self.sampling_lengths = (
            np.asarray(self.lengths[self.global_indices]) if self.lengths is not None else None
        )

    def __len__(self) -> int:
        return int(self.global_indices.size)

    def __getitem__(self, index: int):
        global_index = int(self.global_indices[index])
        if self.layout == LAYOUT_RAGGED:
            ids, labels = self.store.row(global_index)
        else:
            ids, labels = self.input_ids[global_index], self.labels[global_index]
        return (
            torch.tensor(ids, dtype=torch.long),
            torch.tensor(labels, dtype=torch.long),
        )


class DPODataset(Dataset):
    """DPO 偏好对数据集：每条样本含 chosen 与 rejected 两条序列。"""

    def __init__(
        self,
        processed_dir: str | Path,
        include_index: bool = False,
        split: str = "train",
    ):
        if split not in _VALID_SPLITS:
            raise ValueError(f"split 只能是 {' / '.join(_VALID_SPLITS)}，收到: {split}")
        root = Path(processed_dir)
        meta_path = root / "dpo_meta.json"
        if not meta_path.exists():
            raise FileNotFoundError(f"未找到数据清单: {meta_path}")
        self.meta = json.loads(meta_path.read_text(encoding="utf-8"))
        self.include_index = include_index
        self.split = split
        count = int(self.meta["count"])
        files = self.meta.get("files", {})
        self.layout = str(self.meta.get("layout", LAYOUT_FIXED))
        if self.layout == LAYOUT_RAGGED:
            # chosen 与 rejected 长度不同，各用一份 offsets
            self.chosen_store = _RaggedStore(
                root,
                files["chosen_input_ids"],
                files["chosen_labels"],
                files["chosen_offsets"],
                count,
            )
            self.rejected_store = _RaggedStore(
                root,
                files["rejected_input_ids"],
                files["rejected_labels"],
                files["rejected_offsets"],
                count,
            )
        else:
            shape = (count, int(self.meta["seq_len"]))

            def open_map(new_key: str, legacy_key: str):
                name = files.get(new_key, self.meta.get(legacy_key))
                return np.memmap(root / name, dtype=np.int32, mode="r", shape=shape)

            self.chosen_input = open_map("chosen_input_ids", "chosen_input_ids_file")
            self.chosen_labels = open_map("chosen_labels", "chosen_labels_file")
            self.rejected_input = open_map("rejected_input_ids", "rejected_input_ids_file")
            self.rejected_labels = open_map("rejected_labels", "rejected_labels_file")
        lengths_file = files.get("lengths")
        self.lengths = (
            np.memmap(root / lengths_file, dtype=np.int32, mode="r", shape=(count,))
            if lengths_file
            else None
        )
        view = _SplitView(
            count,
            _load_val_indices(root, self.meta, "dpo"),
            split,
        )
        self.global_indices = view.indices
        self.sampling_lengths = (
            np.asarray(self.lengths[self.global_indices]) if self.lengths is not None else None
        )

    def __len__(self) -> int:
        return int(self.global_indices.size)

    def __getitem__(self, index: int):
        global_index = int(self.global_indices[index])
        if self.layout == LAYOUT_RAGGED:
            chosen = self.chosen_store.row(global_index)
            rejected = self.rejected_store.row(global_index)
        else:
            chosen = (self.chosen_input[global_index], self.chosen_labels[global_index])
            rejected = (self.rejected_input[global_index], self.rejected_labels[global_index])
        values = tuple(torch.tensor(source, dtype=torch.long) for source in (*chosen, *rejected))
        return values + (torch.tensor(index, dtype=torch.long),) if self.include_index else values
