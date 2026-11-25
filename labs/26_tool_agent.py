"""Lab 26: Agent 与工具调用——受控循环、schema、失败与权限

实验目标：
- 用规则模拟 agent 的“观察 -> 选择工具 -> 执行 -> 再观察”
- 在执行前用 schema 校验 required / type / enum
- 把算术错误、语法错误和超时转成结构化观察，并展示何时停止
- 观察越权调用被拒绝、死循环被强制停止、订单终态让循环自然结束

边界说明：本实验的“规划器”是规则匹配，不是模型 function calling；
schema 校验器也是手写的小型实现。它演示执行层契约，不代表生产 agent 的
工具选择能力。

用法：
    uv run python labs/26_tool_agent.py
"""

import ast
import json
import operator
import time

from _common import configure_console_output

OPS = {
    ast.Add: operator.add,
    ast.Sub: operator.sub,
    ast.Mult: operator.mul,
    ast.Div: operator.truediv,
}


class ToolError(RuntimeError):
    """工具执行失败：会作为观察结果返回给 agent。"""

    def __init__(self, message: str, *, kind: str = "tool_error", retryable: bool = False):
        super().__init__(message)
        self.kind = kind
        self.retryable = retryable

    def observation(self) -> str:
        return json.dumps(
            {"ok": False, "error": str(self), "kind": self.kind, "retryable": self.retryable},
            ensure_ascii=False,
        )


class PermissionDenied(ToolError):
    """越权调用：必须人工确认或直接拒绝。"""

    def __init__(self, message: str):
        super().__init__(message, kind="permission_denied", retryable=False)


def calculate(expression: str) -> str:
    def evaluate(node):
        if isinstance(node, ast.Expression):
            return evaluate(node.body)
        if isinstance(node, ast.Constant) and isinstance(node.value, (int, float)):
            return node.value
        if isinstance(node, ast.BinOp) and type(node.op) in OPS:
            return OPS[type(node.op)](evaluate(node.left), evaluate(node.right))
        raise ToolError("只支持数字和 + - * /", kind="invalid_expression")

    try:
        tree = ast.parse(expression, mode="eval")
    except SyntaxError:
        raise ToolError(f"表达式语法错误: {expression}", kind="syntax_error") from None
    try:
        return str(evaluate(tree))
    except ZeroDivisionError:
        raise ToolError("除以零", kind="arithmetic_error") from None
    except RecursionError:
        raise ToolError("表达式嵌套过深", kind="invalid_expression") from None


def weather(city: str) -> str:
    data = {"北京": "晴，18-26 摄氏度", "上海": "多云，20-27 摄氏度"}
    if city not in data:
        raise ToolError(f"没有 {city} 的实时天气数据", kind="not_found")
    return data[city]


def slow_search(query: str) -> str:
    """模拟一个会超时的外部检索工具。"""
    raise TimeoutError("检索超时（模拟 2s 未返回）")


def delete_file(path: str, confirmed: bool = False) -> str:
    if not confirmed:
        raise PermissionDenied(f"删除 {path} 需要人工确认")
    return f"已删除 {path}（演示中不会真的删除）"


ORDER_STATES = {"A100": "处理中", "A101": "已完成并签收"}


def order_status(order_id: str) -> str:
    """合成订单：A100 永远处理中（触发 loop-guard），A101 直接给终态。"""
    state = ORDER_STATES.get(order_id)
    if state is None:
        raise ToolError(f"订单 {order_id} 不存在", kind="not_found")
    return f"订单 {order_id} {state}"


TOOLS = {
    "calculate": {
        "schema": {
            "required": ["expression"],
            "properties": {"expression": {"type": "string"}},
        },
        "handler": calculate,
        "dangerous": False,
    },
    "weather": {
        "schema": {
            "required": ["city"],
            "properties": {"city": {"type": "string", "enum": ["北京", "上海"]}},
        },
        "handler": weather,
        "dangerous": False,
    },
    "search": {
        "schema": {
            "required": ["query"],
            "properties": {"query": {"type": "string"}},
        },
        "handler": slow_search,
        "dangerous": False,
    },
    "delete_file": {
        "schema": {
            "required": ["path", "confirmed"],
            "properties": {
                "path": {"type": "string"},
                "confirmed": {"type": "boolean"},
            },
        },
        "handler": delete_file,
        "dangerous": True,
    },
    "order_status": {
        "schema": {
            "required": ["order_id"],
            "properties": {"order_id": {"type": "string", "enum": ["A100", "A101"]}},
        },
        "handler": order_status,
        "dangerous": False,
    },
}

