from __future__ import annotations

import os
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]

pytestmark = pytest.mark.skipif(sys.platform != "win32", reason="Windows batch scripts")


def _run_windows(tmp_path: Path, *arguments: str):
    fake = tmp_path / "uv.cmd"
    log = tmp_path / "calls.log"
    fake.write_text(
        "@echo off\r\n"
        '>>"%FAKE_UV_LOG%" echo %*\r\n'
        ":scan\r\n"
        'if "%~1"=="" exit /b 0\r\n'
        'if /i "%~1"=="--output" if not "%~2"=="" type nul > "%~2"\r\n'
        "shift\r\n"
        "goto :scan\r\n",
        encoding="ascii",
    )
    # 显式提供 nvidia-smi，避免 GPU-less 主机上自动 CPU 兜底改变调用序列。
    fake_bin = tmp_path / "fakebin"
    fake_bin.mkdir()
    (fake_bin / "nvidia-smi.cmd").write_text("@exit /b 0\r\n", encoding="ascii")
    environment = dict(os.environ)
    environment.update(
        {
            "LLM_LAB_UV": str(fake),
            "FAKE_UV_LOG": str(log),
            "PATH": str(fake_bin) + os.pathsep + environment.get("PATH", ""),
        }
    )
    completed = subprocess.run(
        [
            "cmd",
            "/c",
            str(ROOT / "scripts" / "prepare_full_run.bat"),
            "-ReportDir",
            str(tmp_path / "reports"),
            *arguments,
        ],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
    )
    return completed, log.read_text(encoding="utf-8") if log.exists() else ""


def test_windows_dry_run_never_prepares_or_benchmarks(tmp_path):
    completed, calls = _run_windows(tmp_path, "-DryRun", "-AllowCpu")
    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert "run --no-sync MiniLLM-Lab doctor" in calls
    ready_line = next(line for line in calls.splitlines() if "MiniLLM-Lab ready" in line)
    assert ready_line.startswith("run --no-sync ")
    assert "--stage pretrain" in ready_line
    assert "--allow-cpu" in ready_line
    assert "MiniLLM-Lab prepare" not in calls
    assert "MiniLLM-Lab benchmark" not in calls


def test_windows_full_run_orders_prepare_benchmark_and_ready(tmp_path):
    completed, calls = _run_windows(tmp_path, "-Offline")
    assert completed.returncode == 0, completed.stdout + completed.stderr
    lines = calls.splitlines()
    doctor = next(i for i, line in enumerate(lines) if "MiniLLM-Lab doctor" in line)
    prepare = next(i for i, line in enumerate(lines) if "MiniLLM-Lab prepare --offline" in line)
    benchmark = next(i for i, line in enumerate(lines) if "MiniLLM-Lab benchmark" in line)
    ready = next(i for i, line in enumerate(lines) if "MiniLLM-Lab ready" in line)
    assert doctor < prepare < benchmark < ready
    assert all(
        lines[index].startswith("run --no-sync ") for index in (doctor, prepare, benchmark, ready)
    )
    assert "--output" in lines[doctor]
    assert "--output" in lines[ready]


def test_windows_allow_cpu_skips_cuda_benchmark(tmp_path):
    completed, calls = _run_windows(tmp_path, "-Offline", "-AllowCpu")
    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert "MiniLLM-Lab benchmark" not in calls
    assert "MiniLLM-Lab prepare --offline" in calls
    ready_line = next(line for line in calls.splitlines() if "MiniLLM-Lab ready" in line)
    assert "--allow-cpu" in ready_line
