"""内置公开训练语料的双来源测速下载器。

默认数据源：
- ModelScope: gongjy/minimind_dataset
- Hugging Face: jingyaogong/minimind_dataset

行为约定：
- 目标文件已存在且非空时直接返回，绝不覆盖用户语料；
- 至少一个文件缺失时，先并发探测两个站点的下载速度；
- 优先使用更快的站点，失败后自动回退到另一个站点；
- 先写 ``.<目标名>.part``，校验 JSONL 后再原子替换为正式文件名。
"""

from __future__ import annotations

import json
import os
import threading
import time
import urllib.error
import urllib.parse
import urllib.request
from collections.abc import Callable, Sequence
from concurrent.futures import ThreadPoolExecutor
from dataclasses import dataclass
from pathlib import Path

DEFAULT_SOURCES: tuple[tuple[str, str], ...] = (
    (
        "ModelScope",
        "https://www.modelscope.cn/datasets/gongjy/minimind_dataset/resolve/master",
    ),
    (
        "Hugging Face",
        "https://huggingface.co/datasets/jingyaogong/minimind_dataset/resolve/main",
    ),
)

# 项目阶段 -> 线上数据集中的远端文件名
DEFAULT_REMOTE_FILES: dict[str, str] = {
    "pretrain": "pretrain_t2t_mini.jsonl",
    "sft": "sft_t2t_mini.jsonl",
    "dpo": "dpo.jsonl",
}

PROBE_BYTES = 512 * 1024
PROBE_TIMEOUT_SECONDS = 8.0
DOWNLOAD_TIMEOUT_SECONDS = 30.0
DOWNLOAD_CHUNK_BYTES = 1024 * 1024
USER_AGENT = "MiniLLM-Lab/1.0 (+https://minillm.playdemo.cn)"


class DatasetDownloadError(RuntimeError):
    """所有下载来源均失败时抛出。"""


@dataclass(frozen=True)
class SourceProbe:
    """单个下载源的测速结果。"""

    name: str
    base_url: str
    speed_bps: float
    error: str = ""


_SPEED_CACHE: tuple[str, list[SourceProbe]] | None = None
_SPEED_CACHE_LOCK = threading.Lock()


def reset_speed_cache() -> None:
    """清空进程内测速缓存（测试使用）。"""
    global _SPEED_CACHE
    with _SPEED_CACHE_LOCK:
        _SPEED_CACHE = None


def build_source_url(base_url: str, remote_file: str) -> str:
    """拼出数据文件直链，避免把空格等字符直接塞进 URL。"""
    safe_name = urllib.parse.quote(remote_file, safe="._-")
    return f"{base_url.rstrip('/')}/{safe_name}"


def _probe_one(
    name: str,
    base_url: str,
    url: str,
    *,
    probe_bytes: int,
    timeout: float,
) -> SourceProbe:
    """用 Range 请求测量单站前 probe_bytes 的下载速度。"""
    started = time.perf_counter()
    request = urllib.request.Request(
        url,
        headers={
            "User-Agent": USER_AGENT,
            "Range": f"bytes=0-{probe_bytes - 1}",
            "Accept-Encoding": "identity",
        },
    )
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            status = getattr(response, "status", response.getcode())
            if status not in (200, 206):
                raise OSError(f"HTTP {status}")
            remaining = probe_bytes
            total = 0
            while remaining > 0:
                chunk = response.read(min(64 * 1024, remaining))
                if not chunk:
                    break
                total += len(chunk)
                remaining -= len(chunk)
        elapsed = max(time.perf_counter() - started, 1e-6)
        if total <= 0:
            raise OSError("响应内容为空")
        return SourceProbe(name=name, base_url=base_url, speed_bps=total / elapsed)
    except Exception as exc:  # noqa: BLE001 - 网络探测需要把任意失败转成可回退结果
        return SourceProbe(
            name=name,
            base_url=base_url,
            speed_bps=0.0,
            error=f"{type(exc).__name__}: {exc}",
        )


