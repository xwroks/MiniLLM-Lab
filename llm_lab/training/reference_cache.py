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
    DEFAULT_CHUNK_SIZE = 64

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

    @staticmethod
    def _write_metadata(root: Path, payload: dict) -> None:
        """原子写入缓存元数据。"""
        temporary = root / ".metadata.json.tmp"
        temporary.write_text(json.dumps(payload, ensure_ascii=False, indent=2), encoding="utf-8")
        os.replace(temporary, root / "metadata.json")

    @classmethod
    def _resume_offset(cls, root: Path, count: int, compatibility: dict) -> int:
        """返回可安全续建的已完成样本数；不满足续建前提时返回 0。"""
        try:
            metadata = json.loads((root / "metadata.json").read_text(encoding="utf-8"))
        except (OSError, json.JSONDecodeError):
            return 0
        if metadata.get("status") != "building":
            return 0
        if metadata.get("format_version") != cls.FORMAT_VERSION:
            return 0
        if metadata.get("count") != count:
            return 0
        if metadata.get("compatibility") != compatibility:
            return 0
        completed = metadata.get("completed", 0)
        if (
            not isinstance(completed, int)
            or isinstance(completed, bool)
            or completed < 0
            or completed > count
        ):
            return 0
        expected_bytes = count * np.dtype(np.float32).itemsize
        for path in (root / ".chosen.bin.tmp", root / ".rejected.bin.tmp"):
            if not path.is_file() or path.stat().st_size != expected_bytes:
                return 0
        return completed

    @classmethod
    def build(
        cls,
        directory,
        model,
        dataset,
        compatibility,
        device: str | None = None,
        chunk_size: int | None = None,
    ):
        """构建参考分数缓存；中断后可按已完成进度继续构建。

        `completed` 按块写入元数据，块内数据先 flush 再更新元数据。
        任一块中断后，下次 build 会校验格式、指纹、样本数、进度与临时文件大小，
        从最后一个完整块的偏移继续；不满足条件时从头重建。
        """
        from .strategies import sequence_log_probs

        chunk = cls.DEFAULT_CHUNK_SIZE if chunk_size is None else int(chunk_size)
        if chunk <= 0:
            raise ValueError("chunk_size 必须大于 0")
        root = Path(directory)
        root.mkdir(parents=True, exist_ok=True)
        count = len(dataset)
        if count <= 0:
            raise ValueError("不能为 DPO 空数据集构建参考缓存")
        compatibility_values = asdict(compatibility)
        start = cls._resume_offset(root, count, compatibility_values)
        building = {
            "format_version": cls.FORMAT_VERSION,
            "status": "building",
            "count": count,
            "compatibility": compatibility_values,
            "completed": start,
        }
        cls._write_metadata(root, building)
        chosen_tmp, rejected_tmp = root / ".chosen.bin.tmp", root / ".rejected.bin.tmp"
        mode = "r+" if start > 0 else "w+"
        chosen = np.memmap(chosen_tmp, dtype=np.float32, mode=mode, shape=(count,))
        rejected = np.memmap(rejected_tmp, dtype=np.float32, mode=mode, shape=(count,))
        model_device = device or str(next(model.parameters()).device)
        model.eval()
        closed = False
        try:
            with torch.no_grad():
                for index in range(start, count):
                    row = dataset[index][:4]
                    values = [tensor.unsqueeze(0).to(model_device) for tensor in row]
                    chosen[index] = float(sequence_log_probs(model, values[0], values[1]).item())
                    rejected[index] = float(sequence_log_probs(model, values[2], values[3]).item())
                    if (index + 1) % chunk == 0 or index + 1 == count:
                        chosen.flush()
                        rejected.flush()
                        building["completed"] = index + 1
                        cls._write_metadata(root, building)
            chosen.flush()
            rejected.flush()
            _close_memmap(chosen)
            _close_memmap(rejected)
            closed = True
            os.replace(chosen_tmp, root / "chosen.bin")
            os.replace(rejected_tmp, root / "rejected.bin")
            complete = {**building, "status": "complete", "completed": count}
            cls._write_metadata(root, complete)
        except BaseException:
            # 失败时保留临时文件与最后一个完整块的进度，供下次续建；
            # 关闭 memmap 句柄，避免 Windows 上文件被占用。
            if not closed:
                try:
                    chosen.flush()
                    rejected.flush()
                finally:
                    _close_memmap(chosen)
                    _close_memmap(rejected)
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
