from __future__ import annotations

import os
import shutil
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]


@pytest.mark.skipif(sys.platform != "win32", reason="Windows batch scripts")
def test_windows_help_lists_cross_platform_equivalent_flags():
    completed = subprocess.run(
        ["cmd", "/c", str(ROOT / "setup.bat"), "-Help"],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
    )
    assert completed.returncode == 0
    assert "-WithMonitoring" in completed.stdout
    assert "-Offline" in completed.stdout
    assert "-AllowCpu" in completed.stdout


@pytest.mark.skipif(sys.platform != "win32", reason="Windows batch scripts")
def test_windows_setup_propagates_flags_to_uv(tmp_path):
    fake = tmp_path / "uv.cmd"
    log = tmp_path / "calls.log"
    fake.write_text(
        '@echo off\r\n>>"%FAKE_UV_LOG%" echo %*\r\nexit /b 0\r\n',
        encoding="ascii",
    )
    environment = dict(os.environ)
    environment.update({"LLM_LAB_UV": str(fake), "FAKE_UV_LOG": str(log)})
    completed = subprocess.run(
        [
            "cmd",
            "/c",
            str(ROOT / "setup.bat"),
            "-WithData",
            "-WithMonitoring",
            "-Offline",
            "-AllowCpu",
            "-SkipPythonInstall",
        ],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
    )
    assert completed.returncode == 0, completed.stdout + completed.stderr
    calls = log.read_text(encoding="utf-8")
    # -SkipPythonInstall must also disable implicit Python downloads.
    assert "sync --frozen --python 3.12 --offline --no-python-downloads --extra monitoring" in calls
    assert "run --no-sync MiniLLM-Lab doctor" in calls
    assert "run --no-sync MiniLLM-Lab prepare --offline" in calls
    assert "run --no-sync MiniLLM-Lab ready --stage pretrain --allow-cpu" in calls


def _working_bash() -> str | None:
    bash = shutil.which("bash")
    if not bash:
        return None
    probe = subprocess.run([bash, "--version"], capture_output=True)
    return bash if probe.returncode == 0 else None


def test_linux_help_and_syntax_when_bash_available():
    bash = _working_bash()
    if bash is None:
        pytest.skip("当前 Windows 主机没有可执行的 Bash")
    syntax = subprocess.run([bash, "-n", str(ROOT / "setup.sh")], capture_output=True, text=True)
    assert syntax.returncode == 0, syntax.stderr
    help_result = subprocess.run(
        [bash, str(ROOT / "setup.sh"), "--help"], capture_output=True, text=True
    )
    assert help_result.returncode == 0
    assert "--with-monitoring" in help_result.stdout
    assert "--offline" in help_result.stdout
