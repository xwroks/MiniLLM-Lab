"""冻结 DPO 参考模型的磁盘 log-prob 缓存。"""

from __future__ import annotations

import json
import os
from dataclasses import asdict, dataclass
from pathlib import Path

import numpy as np
import torch


def _close_memmap(handle: np.memmap) -> None:
    """关闭 memmap 句柄；重复调用安全。

    Windows 上文件句柄不释放就无法替换或删除临时文件。
    """
    mmap = getattr(handle, "_mmap", None)
    if mmap is not None and not mmap.closed:
        mmap.close()


@dataclass(frozen=True)
class ReferenceCacheCompatibility:
    """DPO 参考分数缓存的兼容性指纹。"""

    checkpoint_fingerprint: str
    data_fingerprint: str
    tokenizer_fingerprint: str
    max_seq_len: int


class ReferenceLogProbCache:
    """冻结参考模型的 log-prob 缓存，避免每一步重算。"""

    FORMAT_VERSION = 1

    def __init__(self, directory: Path, count: int):
        self.directory = directory
        self.count = count
        # 每个样本仅 8 字节；加载后复制并立即关闭 mmap，避免 Windows 文件句柄
        # 阻止运行目录清理，同时磁盘格式仍保持可增量构建的 memmap。
        chosen_map = np.memmap(directory / "chosen.bin", dtype=np.float32, mode="r", shape=(count,))
        rejected_map = np.memmap(
            directory / "rejected.bin", dtype=np.float32, mode="r", shape=(count,)
        )
        self.chosen = np.array(chosen_map, copy=True)
        self.rejected = np.array(rejected_map, copy=True)
        _close_memmap(chosen_map)
        _close_memmap(rejected_map)

    @classmethod
    def build(cls, directory, model, dataset, compatibility, device: str | None = None):
        from .strategies import sequence_log_probs

        root = Path(directory)
        root.mkdir(parents=True, exist_ok=True)
        count = len(dataset)
        if count <= 0:
            raise ValueError("不能为 DPO 空数据集构建参考缓存")
        metadata = root / "metadata.json"
        temporary_metadata = root / ".metadata.json.tmp"
        building = {
            "format_version": cls.FORMAT_VERSION,
            "status": "building",
            "count": count,
            "compatibility": asdict(compatibility),
        }
        temporary_metadata.write_text(
            json.dumps(building, ensure_ascii=False, indent=2), encoding="utf-8"
        )
        os.replace(temporary_metadata, metadata)
        chosen_tmp, rejected_tmp = root / ".chosen.bin.tmp", root / ".rejected.bin.tmp"
        chosen = np.memmap(chosen_tmp, dtype=np.float32, mode="w+", shape=(count,))
        rejected = np.memmap(rejected_tmp, dtype=np.float32, mode="w+", shape=(count,))
        model_device = device or str(next(model.parameters()).device)
        model.eval()
        try:
            with torch.no_grad():
                for index in range(count):
                    row = dataset[index][:4]
                    values = [tensor.unsqueeze(0).to(model_device) for tensor in row]
                    chosen[index] = float(sequence_log_probs(model, values[0], values[1]).item())
                    rejected[index] = float(sequence_log_probs(model, values[2], values[3]).item())
            chosen.flush()
            rejected.flush()
            _close_memmap(chosen)
            _close_memmap(rejected)
            os.replace(chosen_tmp, root / "chosen.bin")
            os.replace(rejected_tmp, root / "rejected.bin")
            complete = {**building, "status": "complete"}
            temporary_metadata.write_text(
                json.dumps(complete, ensure_ascii=False, indent=2), encoding="utf-8"
            )
            os.replace(temporary_metadata, metadata)
        except Exception:
            # 失败时必须先关闭 memmap 句柄，否则 Windows 上临时文件删不掉
            _close_memmap(chosen)
            _close_memmap(rejected)
            chosen_tmp.unlink(missing_ok=True)
            rejected_tmp.unlink(missing_ok=True)
            raise
        return cls.load(root, compatibility)

    @classmethod
    def load(cls, directory, expected):
        root = Path(directory)
        try:
            metadata = json.loads((root / "metadata.json").read_text(encoding="utf-8"))
        except (OSError, json.JSONDecodeError) as exc:
            raise ValueError("参考缓存元数据缺失或损坏") from exc
        if metadata.get("status") != "complete":
            raise ValueError("参考缓存不完整，必须重新构建")
        if metadata.get("format_version") != cls.FORMAT_VERSION:
            raise ValueError("参考缓存格式不兼容")
        actual = metadata.get("compatibility", {})
        if actual != asdict(expected):
            raise ValueError("参考缓存指纹不兼容")
        count = int(metadata.get("count", 0))
        if count <= 0 or not (root / "chosen.bin").exists() or not (root / "rejected.bin").exists():
            raise ValueError("参考缓存不完整")
        return cls(root, count)

    def get(self, indices) -> tuple[torch.Tensor, torch.Tensor]:
        values = indices.detach().cpu().tolist() if torch.is_tensor(indices) else list(indices)
        if any(index < 0 or index >= self.count for index in values):
            raise IndexError("参考缓存索引越界")
        return (
            torch.tensor(np.asarray(self.chosen[values]), dtype=torch.float32),
            torch.tensor(np.asarray(self.rejected[values]), dtype=torch.float32),
        )
