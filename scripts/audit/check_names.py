"""旧品牌名残留审计。

改名 ``llm-lab`` → ``MiniLLM-Lab`` 之后，仓库里不应再出现旧品牌名——除了
少数**刻意保留**的位置。本脚本把这些「刻意保留」写成显式白名单，任何新的
旧名出现都会让门禁失败，避免改名半途而废或日后被悄悄写回。

需要保留的两类东西：

1. **低层标识符**（存储键、滚动键、测试夹具名）。改名会清空用户已经积累的
   阅读进度、主题偏好和控制台会话，或让滚动位置测试失败，因此保持原样。
2. **弃用别名**：旧 CLI 命令名 ``LLM-Lab`` 在 1.x 生命周期内仍可用，出现
   位置被逐行列出；这些行之外再出现旧品牌名即视为回归。

Python 包名 ``llm_lab``、环境变量前缀 ``LLM_LAB_*`` 同样保持不变——它们是
机器读的名字，改名会打断 import 与 worker 存活判定，不属于本脚本的检查范围。

用法::

    uv run python scripts/audit/check_names.py
"""

from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]

# 扫描面：只用纯文本，避免把二进制当成品牌串来源。
TEXT_SUFFIXES = frozenset(
    {
        ".bat",
        ".cfg",
        ".css",
        ".html",
        ".htm",
        ".ini",
        ".js",
        ".json",
        ".lock",
        ".md",
        ".ps1",
        ".py",
        ".sh",
        ".svg",
        ".toml",
        ".ts",
        ".tsx",
        ".txt",
        ".yaml",
        ".yml",
    }
)
TEXT_NAMES = frozenset({".editorconfig", ".gitattributes", ".gitignore", "LICENSE", "VERSION"})

# 构建产物、缓存、数据与虚拟环境不参与审计。
SKIP_DIRS = frozenset(
    {
        ".git",
        ".mypy_cache",
        ".pytest_cache",
        ".pytest_tmp",
        ".ruff_cache",
        ".venv",
        "__pycache__",
        "build",
        "checkpoints",
        "data",
        "dist",
        "node_modules",
        "playwright-report",
        "runs",
        "test-results",
    }
)
# 预留：历史档案目录如果重新出现，可在此登记。当前仓库不再保留历史归档。
SKIP_PREFIXES: tuple[str, ...] = ()
# CHANGELOG 的历史条目允许保留旧名称，与 tests/test_docs_consistency.py 保持一致。
# 本脚本自身列出白名单与禁用正则，必然包含旧名，故跳过自己。
SKIP_FILES = frozenset({"CHANGELOG.md", "scripts/audit/check_names.py"})

# 刻意保留的低层标识符；改名会清空用户进度或打断既有测试。
LEGACY_IDENTIFIERS = (
    # 语言偏好的 localStorage 键沿用 llm-lab.* 命名空间（与既有主题键一致），
    # 属于低层机器标识符，不改名；教程/课程与控制台共享该键。
    "llm-lab.lang",
    "llm-lab-build-scroll:",
    "llm-lab-build-scroll",
    "llm-lab-scroll-browser-test",
    "llm-lab-scroll:",
    "llm-lab-scroll",
    "llm-lab-v1-progress",
    "llm-lab.event-cursor",
    "llm-lab.session-token",
    "llm-lab.theme",
)
_PLACEHOLDER = "<legacy-identifier>"

