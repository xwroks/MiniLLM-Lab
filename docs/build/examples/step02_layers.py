"""
第 2 步示例：用一条检查守住依赖方向。

运行：
    uv run python docs/build/examples/step02_layers.py

示例用一个虚拟目录树演示：入口 → 应用 → 底层，箭头只能向下。
脚本会检查两棵树（一棵干净、一棵故意反向 import），证明检查器真的能抓到违规。
"""

from __future__ import annotations

import re

# 层号越小越底层；依赖只能从大层指向小层
LAYERS = {"core": 0, "app": 1, "entry": 2}

CLEAN = {
    "core/config.py": ["import json"],
    "core/hardware.py": ["from core.config import load"],
    "app/data.py": ["from core.config import load"],
    "app/training.py": ["from core.hardware import plan", "from app.data import batches"],
    "entry/cli.py": ["from app.training import train"],
}

BROKEN = dict(CLEAN)
# 故意让底层依赖应用层：core 引用了 app
BROKEN["core/config.py"] = ["from app.training import Trainer"]

IMPORT_RE = re.compile(r"^(?:from|import)\s+([\w.]+)")


def module_path(statement: str) -> str | None:
    match = IMPORT_RE.match(statement.strip())
    if not match:
        return None
    target = match.group(1)
    return target.replace(".", "/") + ".py"


def layer_of(path: str) -> int | None:
    head = path.split("/", 1)[0]
    return LAYERS.get(head)


def find_violations(tree: dict[str, list[str]]) -> list[tuple[str, str, str]]:
    """返回 [(来源文件, 被 import 的文件, 说明)]。"""
    violations = []
    for source, statements in tree.items():
        source_layer = layer_of(source)
        if source_layer is None:
            continue
        for statement in statements:
            target = module_path(statement)
            if target is None or target not in tree:
                continue
            target_layer = layer_of(target)
            if target_layer is None:
                continue
            if target_layer > source_layer:
                violations.append(
                    (
                        source,
                        target,
                        f"{'底层' if source_layer == 0 else '应用层'}不应依赖上层",
                    )
                )
    return violations


def render(name: str, tree: dict[str, list[str]]) -> int:
    violations = find_violations(tree)
    print(f"[{name}] 共 {len(tree)} 个文件，违规 {len(violations)} 条")
    for source, target, reason in violations:
        print(f"  ✗ {source} → {target}（{reason}）")
    if not violations:
        print("  ✅ 依赖方向正确")
    print()
    return len(violations)


def main() -> int:
    print("=" * 62)
    print("  第 2 步：分层检查")
    print("=" * 62)
    print()

    clean = render("干净树", CLEAN)
    broken = render("反向依赖树", BROKEN)

    assert clean == 0, "干净树不应有违规"
    assert broken == 1, f"反向依赖树应检出 1 条违规，实际 {broken}"
    assert any(source == "core/config.py" for source, _, _ in find_violations(BROKEN))

    print("✅ 检查器工作正常：干净树通过，反向 import 被抓到")
    print("   真实项目里，这条检查就是一个 pytest 用例（tests/test_package_layers.py）")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
