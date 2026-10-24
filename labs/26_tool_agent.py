"""Lab 26: Agent 与工具调用——让模型先决定“调用什么”

实验目标：
- 用规则模拟 agent 的“观察 -> 选择工具 -> 执行 -> 再观察”
- 区分计算器工具和固定知识工具
- 观察工具返回结果如何进入最终回答

用法：
    uv run python labs/26_tool_agent.py
"""

import ast
import operator
import sys
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

from core.output import configure_console_output


OPS = {
    ast.Add: operator.add,
    ast.Sub: operator.sub,
    ast.Mult: operator.mul,
    ast.Div: operator.truediv,
}


def calculate(expression: str) -> str:
    def evaluate(node):
        if isinstance(node, ast.Expression):
            return evaluate(node.body)
        if isinstance(node, ast.Constant) and isinstance(node.value, (int, float)):
            return node.value
        if isinstance(node, ast.BinOp) and type(node.op) in OPS:
            return OPS[type(node.op)](evaluate(node.left), evaluate(node.right))
        raise ValueError("只支持数字和 + - * /")

    return str(evaluate(ast.parse(expression, mode="eval")))


def weather(city: str) -> str:
    data = {"北京": "晴，18-26 摄氏度", "上海": "多云，20-27 摄氏度"}
    return data.get(city, f"没有 {city} 的实时天气数据")


def run_agent(task: str) -> str:
    print(f"  task: {task}")
    if "天气" in task:
        city = next((name for name in ("北京", "上海") if name in task), "未知")
        result = weather(city)
        print(f"  action: weather({city})")
        print(f"  observation: {result}")
        return f"{city}天气：{result}"
    if any(character.isdigit() for character in task):
        expression = "".join(character for character in task if character in "0123456789+-*/(). ").strip()
        result = calculate(expression)
        print(f"  action: calculate({expression.strip()})")
        print(f"  observation: {result}")
        return f"计算结果是 {result}"
    print("  action: 无可用工具，直接回答")
    return "这个问题需要更多工具或模型知识。"


def main():
    configure_console_output()
    print("=" * 62)
    print("  Lab 26: Agent 与工具调用")
    print("=" * 62)
    print()
    for task in ["帮我算一下 (12 + 8) * 3", "北京天气怎么样？", "讲个笑话"]:
        print(f"[任务] {task}")
        answer = run_agent(task)
        print(f"  final: {answer}")
        print()
    print("结论：agent 的关键不是“更会聊天”，而是把任务拆成可验证的工具调用；")
    print("      工具失败时要能观察错误并重试，而不是假装成功。")


if __name__ == "__main__":
    main()