# 旧命令名作为弃用别名保留时的合法出现点：文件 -> 整行内容。
ALLOWED_BRAND_LINES = (
    ("llm_lab/cli.py", 'LEGACY_PROGRAM_NAMES = frozenset({"LLM-Lab"})'),
    (
        "llm_lab/cli.py",
        '"提示：命令 LLM-Lab 已更名为 MiniLLM-Lab，旧名将在后续版本移除，请改用 MiniLLM-Lab。",',
    ),
    ("pyproject.toml", 'LLM-Lab = "llm_lab.cli:main"'),
    (
        "scripts/audit/check_commands.py",
        "# 命令名：新名 MiniLLM-Lab 是主入口，旧名 LLM-Lab 作为弃用别名仍然接受。",
    ),
    ("scripts/audit/check_commands.py", 'CLI_PROGRAM = r"(?:MiniLLM-Lab|LLM-Lab)"'),
    (
        "scripts/windows/_common.bat",
        'if not defined LLMLAB_EXE if exist "%PROJECT_ROOT%\\.venv\\Scripts\\LLM-Lab.exe" '
        'set "LLMLAB_EXE=%PROJECT_ROOT%\\.venv\\Scripts\\LLM-Lab.exe"',
    ),
    (
        "scripts/_posix_common.sh",
        "if [[ -x $root/.venv/bin/LLM-Lab ]]; then",
    ),
    (
        "scripts/_posix_common.sh",
        "printf '%s\\n' \"$root/.venv/bin/LLM-Lab\"",
    ),
    # 门禁自身的测试要故意构造旧名样本，否则无法证明门禁有效。
    (
        "tests/scripts/test_name_audit.py",
        '(tmp_path / "README.md").write_text("# 旧名 LLM-Lab 被写回来了\\n", encoding="utf-8")',
    ),
    ("tests/scripts/test_name_audit.py", 'target.write_text("LLM-Lab\\n", encoding="utf-8")'),
)

# 真正要拦的旧品牌写法；前置断言排除新名字自身。
FORBIDDEN = (
    ("旧品牌 LLM-Lab", re.compile(r"(?<!Mini)LLM-Lab")),
    ("旧品牌 llm-lab", re.compile(r"(?<!mini)llm-lab")),
    ("旧品牌 LLM Lab", re.compile(r"LLM Lab")),
)


def iter_text_files(root: Path):
    """遍历仓库内的纯文本文件（跳过构建产物、缓存与历史档案）。"""
    for path in sorted(root.rglob("*")):
        if not path.is_file():
            continue
        parts = path.relative_to(root).parts
        if any(part in SKIP_DIRS or part.endswith(("-egg-info", ".egg-info")) for part in parts):
            continue
        relative = path.relative_to(root).as_posix()
        if relative in SKIP_FILES or relative.startswith(SKIP_PREFIXES):
            continue
        if path.suffix.lower() not in TEXT_SUFFIXES and path.name not in TEXT_NAMES:
            continue
        yield relative, path


def _drop_legacy_identifiers(text: str) -> str:
    """把刻意保留的低层标识符替换掉，长串优先，避免互相包含时漏替换。"""
    for identifier in sorted(LEGACY_IDENTIFIERS, key=len, reverse=True):
        text = text.replace(identifier, _PLACEHOLDER)
    return text


def find_problems(root: Path = ROOT) -> tuple[list[str], dict[str, int]]:
    """返回每个文件里的旧品牌名残留与统计信息。"""
    allowed = {(relative, line): relative for relative, line in ALLOWED_BRAND_LINES}
    seen_allowed: set[tuple[str, str]] = set()
    problems: list[str] = []
    stats = {"files": 0, "lines": 0}

    for relative, path in iter_text_files(root):
        text = path.read_text(encoding="utf-8", errors="replace")
        stats["files"] += 1
        lines = text.splitlines()
        stats["lines"] += len(lines)
        for number, raw in enumerate(lines, 1):
            stripped = raw.strip()
            if (relative, stripped) in allowed:
                seen_allowed.add((relative, stripped))
                continue
            cleaned = _drop_legacy_identifiers(raw)
            for label, pattern in FORBIDDEN:
                if pattern.search(cleaned):
                    problems.append(f"{relative}:{number}: {label} -> {stripped[:120]}")
                    break

    # 白名单过期说明兼容代码被删，留下空壳条目会让人误以为还有保护。
    if root.resolve() == ROOT.resolve():
        for entry in sorted(set(allowed) - seen_allowed):
            relative, line = entry
            problems.append(f"白名单已失效: {relative}: {line[:120]}")

    return problems, stats


def main() -> int:
    problems, stats = find_problems()
    print(f"files: {stats['files']}")
    print(f"lines: {stats['lines']}")
    print(f"problems: {len(problems)}")
    for problem in problems:
        print(" ", problem)
    return 1 if problems else 0


if __name__ == "__main__":
    raise SystemExit(main())
