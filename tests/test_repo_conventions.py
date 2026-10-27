"""仓库级工程约定：许可证、编辑器配置、Windows 脚本换行。

这些是"文件存在与否"级别的小约定，但一旦被破坏很难第一时间发现，
所以用测试钉住。
"""

from __future__ import annotations

from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
IGNORED = {".venv", "node_modules", ".git", "build", "dist", "runs"}


def tracked_files(suffix: str) -> list[Path]:
    return [
        path
        for path in ROOT.rglob(f"*{suffix}")
        if path.is_file() and not IGNORED.intersection(path.parts)
    ]


def test_license_file_exists_and_declares_mit():
    license_file = ROOT / "LICENSE"
    assert license_file.is_file(), "仓库缺少 LICENSE 文件"
    text = license_file.read_text(encoding="utf-8")
    assert "MIT License" in text, "LICENSE 未声明 MIT"


def test_editorconfig_exists_and_covers_key_types():
    editorconfig = ROOT / ".editorconfig"
    assert editorconfig.is_file(), "仓库缺少 .editorconfig"
    text = editorconfig.read_text(encoding="utf-8")
    for pattern in ("[*.py]", "[*.{md,markdown}]", "[*.{bat,cmd}]", "[*.sh]"):
        assert pattern in text, f".editorconfig 缺少 {pattern} 段"


def test_windows_batch_files_use_crlf():
    """cmd.exe 对 LF-only 的 .bat 在标签/goto 处有已知怪问题，统一 CRLF。"""
    offenders = []
    for path in tracked_files(".bat"):
        data = path.read_bytes()
        if data.count(b"\r\n") != data.count(b"\n"):
            offenders.append(path.relative_to(ROOT).as_posix())
    assert offenders == [], f"以下 .bat 不是 CRLF 换行: {offenders}"


def test_unix_scripts_use_lf():
    offenders = []
    for path in tracked_files(".sh"):
        data = path.read_bytes()
        if b"\r\n" in data:
            offenders.append(path.relative_to(ROOT).as_posix())
    assert offenders == [], f"以下 .sh 含 CRLF 换行: {offenders}"