TYPE_CHECKS = {
    "string": lambda value: isinstance(value, str),
    "boolean": lambda value: isinstance(value, bool),
    "integer": lambda value: isinstance(value, int) and not isinstance(value, bool),
    "number": lambda value: isinstance(value, (int, float)) and not isinstance(value, bool),
}


def validate_arguments(name: str, arguments: dict) -> list[str]:
    """执行前的 schema 校验：required / type / enum（以及未知参数）。"""
    tool = TOOLS.get(name)
    if tool is None:
        return [f"未知工具 {name}"]
    schema = tool["schema"]
    errors: list[str] = []

    for key in schema["required"]:
        if key not in arguments:
            errors.append(f"缺少必填参数 {key}")
    for key, value in arguments.items():
        spec = schema["properties"].get(key)
        if spec is None:
            errors.append(f"未知参数 {key}")
            continue
        check = TYPE_CHECKS.get(spec["type"])
        if check is not None and not check(value):
            errors.append(f"参数 {key} 类型应为 {spec['type']}，实际是 {type(value).__name__}")
        if "enum" in spec and value not in spec["enum"]:
            errors.append(f"参数 {key}={value!r} 不在枚举 {spec['enum']} 内")
    return errors


def plan(task: str, history: list[tuple[str, dict, str]]) -> tuple[str, dict] | None:
    """用规则模拟模型选工具；history 是之前每一步的 (工具, 参数, 观察)。"""
    if "天气" in task:
        city = next((name for name in ("北京", "上海") if name in task), "未知")
        return "weather", {"city": city}
    if "订单" in task:
        order_id = task.split("订单", 1)[1].strip().split()[0] if "订单" in task else "A100"
        return "order_status", {"order_id": order_id}
    if any(character.isdigit() for character in task):
        expression = "".join(
            character for character in task if character in "0123456789+-*/(). "
        ).strip()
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
            print(f"  step {step}  loop-guard: 重复调用同一工具，强制停止")
            return "检测到重复调用，已停止，避免死循环。"

        # schema 校验发生在执行之前：缺参、类型不对、枚举不合法都不会进 handler。
        errors = validate_arguments(name, arguments)
        if errors:
            observation = json.dumps(
                {"ok": False, "error": "参数校验失败", "details": errors, "retryable": False},
                ensure_ascii=False,
            )
            print(f"           observation: {observation}")
            history.append((name, arguments, observation))
            seen.add(signature)
            continue
        seen.add(signature)

        tool = TOOLS[name]
        if tool["dangerous"] and not arguments.get("confirmed"):
            print(f"  step {step}  permission: 高风险工具未确认，拒绝执行")
            return f"拒绝执行 {name}：需要人工确认。"

        started = time.perf_counter()
        try:
            observation = tool["handler"](**arguments)
        except TimeoutError as error:
            observation = json.dumps(
                {"ok": False, "error": str(error), "kind": "timeout", "retryable": True},
                ensure_ascii=False,
            )
            print(f"           observation: {observation}")
            if history and history[-1][0] == name:
                return "工具连续超时，已停止重试，请稍后再试。"
            history.append((name, arguments, observation))
            continue
        except PermissionDenied as error:
            print(f"           observation: {error.observation()}")
            return f"没有权限执行 {name}，已停止。"
        except ToolError as error:
            print(f"           observation: {error.observation()}")
            history.append((name, arguments, error.observation()))
            # 参数/算术错误是可恢复观察，允许下一轮重新决策；
            # 如果计划不变，下一次循环会被 loop-guard 截住。
            continue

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
            if "已完成" in observation or "已取消" in observation:
                return f"订单状态：{observation}"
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
        "深圳天气怎么样？",
        "帮我算一下 (12 + * 3)",
        "帮我算一下 8 / 0",
        "搜索一下最新的 RAG 论文",
        "查一下订单 A100 的状态",
        "查一下订单 A101 的状态",
        "删除 /tmp/old.log",
        "讲个笑话",
    ]
    for task in tasks:
        print(f"[任务] {task}")
        print(f"  final: {run_agent(task)}")
        print()
    print("结论：agent 的关键不是“更会聊天”，而是把任务拆成可验证的工具调用；")
    print("      schema 校验、超时、越权、重复调用和终态都要有明确的停止条件。")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `max_steps` 从 `4` 改成 `1`，或把 `order_status` 的终态分支改回“永远处理中”"""
EXPECT = """观察提前停止、schema 拒绝与终态结束的差异"""
