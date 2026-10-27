"""包依赖方向守卫。

项目分层必须保持单向::

    core  <-  llm_lab  <-  pipeline

- ``core``：基础层（配置类型、硬件探测），不依赖任何内部包；
- ``llm_lab``：工程实现层，只依赖 ``core``；
- ``pipeline``：脚本层，依赖 ``core`` 与 ``llm_lab``。

一旦出现反向依赖（例如 ``llm_lab`` 反过来 import ``pipeline``），
新人按目录顺序阅读就会迷路，因此在这里用测试锁死。
"""

from __future__ import annotations

import ast
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
LAYERS = ("core", "llm_lab", "pipeline")
ALLOWED = {
    "core": {"core"},
    "llm_lab": {"core", "llm_lab"},
    "pipeline": {"core", "llm_lab", "pipeline"},
}


def imported_roots(path: Path) -> set[str]:
    """取出该文件 import 的项目内部顶层包名。"""
    tree = ast.parse(path.read_text(encoding="utf-8"), filename=str(path))
    roots: set[str] = set()
    for node in ast.walk(tree):
        if isinstance(node, ast.Import):
            for alias in node.names:
                head = alias.name.split(".")[0]
                if head in LAYERS:
                    roots.add(head)
        elif isinstance(node, ast.ImportFrom):
            if node.level:  # 相对导入，天然不越层
                continue
            head = (node.module or "").split(".")[0]
            if head in LAYERS:
                roots.add(head)
    return roots


def test_package_dependencies_are_one_direction():
    violations: list[str] = []
    for layer, allowed in ALLOWED.items():
        for path in sorted((ROOT / layer).rglob("*.py")):
            for dependency in sorted(imported_roots(path)):
                if dependency not in allowed:
                    violations.append(
                        f"{path.relative_to(ROOT).as_posix()} -> {dependency}"
                        f"（{layer} 只能依赖 {sorted(allowed)}）"
                    )
    assert violations == [], "包依赖方向被破坏:\n" + "\n".join(violations)


def test_configuration_types_have_a_single_definition():
    """ModelConfig 等类型只能在 core.config_schema 定义一次。"""
    definition = ROOT / "core" / "config_schema.py"
    tree = ast.parse(definition.read_text(encoding="utf-8"), filename=str(definition))
    defined = {
        node.name
        for node in tree.body
        if isinstance(node, ast.ClassDef)
    }
    assert "ModelConfig" in defined

    # 其它地方不允许再定义同名 dataclass（只允许 import / 再导出）
    offenders: list[str] = []
    for layer in LAYERS:
        for path in sorted((ROOT / layer).rglob("*.py")):
            if path == definition:
                continue
            try:
                other = ast.parse(path.read_text(encoding="utf-8"), filename=str(path))
            except SyntaxError:
                continue
            for node in other.body:
                if isinstance(node, ast.ClassDef) and node.name in defined:
                    offenders.append(path.relative_to(ROOT).as_posix())
    assert offenders == [], f"这些文件重复定义了配置类型: {offenders}"


def test_model_architecture_lives_in_one_place():
    """模型定义只有一份，且与它依赖的 tokenizer 资源同包。"""
    model_dir = ROOT / "llm_lab" / "model"
    assert (model_dir / "architecture.py").is_file()
    assert (model_dir / "tokenizer.json").is_file()
    assert (model_dir / "tokenizer_config.json").is_file()
    # pipeline 不应再持有模型定义
    assert not (ROOT / "pipeline" / "model").exists()
