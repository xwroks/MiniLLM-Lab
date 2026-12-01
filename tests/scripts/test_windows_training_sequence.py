from __future__ import annotations

import os
import shutil
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]
SCRIPTS = ROOT / "scripts" / "windows"

pytestmark = pytest.mark.skipif(sys.platform != "win32", reason="Windows batch scripts")


def _run_script(
    tmp_path: Path,
    script_name: str,
    *arguments: str,
    fail_match: str | None = None,
    recovery_stage: str | None = None,
    latest_name: str = "latest.pth",
    gpu: bool = True,
) -> tuple[subprocess.CompletedProcess[str], list[str]]:
    project_root = tmp_path / "project"
    scripts = project_root / "scripts" / "windows"
    shutil.copytree(SCRIPTS, scripts)
    if recovery_stage is not None:
        state_dir = project_root / "checkpoints" / f"{recovery_stage}_state"
        state_dir.mkdir(parents=True)
        (state_dir / "index.json").write_text(
            f'{{\n  "format_version": 1,\n  "latest": "{latest_name}",\n  "name": "latest"\n}}\n',
            encoding="utf-8",
        )
        if latest_name != "..":
            (state_dir / latest_name).write_bytes(b"checkpoint")
    fake = tmp_path / "MiniLLM-Lab.cmd"
    log = tmp_path / "calls.log"
    fake.write_text(
        "@echo off\r\n"
        '>>"%FAKE_LLM_LAB_LOG%" echo %*\r\n'
        'if "%FAKE_FAIL_MATCH%"=="" exit /b 0\r\n'
        'echo %* | findstr /i /c:"%FAKE_FAIL_MATCH%" >nul\r\n'
        "if not errorlevel 1 exit /b 7\r\n"
        "exit /b 0\r\n",
        encoding="ascii",
    )
    # 默认显式提供 nvidia-smi，让调用序列与“有 GPU”的假设一致；
    # gpu=False 时不注入，交由真实 PATH 决定（GPU-less 主机会走自动 CPU）。
    fake_bin = tmp_path / "fakebin"
    fake_bin.mkdir()
    if gpu:
        (fake_bin / "nvidia-smi.cmd").write_text("@exit /b 0\r\n", encoding="ascii")
    environment = dict(os.environ)
    environment.update(
        {
            "LLM_LAB_EXE": str(fake),
            "FAKE_LLM_LAB_LOG": str(log),
            "FAKE_FAIL_MATCH": fail_match or "",
            "PATH": str(fake_bin) + os.pathsep + environment.get("PATH", ""),
        }
    )
    completed = subprocess.run(
        ["cmd", "/c", str(scripts / script_name), *arguments],
        cwd=project_root,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
    )
    calls = log.read_text(encoding="utf-8").splitlines() if log.exists() else []
    # Batch scripts quote paths; compare argument sequences, not quoting style.
    calls = [line.replace('"', "") for line in calls]
    return completed, calls


def test_01_preflight_runs_doctor_before_pretrain_gate(tmp_path):
    completed, calls = _run_script(tmp_path, "01_preflight.bat")

    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert calls == [
        "doctor --format json --output runs/readiness/doctor-startup.json",
        "ready --stage pretrain --format json --output runs/readiness/pretrain-startup.json",
    ]


def test_02_console_is_local_and_can_disable_browser(tmp_path):
    completed, calls = _run_script(tmp_path, "02_start_console.bat", "-NoOpen", "-Port", "8765")

    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert calls == [
        "doctor",
        "console --host 127.0.0.1 --port 8765 --no-open",
    ]


@pytest.mark.parametrize(
    ("script_name", "stage"),
    [
        ("03_start_pretrain.bat", "pretrain"),
        ("04_start_sft.bat", "sft"),
        ("05_start_dpo.bat", "dpo"),
    ],
)
def test_training_scripts_gate_stage_and_start_fresh_by_default(tmp_path, script_name, stage):
    completed, calls = _run_script(tmp_path, script_name)

    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert calls == [
        f"ready --stage {stage}",
        f"train {stage} --profile auto --no-resume",
    ]


def test_training_script_resume_is_explicit(tmp_path):
    completed, calls = _run_script(
        tmp_path,
        "03_start_pretrain.bat",
        "-Resume",
        "-Profile",
        "balanced",
        recovery_stage="pretrain",
    )

    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert calls[-1] == "train pretrain --profile balanced --resume"


def test_resume_without_stage_recovery_checkpoint_is_rejected(tmp_path):
    completed, calls = _run_script(tmp_path, "03_start_pretrain.bat", "-Resume")

    assert completed.returncode != 0
    assert calls == []


def test_failed_gate_prevents_training(tmp_path):
    completed, calls = _run_script(
        tmp_path,
        "03_start_pretrain.bat",
        fail_match="ready --stage pretrain",
    )

    assert completed.returncode != 0
    assert calls == ["ready --stage pretrain"]


def test_06_service_requires_and_uses_selected_checkpoint(tmp_path):
    checkpoint = tmp_path / "model.pth"
    checkpoint.write_bytes(b"checkpoint")

    completed, calls = _run_script(
        tmp_path,
        "06_start_service.bat",
        "-Checkpoint",
        str(checkpoint),
        "-Port",
        "9000",
    )

    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert calls == [
        f"serve --checkpoint {checkpoint} --host 127.0.0.1 --port 9000 --max-concurrency 1"
    ]


def test_resume_rejects_parent_directory_checkpoint_name(tmp_path):
    completed, calls = _run_script(
        tmp_path,
        "03_start_pretrain.bat",
        "-Resume",
        recovery_stage="pretrain",
        latest_name="..",
    )

    assert completed.returncode == 1
    assert "invalid checkpoint name" in completed.stderr
    assert calls == []


def test_config_path_with_parentheses(tmp_path):
    config = r"C:\Program Files (x86)\cfg.yaml"
    completed, calls = _run_script(tmp_path, "03_start_pretrain.bat", "-Config", config)

    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert f"ready --stage pretrain --config {config}" in calls[0]
    assert f"train pretrain --profile auto --no-resume --config {config}" in calls[1]


@pytest.mark.skipif(shutil.which("nvidia-smi") is not None, reason="本机有 NVIDIA GPU")
def test_no_gpu_training_gets_allow_cpu(tmp_path):
    completed, calls = _run_script(tmp_path, "03_start_pretrain.bat", gpu=False)

    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert calls == [
        "ready --stage pretrain --allow-cpu",
        "train pretrain --profile auto --no-resume",
    ]
