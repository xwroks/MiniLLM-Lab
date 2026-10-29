"""
Lab 32: 架构与分层

实验目标：
- 用一条检查守住依赖方向：入口 → 应用 → 底层，箭头只能向下
- 看到反向 import 会被自动抓出来
- 理解"入口层薄、底层稳定"为什么能降低改动成本

用法：
    uv run python labs/32_architecture.py
"""

import re

from _common import banner, check, configure_console_output, expect, key_points, next_step

LAYERS = {"core": 0, "app": 1, "entry": 2}

CLEAN = {
    "core/config.py": ["import json"],
    "core/hardware.py": ["from core.config import load"],
    "app/data.py": ["from core.config import load"],
    "app/training.py": ["from core.hardware import plan", "from app.data import batches"],
    "entry/cli.py": ["from app.training import train"],
}

BROKEN = dict(CLEAN)
BROKEN["core/config.py"] = ["from app.training import Trainer"]

IMPORT_RE = re.compile(r"^(?:from|import)\s+([\w.]+)")


def module_path(statement: str) -> str | None:
    match = IMPORT_RE.match(statement.strip())
    if not match:
        return None
    return match.group(1).replace(".", "/") + ".py"


def find_violations(tree: dict[str, list[str]]) -> list[tuple[str, str]]:
    violations = []
    for source, statements in tree.items():
        source_layer = LAYERS.get(source.split("/", 1)[0])
        if source_layer is None:
            continue
        for statement in statements:
            target = module_path(statement)
            if target is None or target not in tree:
                continue
            target_layer = LAYERS.get(target.split("/", 1)[0])
            if target_layer is not None and target_layer > source_layer:
                violations.append((source, target))
    return violations


def main():
    configure_console_output()
    banner("Lab 32: 架构与分层")
    print("分层不是画在文档里的图，而是一条能被测试执行的规则。")
    print()

    clean = find_violations(CLEAN)
    print(f"[1] 干净树：{len(CLEAN)} 个文件，违规 {len(clean)} 条")
    for source, target in clean:
        print(f"  ✗ {source} → {target}")
    check(clean == [], "干净树没有任何反向依赖")

    broken = find_violations(BROKEN)
    print(f"[2] 反向依赖树：违规 {len(broken)} 条")
    for source, target in broken:
        print(f"  ✗ {source} → {target}（底层依赖了应用层）")
    check(len(broken) == 1, "反向 import 被抓到 1 条")
    check(broken[0][0] == "core/config.py", "违规来源被精确定位")

    expect(
        [
            "干净树 0 违规",
            "core 反向 import app 会被抓出，并定位到具体文件",
            "entry → app → core 是允许的方向",
        ]
    )
    key_points(
        [
            "依赖方向只能单向：入口 → 应用 → 底层",
            "底层一旦依赖上层，就会出现循环与无法独立测试",
            "分层检查应该写成测试，而不是写在文档里",
            "按层分目录是结果，不是起点；先画依赖再落目录",
        ]
    )
    print()
    next_step("跑 labs/33_minimal_runnable.py，让这套结构真正跑起来")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """在 `BROKEN` 里再加一条 `app → entry` 的反向依赖"""
EXPECT = """违规数变成 2 条，检查器仍能逐条定位"""
