"""每个 lab 的「改一改」任务必须真的可执行。

lab 在文件里用 `TASK = ...` 声明练习任务，`scripts/generate_exercises.py`
把它渲染进 `docs/exercises.md`。现有测试只保证「表格 == labs 源」，但没人保证
任务里提到的常量名和数值在脚本里真实存在——改了常量却忘了改任务，读者照着做
会找不到东西。这里逐个核对：

1. 任务里用反引号提到的标识符，必须在该 lab 源码里出现；
2. 形如「把 `X` 从 `V` 改成」的断言，`V` 必须出现在提到 `X` 的那一行里
   （常量定义或调用实参都算）。
"""

from __future__ import annotations

import ast
import re
import sys
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

LABS = ROOT_DIR / "labs"

IDENTIFIER = re.compile(r"^[A-Za-z_][A-Za-z_0-9]*$")
BACKTICKED = re.compile(r"`([^`]+)`")
FROM_TO = re.compile(r"把\s*`?([A-Za-z_][A-Za-z_0-9]*)`?\s*从\s*`([^`]+)`\s*改成")


def _lab_files() -> list[Path]:
    return [
        path for path in sorted(LABS.glob("*.py")) if path.name not in {"__init__.py", "_common.py"}
    ]


def _task_of(path: Path) -> str:
    tree = ast.parse(path.read_text(encoding="utf-8"))
    for node in tree.body:
        if isinstance(node, ast.Assign):
            for target in node.targets:
                if isinstance(target, ast.Name) and target.id == "TASK":
                    return str(ast.literal_eval(node.value))
    raise AssertionError(f"{path.name} 没有声明 TASK")


def test_every_lab_declares_a_task():
    for path in _lab_files():
        assert _task_of(path).strip(), f"{path.name} 的 TASK 是空的"


def test_task_identifiers_exist_in_the_lab_source():
    """任务里提到的每个标识符都要在脚本里真实存在。"""
    for path in _lab_files():
        source = path.read_text(encoding="utf-8")
        task = _task_of(path)
        for token in BACKTICKED.findall(task):
            if not IDENTIFIER.match(token):
                continue  # 数字、列表字面量之类的不是标识符
            assert token in source, f"{path.name} 的任务提到 `{token}`，但脚本里没有这个标识符"


def test_task_claimed_current_values_match_the_source():
    """「把 `X` 从 `V` 改成」里的 V 必须是脚本里 X 的真实取值。"""
    for path in _lab_files():
        source = path.read_text(encoding="utf-8")
        task = _task_of(path)
        for match in FROM_TO.finditer(task):
            name, value = match.group(1), match.group(2)
            lines = [line for line in source.splitlines() if name in line]
            assert lines, f"{path.name} 的任务提到 `{name}`，但脚本里没有这个标识符"
            assert any(value in line for line in lines), (
                f"{path.name} 的任务说 `{name}` 当前是 `{value}`，"
                f"但脚本里提到 `{name}` 的行里没有这个值: {lines[:2]}"
            )


if __name__ == "__main__":
    tests = [
        test_every_lab_declares_a_task,
        test_task_identifiers_exist_in_the_lab_source,
        test_task_claimed_current_values_match_the_source,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} lab task checks")
