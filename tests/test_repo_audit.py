"""把仓库级一致性审计接入 pytest。

审计脚本本身在 ``scripts/audit/`` 下，可独立运行；这里只做薄封装，
让 ``uv run pytest`` 一条命令就能守住链接、锚点和命令口径。
"""

from __future__ import annotations

import importlib.util
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
AUDIT_DIR = ROOT / "scripts" / "audit"


def load_audit(name: str):
    """按文件路径加载审计脚本（它们不是包内模块）。"""
    path = AUDIT_DIR / f"{name}.py"
    spec = importlib.util.spec_from_file_location(f"v1_audit_{name}", path)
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
