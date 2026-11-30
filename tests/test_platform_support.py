"""安装与锁文件必须覆盖 Windows/Linux/macOS 的平台差异。"""

from __future__ import annotations

import os
import re
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]


def test_torch_source_is_platform_aware():
    text = (ROOT / "pyproject.toml").read_text(encoding="utf-8")
    assert 'index = "pytorch-cu128"' in text
    assert "sys_platform != 'darwin'" in text, "macOS 必须回退到 PyPI 的 torch 轮子"
    assert "Apple Silicon" in text and "macOS 11" in text, "macOS 支持范围必须在配置里注明"


def test_lock_has_apple_silicon_torch_wheels():
    text = (ROOT / "uv.lock").read_text(encoding="utf-8")
    assert re.search(
        r"torch-\d+\.\d+\.\d+(?:\+cu\d+)?-cp\d+-cp\d+-macosx_\d+_\d+_arm64\.whl",
        text,
    ), "uv.lock 缺少 Apple Silicon 的 torch 轮子"


def test_macos_shell_entrypoints_auto_allow_cpu():
    for relative in ("setup.sh", "scripts/prepare_full_run.sh"):
        text = (ROOT / relative).read_text(encoding="utf-8")
        assert "Darwin" in text, f"{relative} 缺少 macOS 分支"
        assert "allow_cpu=1" in text, f"{relative} 应在 macOS 自动允许 CPU"
        assert "arm64" in text and "macOS 11" in text, (
            f"{relative} 应说明 Apple Silicon/macOS 11 限制"
        )


def test_check_sh_uses_portable_mktemp_template():
    text = (ROOT / "scripts" / "check.sh").read_text(encoding="utf-8")
    assert 'mktemp "${TMPDIR:-/tmp}/' in text, "BSD/macOS 的 mktemp 需要显式模板"


def test_ci_has_apple_silicon_macos_job():
    text = (ROOT / ".github" / "workflows" / "ci.yml").read_text(encoding="utf-8")
    assert "runs-on: macos-15" in text
    assert 'test "$(uname -m)" = arm64' in text
    assert "uv sync --all-extras --dev" in text
    assert "Console typecheck, tests and build" in text, "macOS CI 应验证控制台前端构建"


def test_macos_shell_entrypoints_detect_rosetta():
    for relative in ("setup.sh", "scripts/prepare_full_run.sh"):
        text = (ROOT / relative).read_text(encoding="utf-8")
        assert "sysctl.proc_translated" in text, f"{relative} 应识别 Rosetta 终端"
        assert "arch -arm64" in text, f"{relative} 应提示用原生 arm64 shell"


def test_windows_scripts_are_crlf_and_find_uv_fallback():
    for relative in (
        "setup.bat",
        "scripts/check.bat",
        "scripts/prepare_full_run.bat",
        "scripts/build_console.bat",
        "scripts/release.bat",
        "scripts/windows/_common.bat",
    ):
        raw = (ROOT / relative).read_bytes()
        assert b"\r\n" in raw, f"{relative} 必须保持 CRLF"
        assert raw.replace(b"\r\n", b"").find(b"\n") == -1, f"{relative} 混入了 LF 行尾"
    for relative in (
        "setup.bat",
        "scripts/check.bat",
        "scripts/prepare_full_run.bat",
        "scripts/build_console.bat",
        "scripts/release.bat",
    ):
        text = (ROOT / relative).read_text(encoding="utf-8")
        assert r"%USERPROFILE%\.local\bin\uv.exe" in text, f"{relative} 缺少 uv 安装目录回退"
    check = (ROOT / "scripts" / "check.bat").read_text(encoding="utf-8")
    assert "GEQ 22" in check, "check.bat 应跳过过旧的 Node"


def test_windows_scripts_support_unc_paths():
    for relative in (
        "setup.bat",
        "scripts/check.bat",
        "scripts/prepare_full_run.bat",
        "scripts/build_console.bat",
        "scripts/windows/_common.bat",
    ):
        text = (ROOT / relative).read_text(encoding="utf-8")
        assert 'pushd "%PROJECT_ROOT%"' in text, f"{relative} 应支持 UNC 项目路径"


def test_pyproject_declares_three_desktop_platforms():
    text = (ROOT / "pyproject.toml").read_text(encoding="utf-8")
    assert "Operating System :: Microsoft :: Windows" in text
    assert "Operating System :: POSIX :: Linux" in text
    assert "Operating System :: MacOS :: MacOS X" in text
    assert "Apple Silicon macOS" in text, "包描述应说明 macOS 以 CPU 运行"


def test_deployment_documents_linux_glibc_requirement():
    text = (ROOT / "docs" / "deployment.md").read_text(encoding="utf-8")
    assert "glibc" in text and "2.28" in text, "Linux 轮子需要注明 glibc >= 2.28"


@pytest.mark.skipif(os.name == "nt", reason="Windows 不检查 POSIX 执行位")
def test_shell_entrypoints_are_executable():
    for relative in (
        "setup.sh",
        "scripts/check.sh",
        "scripts/prepare_full_run.sh",
        "scripts/build_console.sh",
        "scripts/release.sh",
    ):
        assert os.access(ROOT / relative, os.X_OK), f"{relative} 缺少可执行位"
