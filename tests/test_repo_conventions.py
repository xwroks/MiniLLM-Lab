"""仓库级工程约定：许可证、编辑器配置、Windows 脚本换行、打包元数据。

这些是"文件存在与否"级别的小约定，但一旦被破坏很难第一时间发现，
所以用测试钉住。
"""

from __future__ import annotations

import os
import re
import subprocess
from pathlib import Path

import pytest
import tomllib

ROOT = Path(__file__).resolve().parents[1]
IGNORED = {".venv", "node_modules", ".git", "__pycache__", "dist", "runs"}


def tracked_files(suffix: str) -> list[Path]:
    """列出仓库内指定后缀的文件；遍历时直接剪枝，不进入 .venv/node_modules。"""
    files = []
    for current, dirs, names in os.walk(ROOT):
        current_path = Path(current)
        dirs[:] = [
            name
            for name in dirs
            if name not in IGNORED and not (current_path == ROOT and name == "build")
        ]
        for name in names:
            if name.endswith(suffix):
                files.append(current_path / name)
    return sorted(files)


def test_license_file_exists_and_declares_mitnc():
    license_file = ROOT / "LICENSE"
    assert license_file.is_file(), "仓库缺少 LICENSE 文件"
    text = license_file.read_text(encoding="utf-8")
    assert "SPDX-License-Identifier: LicenseRef-MITNC-1.0" in text, "LICENSE 缺少 SPDX 标识"
    assert "2. NO " in text and "EXCLUSION AND RESERVATION OF RIGHTS." in text, (
        "LICENSE 缺少第 2 条排除与权利保留条款"
    )
    assert "Excluded Party" in text and "Excluded Uses" in text, "LICENSE 未声明排除对象与排除用途"
    assert "text and data mining" in text, "LICENSE 缺少文本与数据挖掘退出声明"
    assert "Copyright (c) 2026 pengtao (MiniLLM-Lab)" in text, "LICENSE 版权行未替换为本项目作者"


def test_editorconfig_exists_and_covers_key_types():
    editorconfig = ROOT / ".editorconfig"
    assert editorconfig.is_file(), "仓库缺少 .editorconfig"
    text = editorconfig.read_text(encoding="utf-8")
    for pattern in ("[*.py]", "[*.{md,markdown}]", "[*.{bat,cmd}]", "[*.sh]"):
        assert pattern in text, f".editorconfig 缺少 {pattern} 段"


def test_pyproject_declares_packaging_metadata():
    """wheel 的 METADATA 里要有描述、许可证与作者，否则包信息是空的。"""
    data = tomllib.loads((ROOT / "pyproject.toml").read_text(encoding="utf-8"))
    project = data["project"]

    readme = project.get("readme")
    assert readme == "README.md", "pyproject 未声明 readme，wheel 里就没有长描述"
    assert (ROOT / "README.md").is_file()

    license_value = project.get("license")
    if isinstance(license_value, dict):
        license_value = license_value.get("text")
    assert license_value == "LicenseRef-MITNC-1.0", (
        f"pyproject 许可证应为 LicenseRef-MITNC-1.0，实际 {license_value!r}"
    )

    assert project.get("authors"), "pyproject 未声明作者"
    assert project.get("classifiers"), "pyproject 未声明 classifiers"
    assert project.get("keywords"), "pyproject 未声明关键词"


def test_third_party_notices_cover_bundled_frontend():
    """wheel 里打包了 console/static 前端 bundle，必须同时附带第三方许可证清单。"""
    notices = ROOT / "docs" / "THIRD_PARTY_NOTICES.md"
    assert notices.is_file(), "仓库缺少 docs/THIRD_PARTY_NOTICES.md"

    text = notices.read_text(encoding="utf-8")
    for name in (
        "React",
        "React Router",
        "TanStack Query",
        "Zustand",
        "Apache ECharts",
        "ZRender",
    ):
        assert name in text, f"第三方许可证清单缺少 {name}"
    for license_id in ("MIT", "Apache-2.0", "BSD-3-Clause"):
        assert license_id in text, f"第三方许可证清单缺少 {license_id}"

    data = tomllib.loads((ROOT / "pyproject.toml").read_text(encoding="utf-8"))
    license_files = data["project"].get("license-files", [])
    assert "docs/THIRD_PARTY_NOTICES.md" in license_files, "wheel 元数据未包含第三方许可证清单"


def test_ci_and_test_dependencies_are_tracked():
    """CI 与测试依赖的源码必须真正入库，不能只存在于本机工作区。"""
    if not (ROOT / ".git").exists():
        pytest.skip("不在 Git 工作区中")

    required = (
        "docs/build/build.py",
        "docs/build/content/01_spec.md",
        "docs/build/examples/step03_cli.py",
        "docs/build/site/index.html",
        "console/src/features/checkpoints/CheckpointPage.tsx",
    )
    for relative in required:
        assert (ROOT / relative).is_file(), f"仓库缺少 {relative}"
        ignored = subprocess.run(
            ["git", "check-ignore", "--quiet", "--", relative],
            cwd=ROOT,
            capture_output=True,
        )
        assert ignored.returncode == 1, f"{relative} 仍被 .gitignore 忽略"
        tracked = subprocess.run(
            ["git", "ls-files", "--error-unmatch", "--", relative],
            cwd=ROOT,
            capture_output=True,
        )
        assert tracked.returncode == 0, f"{relative} 未被 git 跟踪"


