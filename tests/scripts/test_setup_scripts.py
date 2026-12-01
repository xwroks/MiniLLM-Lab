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
    for name in ("setup.sh", "setup-linux.sh", "setup-macos.sh", "scripts/_posix_common.sh"):
        syntax = subprocess.run([bash, "-n", str(ROOT / name)], capture_output=True, text=True)
        assert syntax.returncode == 0, syntax.stderr
    help_result = subprocess.run(
        [bash, str(ROOT / "setup-linux.sh"), "--help"], capture_output=True, text=True
    )
    assert help_result.returncode == 0
    assert "--with-monitoring" in help_result.stdout
    assert "--offline" in help_result.stdout


def test_legacy_setup_dispatches_to_linux(tmp_path):
    bash = _working_bash()
    if bash is None:
        pytest.skip("当前环境没有可执行的 Bash")
    fake_bin = tmp_path / "bin"
    fake_bin.mkdir()
    uname = fake_bin / "uname"
    uname.write_text("#!/usr/bin/env bash\necho Linux\n", encoding="utf-8", newline="\n")
    uname.chmod(0o755)
    environment = dict(os.environ)
    environment["PATH"] = str(fake_bin) + os.pathsep + environment.get("PATH", "")
    completed = subprocess.run(
        [bash, str(ROOT / "setup.sh"), "--help"],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
    )
    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert "MiniLLM-Lab Linux setup" in completed.stdout


def test_macos_setup_enables_cpu_fallback(tmp_path):
    bash = _working_bash()
    if bash is None:
        pytest.skip("当前环境没有可执行的 Bash")

    fake_bin = tmp_path / "bin"
    fake_bin.mkdir()
    log = tmp_path / "uv-calls.log"

    def write_command(name: str, body: str) -> None:
        path = fake_bin / name
        path.write_text("#!/usr/bin/env bash\n" + body, encoding="utf-8", newline="\n")
        path.chmod(0o755)

    write_command(
        "uname",
        'case "${1:-}" in -s) echo Darwin ;; -m) echo arm64 ;; *) echo Darwin ;; esac\n',
    )
    write_command("sw_vers", "echo 14.5\n")
    write_command("uv", 'printf "%s\n" "$*" >> "$FAKE_UV_LOG"\nexit 0\n')

    environment = dict(os.environ)
    environment.update(
        {
            "PATH": str(fake_bin) + os.pathsep + environment.get("PATH", ""),
            "LLM_LAB_UV": str(fake_bin / "uv"),
            "FAKE_UV_LOG": str(log),
        }
    )
    completed = subprocess.run(
        [bash, str(ROOT / "setup-macos.sh"), "--with-data", "--skip-python-install", "--offline"],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
    )

    assert completed.returncode == 0, completed.stdout + completed.stderr
    calls = log.read_text(encoding="utf-8")
    assert "run --no-sync MiniLLM-Lab ready --stage pretrain --allow-cpu" in calls


@pytest.mark.skipif(shutil.which("nvidia-smi") is not None, reason="本机有 NVIDIA GPU")
def test_linux_setup_enables_cpu_fallback(tmp_path):
    bash = _working_bash()
    if bash is None:
        pytest.skip("当前环境没有可执行的 Bash")

    fake_bin = tmp_path / "bin"
    fake_bin.mkdir()
    log = tmp_path / "uv-calls.log"

    def write_command(name: str, body: str) -> None:
        path = fake_bin / name
        path.write_text("#!/usr/bin/env bash\n" + body, encoding="utf-8", newline="\n")
        path.chmod(0o755)

    write_command("uname", "echo Linux\n")
    write_command("uv", 'printf "%s\\n" "$*" >> "$FAKE_UV_LOG"\nexit 0\n')

    environment = dict(os.environ)
    environment.update(
        {
            "PATH": str(fake_bin) + os.pathsep + environment.get("PATH", ""),
            "LLM_LAB_UV": str(fake_bin / "uv"),
            "FAKE_UV_LOG": str(log),
        }
    )
    completed = subprocess.run(
        [bash, str(ROOT / "setup-linux.sh"), "--with-data", "--skip-python-install", "--offline"],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
    )

    assert completed.returncode == 0, completed.stdout + completed.stderr
    calls = log.read_text(encoding="utf-8")
    assert "run --no-sync MiniLLM-Lab ready --stage pretrain --allow-cpu" in calls


def _posix_sequence_project(tmp_path: Path) -> tuple[Path, Path, dict[str, str]]:
    """复制脚本树并伪造 Linux CLI；返回项目根、CLI 调用日志与环境变量。"""
    project = tmp_path / "project"
    shutil.copytree(
        ROOT / "scripts",
        project / "scripts",
        ignore=shutil.ignore_patterns("__pycache__"),
    )
    cli = project / ".venv" / "bin" / "MiniLLM-Lab"
    cli.parent.mkdir(parents=True)
    log = tmp_path / "cli-calls.log"
    cli.write_text(
        '#!/usr/bin/env bash\nprintf "%s\\n" "$*" >> "$FAKE_CLI_LOG"\nexit 0\n',
        encoding="utf-8",
        newline="\n",
    )
    cli.chmod(0o755)

    fake_bin = tmp_path / "bin"
    fake_bin.mkdir()
    uname = fake_bin / "uname"
    uname.write_text("#!/usr/bin/env bash\necho Linux\n", encoding="utf-8", newline="\n")
    uname.chmod(0o755)

    environment = dict(os.environ)
    environment.update(
        {
            "PATH": str(fake_bin) + os.pathsep + environment.get("PATH", ""),
            "FAKE_CLI_LOG": str(log),
        }
    )
    return project, log, environment


