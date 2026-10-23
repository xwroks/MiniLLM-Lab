"""文档一致性测试：防止教程里的命令、链接、实验索引随代码演进漂移。"""
from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"


def read(path: Path) -> str:
    return path.read_text(encoding="utf-8")


def user_docs() -> list[Path]:
    files = [ROOT / "README.md"]
    for path in DOCS.rglob("*.md"):
        if "dev" in path.parts:
            continue
        files.append(path)
    return files


def test_tutorial_python_commands_exist():
    text = read(DOCS / "ai-tutorial.md")
    references = re.findall(r"uv run python ((?:labs|experiments)/[A-Za-z0-9_]+\.py)", text)
    assert references, "教程里应至少引用一个可运行实验"
    missing = sorted({ref for ref in references if not (ROOT / ref).is_file()})
    assert missing == [], f"教程引用了不存在的脚本: {missing}"


def test_every_lab_is_covered_by_smoke_test():
    labs = {path.name for path in (ROOT / "labs").glob("*.py")} - {"__init__.py"}
    smoke = read(ROOT / "tests" / "test_tutorial_scripts.py")
    missing = sorted(name for name in labs if f"labs/{name}" not in smoke)
    assert missing == [], f"以下实验没有纳入 GBK 冒烟测试: {missing}"


def test_markdown_links_resolve():
    problems: list[str] = []
    for path in user_docs():
        text = read(path)
        for match in re.finditer(r"\]\(([^)\s]+\.md)(?:#[^)]*)?\)", text):
            target = match.group(1)
            if target.startswith(("http://", "https://")):
                continue
            if not (path.parent / target).exists():
                problems.append(f"{path.relative_to(ROOT)} -> {target}")
    assert problems == [], "失效的 Markdown 链接:\n" + "\n".join(problems)


def test_no_stale_documentation_patterns():
    stale = [
        "setup.ps1",
        "LLM-Lab train --stage",
        "llm_lab/training/dpo",
        "175+ 用例",
    ]
    hits: list[str] = []
    for path in user_docs():
        if path.name == "CHANGELOG.md":
            continue  # 历史条目允许保留旧名称
        text = read(path)
        for pattern in stale:
            if pattern in text:
                hits.append(f"{path.relative_to(ROOT)}: {pattern}")
    assert hits == [], "文档中仍有旧口径:\n" + "\n".join(hits)


def test_tutorial_code_fences_are_balanced():
    text = read(DOCS / "ai-tutorial.md")
    assert text.count("```") % 2 == 0


def test_tutorial_assets_exist():
    assert (DOCS / "exercises.md").is_file()
    assert (DOCS / "diagrams" / "transformer-overview.svg").is_file()
    assert (DOCS / "tutorial" / "demos" / "softmax.html").is_file()
