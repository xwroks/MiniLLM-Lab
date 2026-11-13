"""无副作用的训练就绪检查。"""

from __future__ import annotations

import json
import os
import shutil
import socket
from pathlib import Path
from typing import Any

from .models import CheckResult

DATA_KEYS = {
    "pretrain": ("input_ids", "labels"),
    "sft": ("input_ids", "labels"),
    "dpo": ("chosen_input_ids", "chosen_labels", "rejected_input_ids", "rejected_labels"),
}

# 变长布局（meta["layout"] == "ragged"）额外有 offsets 索引文件
OFFSET_KEYS = {
    "pretrain": ("offsets",),
    "sft": ("offsets",),
    "dpo": ("chosen_offsets", "rejected_offsets"),
}


def _expected_bytes(layout: str, key: str, meta: dict, count: int, seq_len: int) -> int:
    """按布局算出某个文件应有的字节数。"""
    if layout == "ragged":
        if key in {"offsets", "chosen_offsets", "rejected_offsets"}:
            return (count + 1) * 4
        # DPO 的两侧长度不同，各算各的 token 总数
        if key.startswith("chosen_"):
            return int(meta.get("chosen_total_tokens", 0)) * 4
        if key.startswith("rejected_"):
            return int(meta.get("rejected_total_tokens", 0)) * 4
        return int(meta.get("total_tokens", 0)) * 4
    return count * seq_len * 4


def validate_stage_data(
    stage: str,
    processed_dir: str | Path,
    expected_seq_len: int | None = None,
    expected_tokenizer_fingerprint: str | None = None,
) -> CheckResult:
    """检查某阶段处理后的数据、manifest 与 tokenizer 指纹是否匹配。"""
    root = Path(processed_dir)
    meta_path = root / f"{stage}_meta.json"
    try:
        meta = json.loads(meta_path.read_text(encoding="utf-8"))
        if meta.get("stage") != stage:
            raise ValueError(f"stage={meta.get('stage')!r}")
        count, seq_len = int(meta["count"]), int(meta["seq_len"])
        if count <= 0 or seq_len <= 0:
            raise ValueError("count 和 seq_len 必须大于 0")
        if expected_seq_len is not None and seq_len > expected_seq_len:
            # 数据的行宽是「实际最长样本」，配置里的 seq_len 是上界：
            # 数据比上界还宽，说明它是用更大的 seq_len 准备的，必须重跑。
            raise ValueError(f"seq_len={seq_len} 超过配置上界 {expected_seq_len}")
        if (
            expected_tokenizer_fingerprint is not None
            and meta.get("tokenizer_fingerprint") != expected_tokenizer_fingerprint
        ):
            raise ValueError("tokenizer fingerprint 不一致")
        files = meta.get("files")
        if not isinstance(files, dict):
            raise ValueError("缺少 files 映射")
        layout = str(meta.get("layout", "fixed"))
        for key in DATA_KEYS[stage] + (OFFSET_KEYS[stage] if layout == "ragged" else ()):
            name = files.get(key)
            if not isinstance(name, str) or not name:
                raise ValueError(f"缺少文件字段 {key}")
            path = root / name
            expected_bytes = _expected_bytes(layout, key, meta, count, seq_len)
            if not path.is_file() or path.stat().st_size != expected_bytes:
                actual = path.stat().st_size if path.exists() else 0
                raise ValueError(f"{name} 大小 {actual}，期望 {expected_bytes}")
        lengths = files.get("lengths")
        if lengths:
            path = root / str(lengths)
            expected_bytes = count * 4
            if not path.is_file() or path.stat().st_size != expected_bytes:
                raise ValueError(f"{lengths} 大小不正确")
    except (OSError, ValueError, KeyError, TypeError, json.JSONDecodeError) as exc:
        return CheckResult(
            f"data.{stage}",
            "fail",
            f"{stage} 数据不可用: {exc}",
            remediation="运行 MiniLLM-Lab prepare 后重试",
        )
    return CheckResult(
        f"data.{stage}",
        "pass",
        f"{count} 条，seq_len={seq_len}",
        details={
            "count": count,
            "seq_len": seq_len,
            "layout": str(meta.get("layout", "fixed")),
            "meta": meta_path.name,
        },
    )


def check_writable_directory(path: Path) -> CheckResult:
    """检查目录可写（不存在时尝试创建）。"""
    existing = path
    while not existing.exists() and existing != existing.parent:
        existing = existing.parent
    writable = existing.is_dir() and os.access(existing, os.W_OK)
    return CheckResult(
        "filesystem.writable",
        "pass" if writable else "fail",
        f"可写: {path.name}" if writable else f"目录不可写: {path}",
        remediation=None if writable else "为项目输出目录授予写权限",
    )


def check_disk(path: Path, required_gb: float) -> CheckResult:
    """检查磁盘剩余空间是否满足训练所需。"""
    existing = path
    while not existing.exists() and existing != existing.parent:
        existing = existing.parent
    free_gb = shutil.disk_usage(existing).free / 1024**3
    status = "pass" if free_gb >= required_gb else "fail"
    return CheckResult(
        "filesystem.disk",
        status,
        f"可用 {free_gb:.1f} GB，最低要求 {required_gb:.1f} GB",
        details={"free_gb": round(free_gb, 3), "required_gb": required_gb},
        remediation=None if status == "pass" else "释放磁盘空间或更换输出盘",
    )


def check_port(port: int = 8998) -> CheckResult:
    """检查端口能否绑定（推理服务用）。"""
    try:
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", port))
        return CheckResult("service.port", "pass", f"127.0.0.1:{port} 可用")
    except OSError as exc:
        return CheckResult(
            "service.port",
            "warn",
            f"端口 {port} 已占用: {exc}",
            remediation="停止已有服务或为 serve 指定其他端口",
        )


def validate_checkpoint(stage: str, checkpoint_dir: Path) -> CheckResult:
    """检查阶段 checkpoint 是否存在且可加载。"""
    path = checkpoint_dir / f"{stage}_best.pth"
    if not path.is_file() or path.stat().st_size <= 0:
        return CheckResult(
            f"checkpoint.{stage}", "fail", f"缺少 {path.name}", remediation=f"先完成 {stage} 训练"
        )
    try:
        import torch

        payload: Any = torch.load(path, map_location="cpu", weights_only=True)
        if not isinstance(payload, dict) or not payload:
            raise ValueError("权重映射为空")
    except Exception as exc:
        return CheckResult(
            f"checkpoint.{stage}",
            "fail",
            f"{path.name} 无法读取: {exc}",
            remediation=f"重新完成 {stage} 训练或恢复有效 checkpoint",
        )
    return CheckResult(f"checkpoint.{stage}", "pass", f"{path.name} 可读取")
