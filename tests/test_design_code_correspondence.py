"""守住「LLM-Lab设计与实现」十章与代码的对应关系。

检查对象：`docs/v1/content/ch34.md`–`ch43.md` 正文里用反引号标出的仓库路径。
规则：每个路径都要能在仓库里按「完整路径或路径后缀」找到；示意的反例目录
（ch35 说明“不要按文件类型分”时的 `models/` / `utils/` / `config/`）与
`{stage}_xxx` 占位名除外。
"""

from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CONTENT = ROOT / "docs" / "v1" / "content"
CHAPTERS = range(34, 44)

ILLUSTRATIVE = {"models/", "utils/", "config/"}
PATH_RE = re.compile(
    r"^[\w.\-/]+/[\w.\-/]*$"
    r"|^[\w.\-]+\.(?:py|md|json|yaml|yml|jsonl|sh|bat|bin|html|css)$"
)


def _repo_paths() -> list[str]:
    return [
        path.relative_to(ROOT).as_posix()
        for path in ROOT.rglob("*")
        if ".git" not in path.parts and "__pycache__" not in path.parts
    ]


def test_design_chapters_reference_existing_paths():
    repo_paths = _repo_paths()

    def exists(ref: str) -> bool:
        ref = ref.strip().lstrip("./").rstrip("/")
        return any(path.rstrip("/") == ref or path.endswith("/" + ref) for path in repo_paths)

    missing: list[str] = []
    checked = 0
    for number in CHAPTERS:
        text = (CONTENT / f"ch{number}.md").read_text(encoding="utf-8")
        prose = re.sub(r"```.*?```", "", text, flags=re.S)
        for line in prose.splitlines():
            for ref in re.findall(r"`([^`\n]+)`", line):
                ref = ref.strip()
                if not PATH_RE.match(ref) or ref.startswith("http"):
                    continue
                if ref in ILLUSTRATIVE or "{" in ref or "}" in ref:
                    continue
                checked += 1
                if not exists(ref):
                    missing.append(f"ch{number}: {ref}")

    assert checked >= 40, f"正文里的路径引用太少（{checked}），检查可能失效"
    assert missing == [], "设计与实现章节引用了不存在的路径:\n" + "\n".join(missing)
