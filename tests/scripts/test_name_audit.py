"""旧品牌名门禁自身的测试。

改名之后 ``scripts/audit/check_names.py`` 是唯一的把关点，它必须：

1. 在当前仓库上通过（否则门禁一上线就红）；
2. 能抓到新写回的旧品牌名（否则门禁形同虚设）；
3. 放行刻意保留的存储键（否则改名会波及用户已积累的阅读进度）；
4. 跳过构建产物、历史档案与 CHANGELOG（否则历史被改写）。
"""

from __future__ import annotations

import importlib.util
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
AUDIT = ROOT / "scripts" / "audit" / "check_names.py"


def _load_audit():
    spec = importlib.util.spec_from_file_location("check_names_audit", AUDIT)
    assert spec is not None and spec.loader is not None
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def test_repository_has_no_stale_old_name():
    audit = _load_audit()
    problems, stats = audit.find_problems()
    assert stats["files"] > 0, "审计没有扫到任何文件"
    assert problems == [], "\n".join(problems)


def test_detects_reintroduced_old_brand(tmp_path):
    audit = _load_audit()
    (tmp_path / "README.md").write_text("# 旧名 LLM-Lab 被写回来了\n", encoding="utf-8")
    problems, _ = audit.find_problems(tmp_path)
    assert problems, "旧品牌名回归却未报告"
    assert problems[0].startswith("README.md:")


def test_keeps_legacy_identifier_keys(tmp_path):
    audit = _load_audit()
    (tmp_path / "app.ts").write_text('localStorage.getItem("llm-lab.theme");\n', encoding="utf-8")
    problems, _ = audit.find_problems(tmp_path)
    assert problems == [], "刻意保留的存储键被误报"


def test_skips_build_output_history_and_changelog(tmp_path):
    audit = _load_audit()
    for relative in ("build/notes.md", "docs/dev/progress/notes.md", "CHANGELOG.md"):
        target = tmp_path / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text("LLM-Lab\n", encoding="utf-8")
    problems, _ = audit.find_problems(tmp_path)
    assert problems == [], "构建产物或历史档案被误扫"
