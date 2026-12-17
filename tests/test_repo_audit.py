"""把仓库级一致性审计接入 pytest。

审计脚本本身在 ``scripts/audit/`` 下，可独立运行；这里只做薄封装，
让 ``uv run pytest`` 一条命令就能守住链接、锚点和命令口径。
"""

from __future__ import annotations

import importlib.util
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
AUDIT_DIR = ROOT / "scripts" / "audit"

EXTRA_AUDITS = (
    ("check_readability.py", ["--check"]),
    ("check_visual_coverage.py", ["--check"]),
    ("check_diagram_fonts.py", ["--check"]),
    ("check_formula_scaffolding.py", []),
    ("check_learning_cards.py", []),
    ("check_terminology.py", []),
)


def load_audit(name: str):
    """按文件路径加载审计脚本（它们不是包内模块）。"""
    path = AUDIT_DIR / f"{name}.py"
    spec = importlib.util.spec_from_file_location(f"repo_audit_{name}", path)
    assert spec and spec.loader, f"无法加载审计脚本: {path}"
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def test_repo_links_and_anchors_resolve():
    """仓库内所有 Markdown / HTML 链接与锚点都必须可解析。"""
    module = load_audit("check_links")
    problems, _stats = module.find_problems()
    assert problems == [], "失效链接或锚点:\n" + "\n".join(problems)


def test_repo_commands_reference_real_targets():
    """文档里的 uv run 命令必须指向真实脚本、模块或 CLI 子命令。"""
    module = load_audit("check_commands")
    problems, stats = module.find_problems()
    assert stats["commands"] > 0, "文档里应至少出现一条 uv run 命令"
    assert problems == [], "命令指向不存在的目标:\n" + "\n".join(problems)


def test_figures_and_demos_meet_quality_rules():
    """图表必须有图注、有动画、有降级，站点副本必须与源一致。"""
    module = load_audit("check_figures")
    problems, files = module.find_problems()
    assert files > 0
    assert problems == [], "图表与演示未达标:\n" + "\n".join(problems)


@pytest.mark.parametrize(("name", "args"), EXTRA_AUDITS, ids=[name for name, _ in EXTRA_AUDITS])
def test_quality_audit_scripts_pass(name: str, args: list[str]):
    """可读性、视觉覆盖、图表字体、公式脚手架、学习卡与术语审计同样必须通过。"""
    completed = subprocess.run(
        [sys.executable, str(AUDIT_DIR / name), *args],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        timeout=120,
    )
    assert completed.returncode == 0, (
        f"{name} 未通过:\n{completed.stdout[-2000:]}\n{completed.stderr[-2000:]}"
    )


def test_historical_archives_are_removed():
    """历史规划/进度归档与验收计划不再随仓库分发，避免读者误读旧口径。"""
    for name in ("dev", "v1/plans"):
        assert not (ROOT / "docs" / name).exists(), f"docs/{name} 应已清理"


def test_ci_workflow_is_valid_and_references_existing_scripts():
    """CI 工作流必须是合法 YAML，且引用的仓库脚本真实存在。"""
    import yaml

    workflow = ROOT / ".github" / "workflows" / "ci.yml"
    data = yaml.safe_load(workflow.read_text(encoding="utf-8"))
    assert data and "jobs" in data, "CI 工作流缺少 jobs"

    steps = []
    for job in data["jobs"].values():
        steps.extend(job.get("steps", []))
    commands = "\n".join(step.get("run", "") for step in steps)
    for script in (
        "scripts/audit/check_links.py",
        "scripts/audit/check_commands.py",
        "scripts/audit/check_names.py",
        "scripts/audit/check_figures.py",
        "scripts/audit/check_readability.py",
        "scripts/audit/check_visual_coverage.py",
        "scripts/audit/check_diagram_fonts.py",
        "scripts/audit/check_formula_scaffolding.py",
        "scripts/audit/check_learning_cards.py",
        "scripts/audit/check_terminology.py",
        "scripts/generate_exercises.py",
        "scripts/generate_module_map.py",
        "scripts/generate_lab_route.py",
        "docs/v1/build.py",
        "docs/v1/sync_history.py",
    ):
        assert script in commands or script.replace("/", "\\") in commands, f"CI 未运行 {script}"
    assert "ruff format --check" in commands, "CI 未校验代码格式"
