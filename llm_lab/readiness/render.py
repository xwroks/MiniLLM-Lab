"""就绪报告的稳定输出。"""

from __future__ import annotations

import json
import os
import sys
import tempfile
from pathlib import Path
from typing import TextIO

from .models import ReadinessReport


def render_report(report: ReadinessReport, output_format: str = "text") -> str:
    """把报告渲染成 text 或 json 字符串。"""
    if output_format == "json":
        return json.dumps(report.to_dict(), ensure_ascii=True, indent=2)
    if output_format != "text":
        raise ValueError("format 只能是 text 或 json")
    labels = {"pass": "PASS", "warn": "WARN", "fail": "FAIL", "skip": "SKIP"}
    lines = [f"MiniLLM-Lab readiness: {report.scope}"]
    for check in report.checks:
        lines.append(f"[{labels[check.status]}] {check.id}: {check.message}")
        if check.remediation:
            lines.append(f"  修复: {check.remediation}")
    lines.append(f"结果: {'READY' if report.ready else 'NOT READY'}")
    return "\n".join(lines)


def write_console_text(stream: TextIO, text: str) -> None:
    """把文本写入控制台流，按流编码做一次安全转换并补结尾换行。"""
    encoding = getattr(stream, "encoding", None) or "utf-8"
    safe = (text + "\n").encode(encoding, errors="replace").decode(encoding)
    stream.write(safe)


def write_report_atomic(path: str | Path, content: str) -> Path:
    """原子写报告文件，避免中断留下半个文件。"""
    target = Path(path)
    target.parent.mkdir(parents=True, exist_ok=True)
    fd, temporary = tempfile.mkstemp(prefix=f".{target.name}.", dir=target.parent)
    try:
        with os.fdopen(fd, "w", encoding="utf-8", newline="\n") as handle:
            handle.write(content)
            if not content.endswith("\n"):
                handle.write("\n")
        os.replace(temporary, target)
    except BaseException:
        try:
            os.unlink(temporary)
        except FileNotFoundError:
            pass
        raise
    return target


def emit_report(
    report: ReadinessReport,
    output_format: str = "text",
    output: str | Path | None = None,
    stream: TextIO | None = None,
) -> str:
    """按 output 参数把报告写到标准输出或文件。"""
    rendered = render_report(report, output_format)
    if output is not None:
        write_report_atomic(output, rendered)
    write_console_text(stream or sys.stdout, rendered)
    return rendered
