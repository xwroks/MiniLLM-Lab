from __future__ import annotations

import json
import os
import subprocess
import zipfile
from pathlib import Path


def test_wheel_contains_console_index(tmp_path):
    root = Path(__file__).resolve().parents[2]
    wheel_dir = tmp_path / "wheels"
    environment = dict(__import__("os").environ)
    environment["UV_CACHE_DIR"] = str(tmp_path / "uv-cache")
    completed = subprocess.run(
        ["uv", "build", "--wheel", "--out-dir", str(wheel_dir)],
        cwd=root,
        capture_output=True,
        text=True,
        timeout=120,
        env=environment,
    )
    assert completed.returncode == 0, completed.stderr
    wheel = next(wheel_dir.glob("*.whl"))
    with zipfile.ZipFile(wheel) as archive:
        assert any(
            name.endswith("llm_lab/console/static/index.html") for name in archive.namelist()
        )


def test_wheel_runs_doctor_and_ready_outside_repository(tmp_path):
    root = Path(__file__).resolve().parents[2]
    wheel_dir = tmp_path / "wheels"
    environment = dict(os.environ)
    environment["UV_CACHE_DIR"] = str(tmp_path / "uv-cache")
    built = subprocess.run(
        ["uv", "build", "--wheel", "--out-dir", str(wheel_dir)],
        cwd=root,
        capture_output=True,
        text=True,
        timeout=120,
        env=environment,
    )
    assert built.returncode == 0, built.stderr
    wheel = next(wheel_dir.glob("*.whl"))
    with zipfile.ZipFile(wheel) as archive:
        metadata_name = next(
            name for name in archive.namelist() if name.endswith(".dist-info/METADATA")
        )
        metadata_text = archive.read(metadata_name).decode("utf-8")
        assert "Requires-Python: <3.15,>=3.10" in metadata_text

    python = root / ".venv" / ("Scripts/python.exe" if os.name == "nt" else "bin/python")
    site = tmp_path / "site"
    subprocess.run(
        ["uv", "pip", "install", "--target", str(site), "--no-deps", str(wheel)],
        check=True,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
    )
    outside = tmp_path / "outside"
    outside.mkdir()
    run_env = dict(environment)
    run_env["PYTHONPATH"] = str(site)
    doctor = subprocess.run(
        [str(python), "-m", "llm_lab.cli", "doctor", "--format", "json"],
        cwd=outside,
        capture_output=True,
        text=True,
        timeout=60,
        env=run_env,
    )
    assert doctor.returncode == 0, doctor.stderr
    assert json.loads(doctor.stdout)["scope"] == "doctor"
    ready = subprocess.run(
        [
            str(python),
            "-m",
            "llm_lab.cli",
            "ready",
            "--stage",
            "pretrain",
            "--format",
            "json",
            "--allow-cpu",
            "--project-root",
            str(outside),
        ],
        cwd=outside,
        capture_output=True,
        text=True,
        timeout=60,
        env=run_env,
    )
    assert ready.returncode == 1
    assert json.loads(ready.stdout)["scope"] == "ready.pretrain"
