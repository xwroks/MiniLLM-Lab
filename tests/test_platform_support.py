"""安装与锁文件必须覆盖 Windows/Linux/macOS 的平台差异。"""

from __future__ import annotations

import os
import re
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]

SEQUENCE = (
    "01_preflight.sh",
    "02_start_console.sh",
    "03_start_pretrain.sh",
    "04_start_sft.sh",
    "05_start_dpo.sh",
    "06_start_service.sh",
)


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


def test_each_os_has_its_own_entry_scripts():
    expected = [
        "setup-linux.sh",
        "setup-macos.sh",
        "scripts/linux/check.sh",
        "scripts/linux/prepare_full_run.sh",
        "scripts/linux/build_console.sh",
        "scripts/linux/release.sh",
        "scripts/linux/_common.sh",
        "scripts/macos/check.sh",
        "scripts/macos/prepare_full_run.sh",
        "scripts/macos/build_console.sh",
        "scripts/macos/release.sh",
        "scripts/macos/_common.sh",
    ]
    expected += [f"scripts/linux/{name}" for name in SEQUENCE]
    expected += [f"scripts/macos/{name}" for name in SEQUENCE]
    for relative in expected:
        assert (ROOT / relative).is_file(), f"缺少平台独立脚本: {relative}"


def test_legacy_entry_points_dispatch_by_platform():
    for relative, target in (
        ("setup.sh", "setup-{platform}.sh"),
        ("scripts/check.sh", "scripts/{platform}/check.sh"),
        ("scripts/prepare_full_run.sh", "scripts/{platform}/prepare_full_run.sh"),
        ("scripts/build_console.sh", "scripts/{platform}/build_console.sh"),
        ("scripts/release.sh", "scripts/{platform}/release.sh"),
    ):
        text = (ROOT / relative).read_text(encoding="utf-8")
        assert "Linux)" in text and "Darwin)" in text, f"{relative} 必须按系统分发"
        linux_target = target.format(platform="linux")
        macos_target = target.format(platform="macos")
        assert linux_target in text, f"{relative} 缺少 Linux 分发"
        assert macos_target in text, f"{relative} 缺少 macOS 分发"


def test_linux_scripts_do_not_embed_macos_logic():
    paths = [
        ROOT / "setup-linux.sh",
        ROOT / "scripts/linux/_common.sh",
        ROOT / "scripts/linux/check.sh",
        ROOT / "scripts/linux/prepare_full_run.sh",
        *[ROOT / "scripts/linux" / name for name in SEQUENCE],
    ]
    for path in paths:
        text = path.read_text(encoding="utf-8")
        for marker in ("Darwin", "sw_vers", "proc_translated", "arch -arm64"):
            assert marker not in text, f"{path.relative_to(ROOT)} 不应包含 macOS 专属逻辑: {marker}"


def test_macos_shell_entrypoints_auto_allow_cpu():
    setup = (ROOT / "setup-macos.sh").read_text(encoding="utf-8")
    common = (ROOT / "scripts" / "_posix_common.sh").read_text(encoding="utf-8")
    assert "posix_require_apple_silicon" in setup, "setup-macos.sh 必须校验 Apple Silicon"
    assert "setup_allow_cpu=1" in setup, "macOS 应自动允许 CPU"
    assert "if [[ $platform == macos ]]" in common, "训练准备必须按平台分支"
    assert "prepare_allow_cpu=1" in common, "macOS 训练准备应自动允许 CPU"
    assert "arm64" in common and "macOS 11" in common, "macOS 支持范围必须写明"
    macos_common = (ROOT / "scripts" / "macos" / "_common.sh").read_text(encoding="utf-8")
    assert "POSIX_ALLOW_CPU=1" in macos_common, "macOS 训练序列应自动允许 CPU"


def test_macos_shell_entrypoints_detect_rosetta():
    common = (ROOT / "scripts" / "_posix_common.sh").read_text(encoding="utf-8")
    assert "sysctl.proc_translated" in common, "应识别 Rosetta 终端"
    assert "arch -arm64" in common, "应提示用原生 arm64 shell"


def test_check_sh_uses_portable_mktemp_template():
    text = (ROOT / "scripts" / "_posix_common.sh").read_text(encoding="utf-8")
    assert 'mktemp "${TMPDIR:-/tmp}/' in text, "BSD/macOS 的 mktemp 需要显式模板"


def test_ci_has_apple_silicon_macos_job():
    text = (ROOT / ".github" / "workflows" / "ci.yml").read_text(encoding="utf-8")
    start = text.index("  checks-macos:")
    end = text.index("\n  console:", start)
    macos = text[start:end]
    assert "runs-on: macos-15" in macos
    assert 'test "$(uname -m)" = arm64' in macos
    assert "uv sync --frozen --all-extras --dev" in macos
    assert "Console typecheck, tests and build" in macos, "macOS CI 应验证控制台前端构建"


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


def test_windows_training_sequence_allows_cpu_when_no_gpu():
    common = (ROOT / "scripts" / "windows" / "_common.bat").read_text(encoding="utf-8")
    preflight = (ROOT / "scripts" / "windows" / "01_preflight.bat").read_text(encoding="utf-8")
    for name, text in (("_common.bat", common), ("01_preflight.bat", preflight)):
        assert "where nvidia-smi" in text, f"{name} 应检测 GPU"
        assert "--allow-cpu" in text, f"{name} 应在无 GPU 时允许 CPU"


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
    entries = [
        "setup.sh",
        "setup-linux.sh",
        "setup-macos.sh",
        "scripts/check.sh",
        "scripts/prepare_full_run.sh",
        "scripts/build_console.sh",
        "scripts/release.sh",
    ]
    entries += [f"scripts/linux/{name}" for name in SEQUENCE]
    entries += [f"scripts/macos/{name}" for name in SEQUENCE]
    entries += [
        "scripts/linux/check.sh",
        "scripts/linux/prepare_full_run.sh",
        "scripts/linux/build_console.sh",
        "scripts/linux/release.sh",
        "scripts/macos/check.sh",
        "scripts/macos/prepare_full_run.sh",
        "scripts/macos/build_console.sh",
        "scripts/macos/release.sh",
    ]
    for relative in entries:
        assert os.access(ROOT / relative, os.X_OK), f"{relative} 缺少可执行位"
