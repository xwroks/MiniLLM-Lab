"""发布契约：版本号六处一致、门禁步数固定、生成步骤齐全。"""

from __future__ import annotations

import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def _version() -> str:
    return (ROOT / "docs" / "v1" / "VERSION").read_text(encoding="utf-8").strip()


def test_version_locations_match_version_file():
    version = _version()
    assert re.fullmatch(r"\d+\.\d+\.\d+", version), f"VERSION 不是 X.Y.Z: {version}"

    pyproject = (ROOT / "pyproject.toml").read_text(encoding="utf-8")
    assert re.search(rf'^version = "{re.escape(version)}"$', pyproject, re.MULTILINE)

    package_init = (ROOT / "llm_lab" / "__init__.py").read_text(encoding="utf-8")
    assert f'__version__ = "{version}"' in package_init

    package = json.loads((ROOT / "console" / "package.json").read_text(encoding="utf-8"))
    assert package["version"] == version

    package_lock = json.loads((ROOT / "console" / "package-lock.json").read_text(encoding="utf-8"))
    assert package_lock["version"] == version
    assert package_lock["packages"][""]["version"] == version

    uv_lock = (ROOT / "uv.lock").read_text(encoding="utf-8")
    assert re.search(
        rf'name = "llm-lab"\r?\nversion = "{re.escape(version)}"',
        uv_lock,
    ), "uv.lock 的 llm-lab 版本未同步"


def test_check_bat_has_twelve_steps_and_generators():
    """门禁步数与关键步骤都是约定，变了要一起改（ch43 与文档都写了十二步）。"""
    text = (ROOT / "scripts" / "check.bat").read_text(encoding="utf-8")
    assert 'set "TOTAL=12"' in text
    assert text.count("echo [STEP") == 12, "check.bat 必须保持十二步"
    assert "regenerate exercise table and module map" in text
    assert "generate_exercises.py" in text
    assert "generate_module_map.py" in text
    # 首尾两步负责发现"检查过程把仓库改脏"
    assert "worktree_snapshot.py snapshot" in text
    assert "worktree_snapshot.py verify" in text


def test_check_sh_matches_check_bat_steps():
    """Linux 脚本必须与 Windows 批处理步数一致，不能各走各的。"""
    bat = (ROOT / "scripts" / "check.bat").read_text(encoding="utf-8")
    sh = (ROOT / "scripts" / "check.sh").read_text(encoding="utf-8")
    bat_steps = re.findall(r"echo \[STEP", bat)
    sh_steps = re.findall(r'echo "\[\d+/\d+\]', sh)
    assert len(bat_steps) == len(sh_steps) == 12, (
        f"check.bat {len(bat_steps)} 步 / check.sh {len(sh_steps)} 步，必须都是十二步"
    )
    for step in (
        "worktree_snapshot.py snapshot",
        "worktree_snapshot.py verify",
        "generate_module_map.py",
    ):
        assert step in bat, f"check.bat 缺少步骤: {step}"
        assert step in sh, f"check.sh 缺少步骤: {step}"
    # 路径分隔符不同：批处理用反斜杠，Shell 用正斜杠
    assert "docs\\build\\build.py" in bat
    assert "docs/build/build.py" in sh
