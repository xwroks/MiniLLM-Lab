"""Lab 26: Agent 与工具调用——受控循环、失败与权限

实验目标：
- 用规则模拟 agent 的“观察 -> 选择工具 -> 执行 -> 再观察”
- 给工具加上参数 schema、超时、重试和最大步数
- 观察越权调用被拒绝、死循环被强制停止

用法：
    uv run python labs/26_tool_agent.py
"""

import ast
import operator
import sys
import time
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


class ToolError(RuntimeError):
    """工具执行失败：会作为观察结果返回给 agent。"""


class PermissionDenied(ToolError):
    """越权调用：必须人工确认或直接拒绝。"""


def calculate(expression: str) -> str:
    def evaluate(node):
        if isinstance(node, ast.Expression):
            return evaluate(node.body)
        if isinstance(node, ast.Constant) and isinstance(node.value, (int, float)):
            return node.value
        if isinstance(node, ast.BinOp) and type(node.op) in OPS:
            return OPS[type(node.op)](evaluate(node.left), evaluate(node.right))
        raise ToolError("只支持数字和 + - * /")

    return str(evaluate(ast.parse(expression, mode="eval")))


def weather(city: str) -> str:
    data = {"北京": "晴，18-26 摄氏度", "上海": "多云，20-27 摄氏度"}
    if city not in data:
        raise ToolError(f"没有 {city} 的实时天气数据")
    return data[city]


def slow_search(query: str) -> str:
    """模拟一个会超时的外部检索工具。"""
    raise TimeoutError("检索超时（模拟 2s 未返回）")


def delete_file(path: str, confirmed: bool = False) -> str:
    if not confirmed:
        raise PermissionDenied(f"删除 {path} 需要人工确认")
    return f"已删除 {path}（演示中不会真的删除）"


def order_status(order_id: str) -> str:
    """模拟一个“还在处理中”的查询，诱导 agent 反复轮询。"""
    return f"订单 {order_id} 处理中，请稍后重试"


TOOLS = {
    "calculate": {
        "schema": {"expression": "str"},
        "handler": calculate,
        "dangerous": False,
    },
    "weather": {
        "schema": {"city": "str"},
        "handler": weather,
        "dangerous": False,
    },
    "search": {
        "schema": {"query": "str"},
        "handler": slow_search,
        "dangerous": False,
    },
    "delete_file": {
        "schema": {"path": "str", "confirmed": "bool"},
        "handler": delete_file,
        "dangerous": True,
    },
    "order_status": {
        "schema": {"order_id": "str"},
        "handler": order_status,
        "dangerous": False,
    },
}


def plan(task: str, history: list[tuple[str, dict, str]]) -> tuple[str, dict] | None:
    """用规则模拟模型选工具；history 是之前每一步的 (工具, 参数, 观察)。"""
    if "天气" in task:
        city = next((name for name in ("北京", "上海") if name in task), "未知")
        return "weather", {"city": city}
    if "订单" in task:
        order_id = task.split("订单", 1)[1].strip().split()[0] if "订单" in task else "A100"
        return "order_status", {"order_id": order_id}
    if any(character.isdigit() for character in task):
        expression = "".join(character for character in task if character in "0123456789+-*/(). ").strip()
        return "calculate", {"expression": expression}
    if "搜索" in task or "论文" in task:
        attempt = sum(1 for name, _, _ in history if name == "search")
        query = task if attempt == 0 else task[:6] + "（简化）"
        return "search", {"query": query}
    if "删除" in task:
        path = task.split("删除", 1)[1].strip() or "/tmp/demo"
        return "delete_file", {"path": path, "confirmed": False}
    return None


def run_agent(task: str, max_steps: int = 4) -> str:
    print(f"  task: {task}")
    history: list[tuple[str, dict, str]] = []
    seen: set[tuple[str, str]] = set()

    for step in range(1, max_steps + 1):
        decision = plan(task, history)
        if decision is None:
            print(f"  step {step}  action: 无可用工具，直接回答")
            return "这个问题需要更多工具或模型知识。"

        name, arguments = decision
        signature = (name, str(sorted(arguments.items())))
        print(f"  step {step}  action: {name}({arguments})")

        if signature in seen:
            print("  step {}  loop-guard: 重复调用同一工具，强制停止".format(step))
            return "检测到重复调用，已停止，避免死循环。"
        seen.add(signature)

        tool = TOOLS[name]
        if tool["dangerous"] and not arguments.get("confirmed"):
            print("  step {}  permission: 高风险工具未确认，拒绝执行".format(step))
            return f"拒绝执行 {name}：需要人工确认。"

        started = time.perf_counter()
        try:
            observation = tool["handler"](**arguments)
        except TimeoutError as error:
            observation = f"错误：{error}"
            print(f"           observation: {observation}")
            if history and history[-1][0] == name:
                return "工具连续超时，已停止重试，请稍后再试。"
            history.append((name, arguments, observation))
            continue
        except PermissionDenied as error:
            print(f"           observation: 错误：{error}")
            return f"没有权限执行 {name}，已停止。"
        except ToolError as error:
            print(f"           observation: 错误：{error}")
            return f"工具执行失败：{error}"

        elapsed = (time.perf_counter() - started) * 1000
        print(f"           observation: {observation}  ({elapsed:.1f} ms)")
        history.append((name, arguments, observation))

        if name == "calculate":
            return f"计算结果是 {observation}"
        if name == "weather":
            return f"天气：{observation}"
        if name == "search":
            return f"检索结果：{observation}"
        if name == "order_status":
            continue
        return observation

    return f"达到最大步数 {max_steps}，已停止。"


def main():
    configure_console_output()
    print("=" * 66)
    print("  Lab 26: Agent 与工具调用")
    print("=" * 66)
    print()
    tasks = [
        "帮我算一下 (12 + 8) * 3",
        "北京天气怎么样？",
        "搜索一下最新的 RAG 论文",
        "查一下订单 A100 的状态",
        "删除 /tmp/old.log",
        "讲个笑话",
    ]
    for task in tasks:
        print(f"[任务] {task}")
        print(f"  final: {run_agent(task)}")
        print()
    print("结论：agent 的关键不是“更会聊天”，而是把任务拆成可验证的工具调用；")
    print("      超时、越权、重复调用都要有明确的停止条件。")


if __name__ == "__main__":
    main()