def probe_download_sources(
    remote_file: str,
    *,
    sources: Sequence[tuple[str, str]] = DEFAULT_SOURCES,
    probe_bytes: int = PROBE_BYTES,
    timeout: float = PROBE_TIMEOUT_SECONDS,
) -> list[SourceProbe]:
    """并发测量各站点速度，返回按优先级排序的候选项。"""
    items = list(enumerate(sources))

    def run(item: tuple[int, tuple[str, str]]) -> tuple[int, SourceProbe]:
        index, (name, base_url) = item
        url = build_source_url(base_url, remote_file)
        return index, _probe_one(
            name,
            base_url,
            url,
            probe_bytes=probe_bytes,
            timeout=timeout,
        )

    with ThreadPoolExecutor(max_workers=max(1, len(items))) as executor:
        results = list(executor.map(run, items))

    results.sort(key=lambda pair: (pair[1].speed_bps <= 0, -pair[1].speed_bps, pair[0]))
    ordered = [probe for _, probe in results]

    print("  [下载测速]")
    for probe in ordered:
        if probe.speed_bps > 0:
            print(f"    - {probe.name}: {probe.speed_bps / 1024 / 1024:.2f} MB/s")
        else:
            print(f"    - {probe.name}: 不可用（{probe.error}）")
    return ordered


def get_ordered_sources(remote_file: str, *, refresh: bool = False) -> list[SourceProbe]:
    """获取本次进程内复用的站点优先级（只测速一次）。"""
    global _SPEED_CACHE
    with _SPEED_CACHE_LOCK:
        if not refresh and _SPEED_CACHE is not None:
            return list(_SPEED_CACHE[1])
    ordered = probe_download_sources(remote_file)
    with _SPEED_CACHE_LOCK:
        _SPEED_CACHE = (remote_file, ordered)
    return list(ordered)


def _first_non_empty_line(path: Path) -> str:
    with path.open("r", encoding="utf-8") as handle:
        for line in handle:
            if line.strip():
                return line
    return ""


def _last_non_empty_line(path: Path) -> str:
    size = path.stat().st_size
    read_size = min(size, 1024 * 1024)
    with path.open("rb") as handle:
        handle.seek(max(0, size - read_size))
        tail = handle.read().decode("utf-8", "ignore")
    for line in reversed(tail.splitlines()):
        if line.strip():
            return line
    return ""


def _validate_record(stage: str, record: object) -> None:
    if not isinstance(record, dict):
        raise ValueError("JSONL 行不是 JSON 对象")
    if stage == "pretrain":
        text = record.get("text")
        has_text = isinstance(text, str) and bool(text.strip())
        has_pair = any(
            isinstance(record.get(key), str) and bool(record[key].strip())
            for key in ("input", "output")
        )
        if not (has_text or has_pair):
            raise ValueError("预训练样本缺少 text 或 input/output 字段")
    elif stage == "sft":
        conversations = record.get("conversations") or record.get("messages")
        has_conversations = isinstance(conversations, list) and bool(conversations)
        has_single = any(
            isinstance(record.get(key), str) and bool(record[key].strip())
            for key in ("output", "response", "answer")
        )
        if not (has_conversations or has_single):
            raise ValueError("SFT 样本缺少 conversations/messages 或 output 字段")
    elif stage == "dpo":
        chosen = record.get("chosen")
        rejected = record.get("rejected")
        if not isinstance(chosen, (str, list)) or not isinstance(rejected, (str, list)):
            raise ValueError("DPO 样本缺少 chosen/rejected 字段")
        if not chosen or not rejected:
            raise ValueError("DPO 样本的 chosen/rejected 不能为空")
    else:
        raise ValueError(f"未知训练阶段: {stage}")


