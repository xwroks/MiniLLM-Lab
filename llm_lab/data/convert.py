"""把常见 JSONL / JSON / Parquet 数据转换成 MiniLLM-Lab 的训练格式。

转换器只负责「字段映射 + 清洗 + 去重 + 限量」，不负责下载数据。
输出文件名与 ``llm_lab/data/prepare.py`` 的约定一致，并由
``user_config.yaml`` 的 ``data.raw_dir`` / ``data.files`` 决定（默认）：

- pretrain -> data/raw/pretrain.jsonl
- sft      -> data/raw/sft.jsonl
- dpo      -> data/raw/dpo.jsonl

支持的源格式：

- pretrain: ``{"text": "..."}`` 或 ``{"input": "...", "output": "..."}``
- sft:      ``{"conversations": [...]}`` / ``{"messages": [...]}``
            或 ``{"instruction": "...", "input": "...", "output": "..."}``
            或 ``{"input": "...", "output": "..."}``
- dpo:      ``{"prompt": "...", "chosen": "...", "rejected": "..."}``
            或 ``{"input": "...", "chosen": "...", "rejected": "..."}``
            或 ``{"chosen": [...], "rejected": [...]}``

设计目标是教学和中小规模数据：默认流式处理，只有 ``--shuffle`` 才需要
把候选样本放进内存。
"""

from __future__ import annotations

import argparse
import gzip
import hashlib
import itertools
import json
import os
import random
import sys
from collections.abc import Iterable, Iterator
from pathlib import Path
from typing import Any

from core.config_schema import DEFAULT_DATASET_FILES
from llm_lab.data.convert_records import (
    FORMATS,
    STAGES,
    SUPPORTED_SUFFIXES,
    ConversionError,
    ConversionOptions,
    ConversionStats,
    SourceItem,
    _record_chars,
    normalize_format,
    normalize_record,
    normalize_stage,
)

__all__ = [
    "FORMATS",
    "STAGES",
    "SUPPORTED_SUFFIXES",
    "ConversionError",
    "ConversionOptions",
    "ConversionStats",
    "SourceItem",
    "build_parser",
    "convert_file",
    "iter_source_records",
    "main",
    "normalize_format",
    "normalize_record",
    "normalize_stage",
    "resolve_default_output",
]

ROOT = Path(__file__).resolve().parents[2]
DEFAULT_OUTPUTS = {
    stage: ROOT / "data" / "raw" / name for stage, name in DEFAULT_DATASET_FILES.items()
}


def _iter_jsonl(path: Path) -> Iterator[SourceItem]:
    opener = gzip.open if path.name.endswith(".gz") else open
    with opener(path, "rt", encoding="utf-8-sig") as handle:  # type: ignore[operator]
        for line_number, line in enumerate(handle, start=1):
            if not line.strip():
                continue
            location = f"{path.name}:{line_number}"
            try:
                yield SourceItem(location, record=json.loads(line))
            except json.JSONDecodeError as exc:
                yield SourceItem(location, error=f"JSON 解析失败: {exc.msg}")


def _iter_json(path: Path) -> Iterator[SourceItem]:
    try:
        data = json.loads(path.read_text(encoding="utf-8-sig"))
    except json.JSONDecodeError as exc:
        raise ConversionError(f"{path.name} JSON 解析失败: {exc.msg}") from exc

    if isinstance(data, list):
        rows = data
    elif isinstance(data, dict) and isinstance(data.get("data"), list):
        rows = data["data"]
    elif isinstance(data, dict):
        rows = [data]
    else:
        raise ConversionError(f"{path.name} 顶层必须是对象或数组")

    for index, record in enumerate(rows):
        yield SourceItem(f"{path.name}[{index}]", record=record)


def _iter_parquet(path: Path) -> Iterator[SourceItem]:
    try:
        import pyarrow.parquet as pq
    except ImportError as exc:  # pragma: no cover - 依赖 datasets 时通常已有 pyarrow
        raise ConversionError("读取 Parquet 需要 pyarrow，请先运行 uv sync") from exc

    parquet_file = pq.ParquetFile(path)
    row_index = 0
    for batch in parquet_file.iter_batches(batch_size=2048):
        for record in batch.to_pylist():
            yield SourceItem(f"{path.name}[{row_index}]", record=record)
            row_index += 1


