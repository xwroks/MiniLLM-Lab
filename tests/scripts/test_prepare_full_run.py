from __future__ import annotations

import os
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def _run_windows(tmp_path: Path, *arguments: str):
    fake = tmp_path / "uv.ps1"
    log = tmp_path / "calls.log"
    fake.write_text(
        'param([Parameter(ValueFromRemainingArguments=$true)][string[]]$Arguments)\n'
        'Add-Content -LiteralPath $env:FAKE_UV_LOG -Value ($Arguments -join " ")\n'
        'for($i=0;$i -lt $Arguments.Count-1;$i++){if($Arguments[$i] -eq "--output"){' 
        'New-Item -ItemType File -Force -Path $Arguments[$i+1] | Out-Null}}\n'
        'exit 0\n', encoding="ascii"
    )
    environment = dict(os.environ)
    environment.update({"LLM_LAB_UV": str(fake), "FAKE_UV_LOG": str(log)})
    completed = subprocess.run(
        ["powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File",
         str(ROOT / "scripts" / "prepare_full_run.ps1"),
         "-ReportDir", str(tmp_path / "reports"), *arguments],
        cwd=ROOT, capture_output=True, text=True, encoding="utf-8", errors="replace",
        env=environment,
    )
    return completed, log.read_text(encoding="utf-8") if log.exists() else ""


def test_windows_dry_run_never_prepares_or_benchmarks(tmp_path):
    completed, calls = _run_windows(tmp_path, "-DryRun", "-AllowCpu")
    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert "run --no-sync LLM-Lab doctor" in calls
    ready_line = next(line for line in calls.splitlines() if "LLM-Lab ready" in line)
    assert ready_line.startswith("run --no-sync ")
    assert "--stage pretrain" in ready_line
    assert "--allow-cpu" in ready_line
    assert "LLM-Lab prepare" not in calls
    assert "LLM-Lab benchmark" not in calls


def test_windows_full_run_orders_prepare_benchmark_and_ready(tmp_path):
    completed, calls = _run_windows(tmp_path, "-Offline")
    assert completed.returncode == 0, completed.stdout + completed.stderr
    lines = calls.splitlines()
    doctor = next(i for i, line in enumerate(lines) if "LLM-Lab doctor" in line)
    prepare = next(i for i, line in enumerate(lines) if "LLM-Lab prepare --offline" in line)
    benchmark = next(i for i, line in enumerate(lines) if "LLM-Lab benchmark" in line)
    ready = next(i for i, line in enumerate(lines) if "LLM-Lab ready" in line)
    assert doctor < prepare < benchmark < ready
    assert all(lines[index].startswith("run --no-sync ") for index in (doctor, prepare, benchmark, ready))
    assert "--output" in lines[doctor]
    assert "--output" in lines[ready]