def test_console_build_scripts_stay_in_sync():
    """Windows/Linux 的控制台构建脚本必须成对存在，且关键步骤一致。

    之前只有 build_console.bat，Linux 用户没有等价入口；一旦两边步骤漂移，
    打包进 wheel 的前端产物就会与源码不一致。
    """
    bat = ROOT / "scripts" / "build_console.bat"
    linux_sh = ROOT / "scripts" / "linux" / "build_console.sh"
    macos_sh = ROOT / "scripts" / "macos" / "build_console.sh"
    posix = ROOT / "scripts" / "_posix_common.sh"
    sync = ROOT / "scripts" / "sync_console_static.py"
    for path in (bat, linux_sh, macos_sh, posix, sync):
        assert path.is_file(), f"仓库缺少 {path.relative_to(ROOT)}"

    required_steps = (
        "test:run",
        "typecheck",
        "build",
        "sync_console_static.py",
        "test_distribution.py",
        "test_idle_resources.py",
    )
    bat_text = bat.read_text(encoding="utf-8")
    sh_text = posix.read_text(encoding="utf-8")
    for wrapper in (linux_sh, macos_sh):
        assert "posix_build_console" in wrapper.read_text(encoding="utf-8"), (
            f"{wrapper.relative_to(ROOT)} 必须复用共享构建实现"
        )
    for step in required_steps:
        assert step in bat_text, f"build_console.bat 缺少步骤: {step}"
        assert step in sh_text, f"build_console.sh 缺少步骤: {step}"

    # 两个脚本都必须真正调用同一个同步实现，而不是各自复制拷贝逻辑。
    assert "sync_console_static.py" in bat_text
    assert "sync_console_static.py" in sh_text

    # 清理的 egg-info 目录名必须与 setuptools 实际生成的目录名一致。
    # setuptools 把发行名里的连字符换成下划线但保留大小写（MiniLLM-Lab ->
    # MiniLLM_Lab.egg-info），而 wheel 文件名才用全小写归一化形式。两者混淆
    # 时清理会静默落空、构建后残留目录，故在此钉死。
    project_name = tomllib.loads((ROOT / "pyproject.toml").read_text(encoding="utf-8"))["project"][
        "name"
    ]
    egg_info = re.sub(r"[^A-Za-z0-9.]+", "_", project_name) + ".egg-info"
    assert egg_info in bat_text, (
        f"build_console.bat 清理的 egg-info 目录名与实际生成名 {egg_info} 不一致"
    )
    assert egg_info in sh_text, (
        f"build_console.sh 清理的 egg-info 目录名与实际生成名 {egg_info} 不一致"
    )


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


def test_site_copy_sources_use_lf():
    """站点构建按字节复制这些源文件；源文件 CRLF 会破坏跨平台产物一致性。"""
    roots = (
        "docs/v1/assets",
        "docs/v1/demos",
        "docs/v1/diagrams",
        "docs/v1/vendor",
        "docs/v1/charts",
        "docs/diagrams",
    )
    suffixes = {".html", ".css", ".js", ".mjs", ".json", ".svg", ".txt"}
    paths = [
        ROOT / "docs" / "v1" / name for name in ("theme.css", "tutorial.css", "diagram-anim.css")
    ]
    paths += [ROOT / "docs" / "v1" / "index.html", ROOT / "docs" / "index.html"]
    paths += [ROOT / "docs" / "build" / name for name in ("style.css", "favicon.svg")]
    for root in roots:
        paths.extend(
            path
            for path in (ROOT / root).rglob("*")
            if path.is_file() and path.suffix.lower() in suffixes
        )
    offenders = [
        path.relative_to(ROOT).as_posix() for path in paths if b"\r\n" in path.read_bytes()
    ]
    assert offenders == [], f"以下站点源文件含 CRLF: {offenders[:10]}"


TEXT_SUFFIXES = (
    ".py",
    ".md",
    ".txt",
    ".yaml",
    ".yml",
    ".json",
    ".toml",
    ".bat",
    ".sh",
    ".ts",
    ".tsx",
    ".js",
    ".jsx",
    ".css",
    ".html",
    ".svg",
)


def test_no_replacement_characters():
    """U+FFFD 是编码事故的残留：合法 UTF-8，但页面上会显示成乱码。"""
    offenders = []
    for suffix in TEXT_SUFFIXES:
        for path in tracked_files(suffix):
            text = path.read_text(encoding="utf-8", errors="replace")
            if "\ufffd" in text:
                offenders.append(path.relative_to(ROOT).as_posix())
    assert offenders == [], f"以下文件含乱码替换字符 U+FFFD: {sorted(set(offenders))}"