def test_macos_prepare_enables_cpu_fallback(tmp_path):
    bash = _working_bash()
    if bash is None:
        pytest.skip("当前环境没有可执行的 Bash")

    project = tmp_path / "project"
    shutil.copytree(
        ROOT / "scripts",
        project / "scripts",
        ignore=shutil.ignore_patterns("__pycache__"),
    )
    fake_bin = tmp_path / "bin"
    fake_bin.mkdir()
    log = tmp_path / "uv-calls.log"

    def write_command(name: str, body: str) -> None:
        path = fake_bin / name
        path.write_text("#!/usr/bin/env bash\n" + body, encoding="utf-8", newline="\n")
        path.chmod(0o755)

    write_command(
        "uname",
        'case "${1:-}" in -m) echo arm64 ;; *) echo Darwin ;; esac\n',
    )
    write_command("sw_vers", "echo 14.5\n")
    write_command(
        "uv",
        'printf "%s\\n" "$*" >> "$FAKE_UV_LOG"\n'
        'prev=""\n'
        'for arg in "$@"; do\n'
        '  if [[ $prev == "--output" ]]; then : > "$arg"; fi\n'
        "  prev=$arg\n"
        "done\n"
        "exit 0\n",
    )

    environment = dict(os.environ)
    environment.update(
        {
            "PATH": str(fake_bin) + os.pathsep + environment.get("PATH", ""),
            "LLM_LAB_UV": str(fake_bin / "uv"),
            "FAKE_UV_LOG": str(log),
        }
    )
    completed = subprocess.run(
        [
            bash,
            str(project / "scripts" / "macos" / "prepare_full_run.sh"),
            "--dry-run",
            "--offline",
        ],
        cwd=project,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
    )

    assert completed.returncode == 0, completed.stdout + completed.stderr
    calls = log.read_text(encoding="utf-8")
    ready_line = next(line for line in calls.splitlines() if "MiniLLM-Lab ready" in line)
    assert ready_line.endswith("--allow-cpu")
    assert "MiniLLM-Lab benchmark" not in calls


def test_posix_sequence_help_works_without_virtualenv(tmp_path):
    bash = _working_bash()
    if bash is None:
        pytest.skip("当前环境没有可执行的 Bash")
    project = tmp_path / "project"
    shutil.copytree(
        ROOT / "scripts",
        project / "scripts",
        ignore=shutil.ignore_patterns("__pycache__"),
    )
    fake_bin = tmp_path / "bin"
    fake_bin.mkdir()
    uname = fake_bin / "uname"
    uname.write_text("#!/usr/bin/env bash\necho Linux\n", encoding="utf-8", newline="\n")
    uname.chmod(0o755)
    environment = dict(os.environ)
    environment["PATH"] = str(fake_bin) + os.pathsep + environment.get("PATH", "")
    completed = subprocess.run(
        [bash, str(project / "scripts" / "linux" / "03_start_pretrain.sh"), "--help"],
        cwd=project,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
    )
    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert "--profile" in completed.stdout


def test_linux_sequence_passes_allow_cpu_to_ready(tmp_path):
    bash = _working_bash()
    if bash is None:
        pytest.skip("当前环境没有可执行的 Bash")
    project, log, environment = _posix_sequence_project(tmp_path)
    completed = subprocess.run(
        [
            bash,
            str(project / "scripts" / "linux" / "03_start_pretrain.sh"),
            "--profile",
            "minimal",
            "--output-dir",
            "runs/demo",
        ],
        cwd=project,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
    )
    assert completed.returncode == 0, completed.stdout + completed.stderr
    lines = log.read_text(encoding="utf-8").splitlines()
    ready_line = next(line for line in lines if line.startswith("ready "))
    train_line = next(line for line in lines if line.startswith("train "))
    if shutil.which("nvidia-smi") is None:
        assert "--allow-cpu" in ready_line
    assert "--stage pretrain" in ready_line
    assert "--profile minimal" in train_line
    assert "--no-resume" in train_line
    assert "--output-dir runs/demo" in train_line


def test_posix_service_requires_a_checkpoint(tmp_path):
    bash = _working_bash()
    if bash is None:
        pytest.skip("当前环境没有可执行的 Bash")
    project, _log, environment = _posix_sequence_project(tmp_path)
    completed = subprocess.run(
        [bash, str(project / "scripts" / "linux" / "06_start_service.sh")],
        cwd=project,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=environment,
    )
    assert completed.returncode == 1
    assert "No trained checkpoint found" in completed.stderr