def iter_source_records(path: str | Path) -> Iterator[SourceItem]:
    """逐个产出源记录；目录会递归读取受支持的文件。"""
    source = Path(path)
    if not source.exists():
        raise ConversionError(f"输入不存在: {source}")

    if source.is_dir():
        files = sorted(
            item
            for item in source.rglob("*")
            if item.is_file() and item.name.endswith(SUPPORTED_SUFFIXES)
        )
        if not files:
            raise ConversionError(f"目录中没有可读取的数据文件: {source}")
    else:
        if not source.name.endswith(SUPPORTED_SUFFIXES):
            raise ConversionError(
                f"不支持的文件类型 {source.name}；支持 {', '.join(SUPPORTED_SUFFIXES)}"
            )
        files = [source]

    for file_path in files:
        if file_path.name.endswith(".jsonl") or file_path.name.endswith(".jsonl.gz"):
            yield from _iter_jsonl(file_path)
        elif file_path.suffix == ".json":
            yield from _iter_json(file_path)
        else:
            yield from _iter_parquet(file_path)


def _dedupe_key(record: dict[str, Any]) -> str:
    payload = json.dumps(record, ensure_ascii=False, sort_keys=True)
    return hashlib.sha256(payload.encode("utf-8")).hexdigest()


def _reservoir(
    items: Iterable[dict[str, Any]], size: int, rng: random.Random
) -> list[dict[str, Any]]:
    reservoir: list[dict[str, Any]] = []
    for index, item in enumerate(items):
        if index < size:
            reservoir.append(item)
        else:
            replace_at = rng.randrange(index + 1)
            if replace_at < size:
                reservoir[replace_at] = item
    return reservoir


def convert_file(
    input_path: str | Path,
    output_path: str | Path | None = None,
    *,
    options: ConversionOptions,
    limit: int | None = None,
    shuffle: bool = False,
    seed: int = 42,
    dry_run: bool = False,
    force: bool = False,
    quiet: bool = False,
    report: str | Path | None = None,
) -> ConversionStats:
    """转换一个文件或目录，返回统计信息。"""
    stage = normalize_stage(options.stage)
    fmt = normalize_format(stage, options.fmt)
    if limit is not None and limit <= 0:
        raise ConversionError("--limit 必须大于 0")
    if options.min_chars < 0:
        raise ConversionError("--min-chars 不能为负数")

    source = Path(input_path)
    destination = Path(output_path) if output_path else DEFAULT_OUTPUTS[stage]
    if destination.exists() and not force and not dry_run:
        raise ConversionError(f"输出已存在: {destination}；确认覆盖请加 --force")

    stats = ConversionStats(
        stage=stage,
        input=str(source),
        output=None if dry_run else str(destination),
    )
    seen: set[str] = set()
    strict = options.strict
    normalized_options = ConversionOptions(
        stage=stage,
        fmt=fmt,
        source_field=options.source_field,
        min_chars=options.min_chars,
        dedupe=options.dedupe,
        strict=strict,
    )

    def record_skip(location: str, reason: str) -> None:
        stats.skipped += 1
        stats.reasons[reason] += 1
        if len(stats.examples) < 5:
            stats.examples.append(f"{location}: {reason}")
        if strict:
            raise ConversionError(f"{location}: {reason}")

    def candidates() -> Iterator[dict[str, Any]]:
        for item in iter_source_records(source):
            stats.read += 1
            if item.error:
                record_skip(item.location, item.error)
                continue
            try:
                normalized = normalize_record(item.record, normalized_options)
            except ConversionError as exc:
                record_skip(item.location, str(exc))
                continue

            chars = _record_chars(stage, normalized)
            if chars < options.min_chars:
                record_skip(item.location, f"文本长度 {chars} < min-chars {options.min_chars}")
                continue

            # 只有开了去重才算哈希、才记 seen：默认路径（--dedupe 是可选开关）
            # 在几百万条的语料上白算一遍 sha256 还把哈希全存进内存，纯浪费。
            if options.dedupe:
                key = _dedupe_key(normalized)
                if key in seen:
                    stats.duplicates += 1
                    continue
                seen.add(key)
            stats.selected += 1
            yield normalized

    rng = random.Random(seed)
    selected: Iterable[dict[str, Any]]
    if shuffle:
        if limit is not None:
            selected = _reservoir(candidates(), limit, rng)
        else:
            selected = list(candidates())
        rng.shuffle(selected)  # type: ignore[arg-type]
    elif limit is not None:
        selected = itertools.islice(candidates(), limit)
    else:
        selected = candidates()

    temporary: Path | None = None
    try:
        if dry_run:
            for _ in selected:
                pass
        else:
            destination.parent.mkdir(parents=True, exist_ok=True)
            temporary = destination.with_name(destination.name + ".tmp")
            with temporary.open("w", encoding="utf-8", newline="\n") as handle:
                for record in selected:
                    handle.write(json.dumps(record, ensure_ascii=False) + "\n")
                    stats.written += 1
            os.replace(temporary, destination)
            temporary = None
    finally:
        if temporary is not None and temporary.exists():
            temporary.unlink()

    if report is not None:
        report_path = Path(report)
        report_path.parent.mkdir(parents=True, exist_ok=True)
        report_path.write_text(
            json.dumps(stats.as_dict(), ensure_ascii=False, indent=2) + "\n",
            encoding="utf-8",
        )

    if not quiet:
        _print_stats(stats, dry_run=dry_run)
    return stats


