"""基于 memmap 的训练数据集。"""

from __future__ import annotations

import json
from pathlib import Path

import numpy as np
import torch
from torch.utils.data import Dataset


class MemmapDataset(Dataset):
    def __init__(self, processed_dir: str | Path, stage: str):
        root = Path(processed_dir)
        meta_path = root / f"{stage}_meta.json"
        if not meta_path.exists():
            raise FileNotFoundError(f"未找到数据清单: {meta_path}")
        self.meta = json.loads(meta_path.read_text(encoding="utf-8"))
        if self.meta.get("stage") != stage:
            raise ValueError(f"数据 stage 不一致: {self.meta.get('stage')} != {stage}")
        shape = (int(self.meta["count"]), int(self.meta["seq_len"]))
        files = self.meta.get("files", {})
        input_file = files.get("input_ids", self.meta.get("input_ids_file"))
        labels_file = files.get("labels", self.meta.get("labels_file"))
        self.input_ids = np.memmap(root / input_file, dtype=np.int32, mode="r", shape=shape)
        self.labels = np.memmap(root / labels_file, dtype=np.int32, mode="r", shape=shape)
        lengths_file = files.get("lengths")
        self.lengths = (
            np.memmap(root / lengths_file, dtype=np.int32, mode="r", shape=(shape[0],))
            if lengths_file else None
        )

    def __len__(self) -> int:
        return int(self.meta["count"])

    def __getitem__(self, index: int):
        return (
            torch.tensor(self.input_ids[index], dtype=torch.long),
            torch.tensor(self.labels[index], dtype=torch.long),
        )


class DPODataset(Dataset):
    def __init__(self, processed_dir: str | Path, include_index: bool = False):
        root = Path(processed_dir)
        meta_path = root / "dpo_meta.json"
        if not meta_path.exists():
            raise FileNotFoundError(f"未找到数据清单: {meta_path}")
        self.meta = json.loads(meta_path.read_text(encoding="utf-8"))
        self.include_index = include_index
        shape = (int(self.meta["count"]), int(self.meta["seq_len"]))
        files = self.meta.get("files", {})

        def open_map(new_key: str, legacy_key: str):
            name = files.get(new_key, self.meta.get(legacy_key))
            return np.memmap(root / name, dtype=np.int32, mode="r", shape=shape)

        self.chosen_input = open_map("chosen_input_ids", "chosen_input_ids_file")
        self.chosen_labels = open_map("chosen_labels", "chosen_labels_file")
        self.rejected_input = open_map("rejected_input_ids", "rejected_input_ids_file")
        self.rejected_labels = open_map("rejected_labels", "rejected_labels_file")
        lengths_file = files.get("lengths")
        self.lengths = (
            np.memmap(root / lengths_file, dtype=np.int32, mode="r", shape=(shape[0],))
            if lengths_file else None
        )

    def __len__(self) -> int:
        return int(self.meta["count"])

    def __getitem__(self, index: int):
        values = tuple(
            torch.tensor(values[index], dtype=torch.long)
            for values in (
                self.chosen_input,
                self.chosen_labels,
                self.rejected_input,
                self.rejected_labels,
            )
        )
        return values + (torch.tensor(index, dtype=torch.long),) if self.include_index else values
