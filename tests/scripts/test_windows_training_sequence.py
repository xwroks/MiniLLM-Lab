from __future__ import annotations

import os
import shutil
import subprocess
from pathlib import Path

import pytest


ROOT = Path(__file__).resolve().parents[2]
SCRIPTS = ROOT / "scripts" / "windows"


def _run_script(
    tmp_path: Path,
    script_name: str,
    *arguments: str,
    fail_match: str | None = None,
    recovery_stage: str | None = None,
) -> tuple[subprocess.CompletedProcess[str], list[str]]:
    project_root = tmp_path / "project"
    scripts = project_root / "scripts" / "windows"
    shutil.copytree(SCRIPTS, scripts)
    if recovery_stage is not None:
        state_dir = project_root / "checkpoints" / f"{recovery_stage}_state"
        state_dir.mkdir(parents=True)
        (state_dir / "index.json").write_text(
            '{"latest":"latest.pth"}', encoding="utf-8"
        )
        (state_dir / "latest.pth").write_bytes(b"checkpoint")
    fake = tmp_path / "LLM-Lab.ps1"
    log = tmp_path / "calls.log"
    fake.write_text(
        'param([Parameter(ValueFromRemainingArguments=$true)][string[]]$Arguments)\n'
        '$line = $Arguments -join " "\n'
        'Add-Content -LiteralPath $env:FAKE_LLM_LAB_LOG -Value $line\n'
        'if($env:FAKE_FAIL_MATCH -and $line.Contains($env:FAKE_FAIL_MATCH)){exit 7}\n'
        'exit 0\n',
        encoding="ascii",
    )
    environment = dict(os.environ)
    environment.update(
        {
            "LLM_LAB_EXE": str(fake),
            "FAKE_LLM_LAB_LOG": str(log),
            "FAKE_FAIL_MATCH": fail_match or "",
        }
    )
    completed = subprocess.run(
        [
            "powershell.exe",
            "-NoProfile",
            "-ExecutionPolicy",
            "Bypass",
            "-File",
            str(scripts / script_name),
            *arguments,
        ],
        cwd=project_root,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
    )
    calls = log.read_text(encoding="utf-8").splitlines() if log.exists() else []
    return completed, calls


def test_01_preflight_runs_doctor_before_pretrain_gate(tmp_path):
    completed, calls = _run_script(tmp_path, "01_preflight.ps1")

    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert calls == [
        "doctor --format json --output runs/readiness/doctor-startup.json",
        "ready --stage pretrain --format json --output runs/readiness/pretrain-startup.json",
    ]


def test_02_console_is_local_and_can_disable_browser(tmp_path):
    completed, calls = _run_script(tmp_path, "02_start_console.ps1", "-NoOpen", "-Port", "8765")

    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert calls == [
        "doctor",
        "console --host 127.0.0.1 --port 8765 --no-open",
    ]


@pytest.mark.parametrize(
    ("script_name", "stage"),
    [
        ("03_start_pretrain.ps1", "pretrain"),
        ("04_start_sft.ps1", "sft"),
        ("05_start_dpo.ps1", "dpo"),
    ],
)
def test_training_scripts_gate_stage_and_start_fresh_by_default(tmp_path, script_name, stage):
    completed, calls = _run_script(tmp_path, script_name)

    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert calls == [
        f"ready --stage {stage}",
        f"train {stage} --profile minimal --no-resume",
    ]


def test_training_script_resume_is_explicit(tmp_path):
    completed, calls = _run_script(
        tmp_path,
        "03_start_pretrain.ps1",
        "-Resume",
        "-Profile",
        "balanced",
        recovery_stage="pretrain",
    )

    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert calls[-1] == "train pretrain --profile balanced --resume"


def test_resume_without_stage_recovery_checkpoint_is_rejected(tmp_path):
    completed, calls = _run_script(tmp_path, "03_start_pretrain.ps1", "-Resume")

    assert completed.returncode != 0
    assert calls == []


def test_failed_gate_prevents_training(tmp_path):
    completed, calls = _run_script(
        tmp_path,
        "03_start_pretrain.ps1",
        fail_match="ready --stage pretrain",
    )

    assert completed.returncode != 0
    assert calls == ["ready --stage pretrain"]


def test_06_service_requires_and_uses_selected_checkpoint(tmp_path):
    checkpoint = tmp_path / "model.pth"
    checkpoint.write_bytes(b"checkpoint")

    completed, calls = _run_script(
        tmp_path,
        "06_start_service.ps1",
        "-Checkpoint",
        str(checkpoint),
        "-Port",
        "9000",
    )

    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert calls == [
        f"serve --checkpoint {checkpoint} --host 127.0.0.1 --port 9000 --max-concurrency 1"
    ]
