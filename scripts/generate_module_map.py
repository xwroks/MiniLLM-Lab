"""从代码本身生成模块地图：`docs/v2/MODULE_MAP.md`。

每个模块一行：路径、层、行数、职责（模块 docstring 首行）、对应的教程章节。
目的是让「这个文件是干什么的、去哪读」可查，而不是靠人记。

用法::

    uv run python scripts/generate_module_map.py
    uv run python scripts/generate_module_map.py --check
"""

from __future__ import annotations

import argparse
import ast
import re
import sys
from dataclasses import dataclass
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DOC = ROOT / "docs" / "v2" / "MODULE_MAP.md"
CONTENT = ROOT / "docs" / "v2" / "content"
PACKAGES = ("core", "llm_lab", "pipeline")

LAYERS = [
    ("core", "core（底层：配置 / 硬件 / 输出）"),
    ("llm_lab.model", "llm_lab.model（模型与 tokenizer）"),
    ("llm_lab.training", "llm_lab.training（训练内核与策略）"),
    ("llm_lab.data", "llm_lab.data（数据管线）"),
    ("llm_lab.inference", "llm_lab.inference（推理）"),
    ("llm_lab.evaluation", "llm_lab.evaluation（评估）"),
    ("llm_lab.readiness", "llm_lab.readiness（诊断与门禁）"),
    ("llm_lab.runtime", "llm_lab.runtime（资源档位）"),
    ("llm_lab.api", "llm_lab.api（HTTP API）"),
    ("llm_lab.console", "llm_lab.console（训练控制台）"),
    ("llm_lab", "llm_lab（入口与工具）"),
    ("pipeline", "pipeline（脚本入口）"),
]


@dataclass(frozen=True)
class Module:
    path: str
    layer: str
    lines: int
    duty: str
    chapter: str


def chapter_index(content: Path = CONTENT) -> list[tuple[str, str, str]]:
    """返回 [(id, 编号+标题, 正文)]，按 order 排序。"""
    import yaml

    items = []
    for path in content.glob("*.md"):
        text = path.read_text(encoding="utf-8")
        _, front, body = text.split("---", 2)
        meta = yaml.safe_load(front) or {}
        label = f"{meta.get('number')} · {meta.get('title')}"
        items.append((float(meta.get("order", 999)), str(meta.get("id")), label, body))
    items.sort(key=lambda item: item[0])
    return [(cid, label, body) for _, cid, label, body in items]


def layer_of(rel: str) -> str:
    for prefix, label in LAYERS:
        if rel.startswith(prefix + "/") or rel == prefix + "/__":
            return label
    return "其他"


def duty_of(tree: ast.Module) -> str:
    doc = ast.get_docstring(tree)
    if not doc:
        return "（无模块说明）"
    first = doc.strip().splitlines()[0].strip()
    return first.rstrip("。.")


def collect(content: Path = CONTENT) -> list[Module]:
    chapters = chapter_index(content)
    modules: list[Module] = []
    for package in PACKAGES:
        for path in sorted((ROOT / package).rglob("*.py")):
            if "__pycache__" in path.parts:
                continue
            rel = path.relative_to(ROOT).as_posix()
            text = path.read_text(encoding="utf-8", errors="replace")
            tree = ast.parse(text)
            hit = "—"
            # 文件名要按完整词匹配：避免 context.py 命中 29_long_context.py
            # 这类更长文件名，把模块归到错误的章节。
            name_pattern = re.compile(rf"(?<![\w.-]){re.escape(path.name)}(?![\w.-])")
            for _, label, body in chapters:
                if rel in body or name_pattern.search(body):
                    hit = label
                    break
            modules.append(
                Module(
                    path=rel,
                    layer=layer_of(rel),
                    lines=len(text.splitlines()),
                    duty=duty_of(tree),
                    chapter=hit,
                )
            )
    modules.sort(key=lambda item: (layer_order(item.layer), item.path))
    return modules


def layer_order(label: str) -> int:
    for index, (_, name) in enumerate(LAYERS):
        if name == label:
            return index
    return len(LAYERS)


def render(modules: list[Module]) -> str:
    covered = sum(1 for item in modules if item.chapter != "—")
    lines = [
        "# 模块地图",
        "",
        "> 本文件由 `scripts/generate_module_map.py` 从代码生成，请勿手工编辑。",
        "> 它回答两个问题：**这个文件是干什么的**、**去哪一章读它**。",
        "",
        f"共 {len(modules)} 个模块，其中 {covered} 个已在教程正文中被点名"
        f"（其余模块的说明见本表「职责」列）。",
        "",
    ]
    current = None
    for item in modules:
        if item.layer != current:
            if current is not None:
                lines.append("")
            current = item.layer
            lines += [
                f"## {current}",
                "",
                "| 模块 | 行数 | 职责 | 教程章节 |",
                "|---|---:|---|---|",
            ]
        lines.append(f"| `{item.path}` | {item.lines} | {item.duty} | {item.chapter} |")
    lines.append("")
    return "\n".join(lines) + "\n"


def main() -> None:
    parser = argparse.ArgumentParser(description="生成 docs/v2 的 MODULE_MAP.md")
    parser.add_argument("--check", action="store_true", help="只检查是否为最新")
    args = parser.parse_args()

    modules = collect(CONTENT)
    rendered = render(modules)
    current = DOC.read_text(encoding="utf-8") if DOC.is_file() else ""
    if rendered == current:
        print(f"{DOC.relative_to(ROOT).as_posix()} 是最新的")
        return
    if args.check:
        raise SystemExit(
            f"{DOC.relative_to(ROOT).as_posix()} 与代码不一致，"
            "请运行: uv run python scripts/generate_module_map.py"
        )
    DOC.write_text(rendered, encoding="utf-8", newline="")
    print(f"updated {DOC.relative_to(ROOT).as_posix()} ({len(modules)} modules)")


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError) as exc:
        print(f"错误: {exc}", file=sys.stderr)
        raise SystemExit(1) from exc
