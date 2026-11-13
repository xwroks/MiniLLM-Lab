"""守住「MiniLLM-Lab设计与实现」十章与代码的对应关系。

检查对象：`docs/v1/content/ch34.md`–`ch43.md` 正文里用反引号标出的仓库路径。
规则：每个路径都要能在仓库里按「完整路径或路径后缀」找到；示意的反例目录
（ch35 说明“不要按文件类型分”时的 `models/` / `utils/` / `config/`）、
`{stage}_xxx` 占位名、以及运行时才生成的临时文件除外。
"""

from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CONTENT = ROOT / "docs" / "v1" / "content"
CHAPTERS = range(34, 44)

ILLUSTRATIVE = {"models/", "utils/", "config/"}
# 运行时产物名：lab 在临时目录里现写现用，不入库（labs/34_data_pipeline.py:91）。
RUNTIME_ARTIFACTS = {"tokens.bin"}
PATH_RE = re.compile(
    r"^[\w.\-/]+/[\w.\-/]*$"
    r"|^[\w.\-]+\.(?:py|md|json|yaml|yml|jsonl|sh|bat|bin|html|css)$"
)
SYMBOL_RE = re.compile(r"`([A-Za-z_][\w.]*)\(\)`")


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
                if ref in ILLUSTRATIVE or ref in RUNTIME_ARTIFACTS or "{" in ref or "}" in ref:
                    continue
                checked += 1
                if not exists(ref):
                    missing.append(f"ch{number}: {ref}")

    assert checked >= 40, f"正文里的路径引用太少（{checked}），检查可能失效"
    assert missing == [], "设计与实现章节引用了不存在的路径:\n" + "\n".join(missing)


def test_design_chapters_reference_existing_symbols():
    """正文里 `name()` 形式的函数/方法必须在代码里真实存在（点号调用除外）。"""

    roots = [ROOT / name for name in ("core", "llm_lab", "pipeline", "labs", "tests")]
    sources = "\n".join(
        path.read_text(encoding="utf-8", errors="replace")
        for root in roots
        for path in root.rglob("*.py")
        if "__pycache__" not in path.parts
    )

    missing: list[str] = []
    checked = 0
    for number in CHAPTERS:
        text = (CONTENT / f"ch{number}.md").read_text(encoding="utf-8")
        prose = re.sub(r"```.*?```", "", text, flags=re.S)
        for symbol in SYMBOL_RE.findall(prose):
            if "." in symbol:  # scheduler.step() / model.state_dict() 这类外部对象方法
                continue
            checked += 1
            pattern = re.compile(rf"(def|class)\s+{re.escape(symbol)}\b|\b{re.escape(symbol)}\s*=")
            if not pattern.search(sources):
                missing.append(f"ch{number}: {symbol}()")

    assert checked >= 10, f"正文里的符号引用太少（{checked}），检查可能失效"
    assert missing == [], "设计与实现章节引用了不存在的符号:\n" + "\n".join(missing)


def test_design_numeric_claims_match_code():
    """档位表、九个子命令、十步门禁这些数字必须与代码一致。"""
    from llm_lab.cli import build_parser
    from llm_lab.runtime.profiles import PROFILE_DEFAULTS, ResourceProfile

    def defaults(name: str) -> tuple[int, int]:
        value = PROFILE_DEFAULTS[ResourceProfile(name)]
        return value.sequence_length_limit, value.auto_tune_max_batch

    assert defaults("minimal") == (256, 4)
    assert defaults("balanced") == (512, 32)
    assert defaults("throughput") == (1024, 128)

    parser = build_parser()
    command = next(action for action in parser._actions if action.dest == "command")
    assert len(command.choices) == 9, "ch36 声称九个命令行子命令"

    check = (ROOT / "scripts" / "check.bat").read_text(encoding="utf-8")
    assert 'set "TOTAL=12"' in check
    assert check.count("echo [STEP") == 12, "ch43 声称门禁十二步"
