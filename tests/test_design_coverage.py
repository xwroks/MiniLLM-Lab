"""十章代码覆盖守卫：每个实现文件都要在 ch34–ch43 里被点名。"""

from __future__ import annotations

from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CONTENT = ROOT / "docs" / "v2" / "content"
CHAPTERS = [f"ch{n}" for n in range(34, 44)]

GROUPS = {
    "core": "core",
    "llm_lab/model": "llm_lab/model",
    "llm_lab/training": "llm_lab/training",
    "llm_lab/data": "llm_lab/data",
    "llm_lab/inference": "llm_lab/inference",
    "llm_lab/evaluation": "llm_lab/evaluation",
    "llm_lab/readiness": "llm_lab/readiness",
    "llm_lab/runtime": "llm_lab/runtime",
    "llm_lab/api": "llm_lab/api",
    "llm_lab/console": "llm_lab/console",
    "llm_lab/cli.py": "llm_lab/cli.py",
    "pipeline": "pipeline",
}


def test_every_module_is_named_by_the_design_chapters():
    corpus = "\n".join(
        (CONTENT / f"{chapter}.md").read_text(encoding="utf-8") for chapter in CHAPTERS
    )
    missing: list[str] = []
    total = 0
    for prefix in GROUPS.values():
        base = ROOT / prefix
        files = (
            [base]
            if base.is_file()
            else [path for path in base.rglob("*.py") if "__pycache__" not in path.parts]
        )
        for path in files:
            total += 1
            if path.relative_to(ROOT).as_posix() not in corpus and path.name not in corpus:
                missing.append(path.relative_to(ROOT).as_posix())

    assert total >= 100, f"代码文件数量异常: {total}"
    assert missing == [], "以下实现文件没有被十章点名:\n" + "\n".join(missing)