def validate_downloaded_jsonl(stage: str, path: Path) -> None:
    """校验下载文件的非空性与首尾 JSONL 记录结构。"""
    if not path.is_file() or path.stat().st_size <= 0:
        raise ValueError("下载文件为空")
    first = _first_non_empty_line(path)
    last = _last_non_empty_line(path)
    if not first or not last:
        raise ValueError("下载文件没有有效 JSONL 记录")
    try:
        first_record = json.loads(first)
    except json.JSONDecodeError as exc:
        raise ValueError(f"首行不是合法 JSON: {exc}") from exc
    try:
        last_record = json.loads(last)
    except json.JSONDecodeError as exc:
        raise ValueError(f"末行不是合法 JSON: {exc}") from exc
    _validate_record(stage, first_record)
    _validate_record(stage, last_record)


def _stream_download(
    stage: str,
    url: str,
    temp_path: Path,
    *,
    timeout: float = DOWNLOAD_TIMEOUT_SECONDS,
    chunk_size: int = DOWNLOAD_CHUNK_BYTES,
) -> int:
    request = urllib.request.Request(
        url,
        headers={"User-Agent": USER_AGENT, "Accept-Encoding": "identity"},
    )
    temp_path.parent.mkdir(parents=True, exist_ok=True)
    started = time.perf_counter()
    last_report = started
    total = 0
    expected_length: int | None = None
    with urllib.request.urlopen(request, timeout=timeout) as response:
        status = getattr(response, "status", response.getcode())
        if status != 200:
            raise OSError(f"HTTP {status}")
        raw_length = response.headers.get("Content-Length")
        if raw_length and raw_length.isdigit():
            expected_length = int(raw_length)
        with temp_path.open("wb") as output:
            while True:
                chunk = response.read(chunk_size)
                if not chunk:
                    break
                output.write(chunk)
                total += len(chunk)
                now = time.perf_counter()
                if now - last_report >= 5.0:
                    elapsed = max(now - started, 1e-6)
                    print(
                        f"  [{stage}] 已下载 {total / 1024 / 1024:.1f} MB"
                        f"（{total / elapsed / 1024 / 1024:.2f} MB/s）"
                    )
                    last_report = now
    if expected_length is not None and total != expected_length:
        raise OSError(f"下载不完整：期望 {expected_length} 字节，实际 {total} 字节")
    if total <= 0:
        raise OSError("下载内容为空")
    return total


ProgressCallback = Callable[[str, Path, str, int], None]


def download_default_dataset(
    stage: str,
    target_path: str | Path,
    *,
    remote_file: str | None = None,
    progress: ProgressCallback | None = None,
) -> Path:
    """下载单个阶段的内置公开语料并落到项目约定文件名。"""
    target = Path(target_path)
    if target.exists() and target.stat().st_size > 0:
        return target
    if remote_file is None:
        if stage not in DEFAULT_REMOTE_FILES:
            raise ValueError(f"未知训练阶段: {stage}")
        remote_file = DEFAULT_REMOTE_FILES[stage]

    ordered = get_ordered_sources(remote_file)
    target.parent.mkdir(parents=True, exist_ok=True)
    temp_path = target.with_name(f".{target.name}.part")
    errors: list[str] = []

    for candidate in ordered:
        url = build_source_url(candidate.base_url, remote_file)
        try:
            print(f"  [{stage}] 从 {candidate.name} 下载 {remote_file} -> {target.name}")
            size = _stream_download(stage, url, temp_path)
            validate_downloaded_jsonl(stage, temp_path)
            os.replace(temp_path, target)
            if progress is not None:
                progress(stage, target, candidate.name, size)
            print(f"  [{stage}] 下载完成: {target}（{size / 1024 / 1024:.1f} MB）")
            return target
        except Exception as exc:  # noqa: BLE001 - 需要回退到下一来源
            temp_path.unlink(missing_ok=True)
            errors.append(f"{candidate.name}: {type(exc).__name__}: {exc}")
            print(f"  [{stage}] {candidate.name} 下载失败: {exc}")

    detail = "\n".join(f"  - {item}" for item in errors)
    raise DatasetDownloadError(
        f"无法下载 {remote_file}（阶段 {stage}），两个站点均失败：\n{detail}\n"
        f"请手动下载后放到 {target}。"
    )
