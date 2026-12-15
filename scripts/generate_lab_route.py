"""生成章节与实验的单一事实源：`docs/v2/lab_route.yaml` 和 `docs/v2/CHAPTER_LAB_MAP.md`。

教程源文件名（`ch10b.md`）与页面显示章号（第 12 章）不是一回事；
lab 文件编号（`labs/17_ffnn_lm.py`）与教学顺序也不是一回事。
本脚本把「源文件 → 显示章号 → 本节 lab → 教学顺序」固化成可测试的数据，
避免 README、guide 和 lab 输出各自维护一套编号。

用法::

    uv run python scripts/generate_lab_route.py
    uv run python scripts/generate_lab_route.py --check
"""

from __future__ import annotations

import argparse
import re
import sys
from dataclasses import dataclass
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
CONTENT = ROOT / "docs" / "v2" / "content"
LABS = ROOT / "labs"
GUIDE = ROOT / "docs" / "guide.md"
ROUTE_YAML = ROOT / "docs" / "v2" / "lab_route.yaml"
ROUTE_MD = ROOT / "docs" / "v2" / "CHAPTER_LAB_MAP.md"


@dataclass(frozen=True)
class Chapter:
    file: str
    id: str
    number: str
    order: float
    title: str
    section: str
    labs: tuple[str, ...]
    commands: tuple[str, ...]

    @property
    def label(self) -> str:
        return f"第{int(self.number)}章 · {self.title}"


@dataclass(frozen=True)
class Lab:
    file: str
    id: str
    title: str
    guide_order: int | None
    chapters: tuple[str, ...]
    first_chapter: str


def _read_front_matter(path: Path) -> tuple[dict, str]:
    text = path.read_text(encoding="utf-8")
    if not text.startswith("---"):
        raise ValueError(f"{path} 缺少 YAML front matter")
    _, front, body = text.split("---", 2)
    return yaml.safe_load(front) or {}, body


def _normalise_lab(value: object) -> str:
    return str(value).replace("\\", "/").strip()


def chapters() -> list[Chapter]:
    items: list[Chapter] = []
    for path in sorted(CONTENT.glob("*.md")):
        meta, _ = _read_front_matter(path)
        number = str(meta.get("number", "")).strip()
        if not number:
            raise ValueError(f"{path.name} 缺少 number")
        items.append(
            Chapter(
                file=path.relative_to(ROOT).as_posix(),
                id=str(meta.get("id") or path.stem),
                number=number,
                order=float(meta.get("order", 999)),
                title=str(meta.get("title", "")).strip(),
                section=str(meta.get("section", "")).strip(),
                labs=tuple(_normalise_lab(x) for x in (meta.get("labs") or [])),
                commands=tuple(str(x).strip() for x in (meta.get("commands") or [])),
            )
        )
    items.sort(key=lambda item: item.order)
    return items


def guide_order() -> dict[str, int]:
    text = GUIDE.read_text(encoding="utf-8")
    order: dict[str, int] = {}
    for index, match in enumerate(re.findall(r"^\|\s*Lab\s+(\d+)\s*\|", text, re.M), 1):
        order[match] = index
    return order


def _lab_title(path: Path) -> str:
    text = path.read_text(encoding="utf-8", errors="replace")
    match = re.search(r"Lab\s*\d+\s*[:：]\s*([^\n]+)", "\n".join(text.splitlines()[:40]))
    if not match:
        raise ValueError(f"{path.name} 找不到 `Lab NN: 标题`")
    return match.group(1).strip()


def labs(chapter_items: list[Chapter]) -> list[Lab]:
    by_lab: dict[str, list[str]] = {}
    for chapter in chapter_items:
        for lab in chapter.labs:
            by_lab.setdefault(lab, []).append(chapter.id)

    order = guide_order()
    items: list[Lab] = []
    for path in sorted(LABS.glob("[0-9][0-9]_*.py")):
        rel = path.relative_to(ROOT).as_posix()
        lab_id = path.name[:2]
        occurrences = by_lab.get(rel, [])
        if not occurrences:
            raise ValueError(f"{rel} 没有被任何章节引用")
        first = next(
            (chapter_id for chapter_id in occurrences if chapter_id != "basics"),
            occurrences[0],
        )
        items.append(
            Lab(
                file=rel,
                id=lab_id,
                title=_lab_title(path),
                guide_order=order.get(lab_id),
                chapters=tuple(occurrences),
                first_chapter=first,
            )
        )
    return items


def _route_data(chapter_items: list[Chapter], lab_items: list[Lab]) -> dict:
    return {
        "version": 1,
        "generated_by": "scripts/generate_lab_route.py",
        "chapters": [
            {
                "file": chapter.file,
                "id": chapter.id,
                "number": chapter.number,
                "order": int(chapter.order) if chapter.order.is_integer() else chapter.order,
                "title": chapter.title,
                "section": chapter.section,
                "labs": list(chapter.labs),
                "commands": list(chapter.commands),
            }
            for chapter in chapter_items
        ],
        "labs": [
            {
                "file": lab.file,
                "id": lab.id,
                "title": lab.title,
                "guide_order": lab.guide_order,
                "first_chapter": lab.first_chapter,
                "chapters": list(lab.chapters),
            }
            for lab in lab_items
        ],
    }