def _print_stats(stats: ConversionStats, *, dry_run: bool) -> None:
    target = "（dry-run，未写文件）" if dry_run else stats.output
    print(
        f"\n[{stats.stage}] 读取 {stats.read} 条 → 选中 {stats.selected} 条 → 写入 {stats.written} 条"
    )
    if stats.skipped or stats.duplicates:
        print(f"  跳过 {stats.skipped} 条，重复 {stats.duplicates} 条")
    for reason, count in stats.reasons.most_common(5):
        print(f"  - {reason}: {count}")
    if stats.examples:
        print("  示例：")
        for example in stats.examples:
            print(f"    {example}")
    if target:
        print(f"  输出: {target}")


def resolve_default_output(stage: str, config_path: str | Path | None = None) -> Path:
    """按配置解析某阶段的默认输出路径。"""
    from core.config import load_config

    config = load_config(Path(config_path) if config_path else None)
    raw_dir = Path(config.data.raw_dir).expanduser()
    if not raw_dir.is_absolute():
        raw_dir = ROOT / raw_dir
    return raw_dir / config.data.files[stage]


def build_parser() -> argparse.ArgumentParser:
    """构造数据转换脚本的命令行解析器。"""
    parser = argparse.ArgumentParser(
        prog="convert_dataset",
        description="把 JSONL / JSON / Parquet 数据转换成 MiniLLM-Lab 训练格式",
    )
    parser.add_argument("--stage", required=True, choices=STAGES, help="目标阶段")
    parser.add_argument("--input", required=True, help="源文件或目录")
    parser.add_argument("--output", help="输出文件；默认按 user_config.yaml 的 data.files 生成")
    parser.add_argument(
        "--config",
        help="配置文件路径；默认 user_config.yaml（决定 data.raw_dir / data.files）",
    )
    parser.add_argument(
        "--format",
        default="auto",
        help="源格式：auto / text / messages / instruction / conversations / prompt-response",
    )
    parser.add_argument(
        "--source-field",
        default="text",
        help="pretrain 的文本字段，支持点号路径（默认 text）",
    )
    parser.add_argument("--limit", type=int, help="最多保留多少条")
    parser.add_argument("--shuffle", action="store_true", help="打乱样本（会占用内存）")
    parser.add_argument("--seed", type=int, default=42, help="shuffle 随机种子")
    parser.add_argument("--dedupe", action="store_true", help="按规范化后的整条样本去重")
    parser.add_argument("--min-chars", type=int, default=1, help="最短字符数（默认 1）")
    parser.add_argument("--strict", action="store_true", help="遇到第一条无效样本立即失败")
    parser.add_argument("--dry-run", action="store_true", help="只统计，不写文件")
    parser.add_argument("--force", action="store_true", help="允许覆盖已存在的输出")
    parser.add_argument("--quiet", action="store_true", help="只输出错误")
    parser.add_argument("--report", help="把统计信息写入 JSON 文件")
    return parser


def main(argv: list[str] | None = None) -> int:
    """数据转换命令行入口。"""
    parser = build_parser()
    args = parser.parse_args(argv)
    stage = normalize_stage(args.stage)
    try:
        fmt = normalize_format(stage, args.format)
        output = args.output or resolve_default_output(stage, args.config)
        stats = convert_file(
            args.input,
            output,
            options=ConversionOptions(
                stage=stage,
                fmt=fmt,
                source_field=args.source_field,
                min_chars=args.min_chars,
                dedupe=args.dedupe,
                strict=args.strict,
            ),
            limit=args.limit,
            shuffle=args.shuffle,
            seed=args.seed,
            dry_run=args.dry_run,
            force=args.force,
            quiet=args.quiet,
            report=args.report,
        )
    except ConversionError as exc:
        print(f"错误: {exc}", file=sys.stderr)
        return 2
    except ValueError as exc:
        print(f"配置错误: {exc}", file=sys.stderr)
        return 2
    except OSError as exc:
        print(f"文件读写失败: {exc}", file=sys.stderr)
        return 2

    if args.dry_run and not args.quiet:
        print("\n这是 dry-run：确认统计无误后去掉 --dry-run 再执行。")
    return 0 if stats.selected else 1


if __name__ == "__main__":  # pragma: no cover
    raise SystemExit(main())
