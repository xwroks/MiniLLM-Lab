"""仓库内命令审计。

检查文档里出现的 ``uv run ...`` 命令是否指向真实存在的脚本、模块或 CLI 子命令。

用法::

    uv run python scripts\\audit\\check_commands.py
"""

from __future__ import annotations

import importlib.util
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))

# 命令名：新名 MiniLLM-Lab 是主入口，旧名 LLM-Lab 作为弃用别名仍然接受。
CLI_PROGRAM = r"(?:MiniLLM-Lab|LLM-Lab)"
COMMAND_RE = re.compile(
    rf"^\s*(?:\$ )?(uv run(?: --no-sync)? (?:python|{CLI_PROGRAM})\b[^\n`]*)", re.M
)
PY_SCRIPT_RE = re.compile(r"uv run(?: --no-sync)? python\s+([^\s`]+\.py)")
PY_MODULE_RE = re.compile(r"uv run(?: --no-sync)? python\s+-m\s+([A-Za-z_][\w.]*)")
CLI_RE = re.compile(rf"uv run(?: --no-sync)? {CLI_PROGRAM}\s+([a-z][\w-]*)")
PLACEHOLDERS = ("<", ">", "your_", "path/to", "...", "xxx", "checkpoint.pt")


def known_cli_subcommands() -> set[str]:
    """从真正的 CLI 解析器读取子命令，避免这里写死一份清单。"""
    from llm_lab import cli

    parser = cli.build_parser()
    return set(parser._subparsers._group_actions[0].choices)  # type: ignore[attr-defined]


def skip(token: str) -> bool:
    lowered = token.lower()
    return any(marker in lowered for marker in PLACEHOLDERS)


def check_module(name: str) -> bool:
    try:
        return importlib.util.find_spec(name) is not None
    except (ImportError, ModuleNotFoundError, ValueError):
        return False


def find_problems() -> tuple[list[str], dict[str, int]]:
    """返回所有问题与统计信息。"""
    files = sorted(
        path
        for path in ROOT.glob("docs/**/*.md")
        # 历史归档与代理计划记录的是当时的命令，不参与现行命令审计。
        if "/dev/" not in path.as_posix().replace("\\", "/")
        and "/superpowers/plans/" not in path.as_posix().replace("\\", "/")
    ) + [ROOT / "README.md", ROOT / "README.en.md"]
    subcommands = known_cli_subcommands()
    problems: list[str] = []
    commands = 0
    for path in files:
        text = path.read_text(encoding="utf-8", errors="replace")
        try:
            rel = path.relative_to(ROOT)
        except ValueError:
            rel = path
        for match in COMMAND_RE.finditer(text):
            raw = match.group(1).strip()
            commands += 1
            script = PY_SCRIPT_RE.search(raw)
            module = PY_MODULE_RE.search(raw)
            cli = CLI_RE.search(raw)
            if script:
                token = script.group(1)
                if not skip(token) and not (ROOT / token).exists():
                    problems.append(f"{rel}: script missing -> {token}")
            elif module:
                token = module.group(1)
                if not skip(token) and not check_module(token):
                    problems.append(f"{rel}: module missing -> {token}")
            elif cli:
                token = cli.group(1)
                if token not in subcommands:
                    problems.append(f"{rel}: unknown MiniLLM-Lab subcommand -> {token}")
    return problems, {"files": len(files), "commands": commands}


def main() -> int:
    problems, stats = find_problems()
    print(f"files: {stats['files']}")
    print(f"commands: {stats['commands']}")
    print(f"problems: {len(problems)}")
    for problem in problems:
        print(" ", problem)
    return 1 if problems else 0


if __name__ == "__main__":
    raise SystemExit(main())
