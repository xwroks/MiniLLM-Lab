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


def test_check_bat_has_ten_steps_and_generators():
    text = (ROOT / "scripts" / "check.bat").read_text(encoding="utf-8")
    assert 'set "TOTAL=10"' in text
    assert text.count("echo [STEP") == 10, "check.bat 必须保持十步"
    assert "regenerate exercise table and module map" in text
    assert "generate_exercises.py" in text
    assert "generate_module_map.py" in text