def render_yaml(chapter_items: list[Chapter], lab_items: list[Lab]) -> str:
    header = (
        "# 由 scripts/generate_lab_route.py 生成，请勿手工编辑。\n"
        "# 源文件 id 稳定；number 只用于页面显示；guide_order 是 docs/guide.md 的教学顺序。\n"
    )
    body = yaml.safe_dump(
        _route_data(chapter_items, lab_items),
        allow_unicode=True,
        sort_keys=False,
        width=120,
    )
    return header + body


def _join_labs(values: tuple[str, ...]) -> str:
    return "<br>".join(f"`{value}`" for value in values) if values else "—"


def render_markdown(chapter_items: list[Chapter], lab_items: list[Lab]) -> str:
    by_id = {chapter.id: chapter for chapter in chapter_items}
    lines = [
        "# 章节与实验路由",
        "",
        "> 本文件由 `scripts/generate_lab_route.py` 生成，请勿手工编辑。",
        "> 源文件的 `id` 是稳定标识；页面的 `number` 才是显示章号，",
        "> `labs/` 的文件编号也不等于教学顺序。",
        "",
        "## 编号规则",
        "",
        "- 章节源文件按 `id` 命名，发布后不改名：例如 `ch10.md` 显示为第 11 章，",
        "  `ch10b.md` 显示为第 12 章，`ch11.md` 显示为第 13 章。",
        "- lab 文件编号是历史 ID，不等于章节号：例如 `labs/10_ngram.py` 用于第 13 章，",
        "  `labs/17_ffnn_lm.py` 用于第 15 章。",
        "- 学习顺序以 `guide_order` 为准，完整路线见 [`docs/guide.md`](../guide.md)。",
        "",
        "## 章节 → lab",
        "",
        "| 源文件 | 显示章号 | 标题 | 本章 lab |",
        "|---|---|---|---|",
    ]
    for chapter in chapter_items:
        lab_text = (
            "<br>".join(
                f"`{lab}`（{next((item.title for item in lab_items if item.file == lab), '')}）"
                for lab in chapter.labs
            )
            or "—"
        )
        lines.append(f"| `{chapter.file}` | {int(chapter.number)} | {chapter.title} | {lab_text} |")

    lines += [
        "",
        "## lab → 章节",
        "",
        "| lab 文件 | 标题 | 教学顺序 | 首次出现 | 全部出现 |",
        "|---|---|---:|---|---|",
    ]
    for lab in sorted(lab_items, key=lambda item: (item.guide_order or 999, item.file)):
        labels = "<br>".join(
            by_id[chapter_id].label for chapter_id in lab.chapters if chapter_id in by_id
        )
        first = by_id.get(lab.first_chapter)
        first_label = first.label if first else lab.first_chapter
        lines.append(
            f"| `{lab.file}` | {lab.title} | {lab.guide_order or '—'} | {first_label} | {labels} |"
        )
    lines.append("")
    return "\n".join(lines)


def _write_if_changed(path: Path, rendered: str) -> bool:
    current = path.read_text(encoding="utf-8") if path.is_file() else ""
    if current == rendered:
        return False
    path.write_text(rendered, encoding="utf-8", newline="")
    return True


def main() -> None:
    parser = argparse.ArgumentParser(description="生成章节-lab 路由与映射表")
    parser.add_argument("--check", action="store_true", help="只检查是否为最新")
    args = parser.parse_args()

    chapter_items = chapters()
    lab_items = labs(chapter_items)
    rendered_yaml = render_yaml(chapter_items, lab_items)
    rendered_md = render_markdown(chapter_items, lab_items)

    stale = [
        path.relative_to(ROOT).as_posix()
        for path, rendered in ((ROUTE_YAML, rendered_yaml), (ROUTE_MD, rendered_md))
        if not path.is_file() or path.read_text(encoding="utf-8") != rendered
    ]
    if args.check:
        if stale:
            raise SystemExit(
                "以下路由文件不是最新："
                + "、".join(stale)
                + "；请运行: uv run python scripts/generate_lab_route.py"
            )
        print("章节-lab 路由是最新的")
        return

    changed = []
    if _write_if_changed(ROUTE_YAML, rendered_yaml):
        changed.append(ROUTE_YAML.relative_to(ROOT).as_posix())
    if _write_if_changed(ROUTE_MD, rendered_md):
        changed.append(ROUTE_MD.relative_to(ROOT).as_posix())
    print("updated " + ("、".join(changed) if changed else "nothing"))


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError) as exc:
        print(f"错误: {exc}", file=sys.stderr)
        raise SystemExit(1) from exc
