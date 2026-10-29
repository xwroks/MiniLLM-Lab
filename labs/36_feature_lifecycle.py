"""
Lab 36: 从设计到发布

实验目标：
- 先写规格（约束、验收标准），再写实现——顺序反了就会边写边改需求
- 实现一个「带重试上限」的任务执行器，并区分可重试错误与致命错误
- 用一组测试当门禁：全过才返回 0，有失败返回 1
- 模拟一次发布：版本号递增、变更条目、打标签字符串

用法：
    uv run python labs/36_feature_lifecycle.py
"""

from dataclasses import dataclass

from _common import banner, check, configure_console_output, expect, key_points, next_step

# ============================================
# 1. 规格（先写，且可被测试引用）
# ============================================
SPEC = {
    "feature": "任务失败重试",
    "max_retries": 2,
    "retryable": {"timeout", "flaky"},
    "fatal": {"invalid_input", "permission"},
    "acceptance": [
        "可重试错误最多重试 max_retries 次",
        "致命错误不重试",
        "重试耗尽后抛出最后一次错误",
        "门禁在任一测试失败时返回 1",
    ],
}


class RetryableError(RuntimeError):
    """可以重试的错误（超时、偶发失败）。"""


class FatalError(RuntimeError):
    """不该重试的错误（输入非法、权限不足）。"""


@dataclass
class Attempt:
    number: int
    error: str | None


# ============================================
# 2. 实现
# ============================================
def run_with_retries(task, max_retries: int = SPEC["max_retries"]) -> tuple[str, list[Attempt]]:
    """执行任务；可重试错误最多重试 max_retries 次，致命错误立即抛出。"""
    attempts: list[Attempt] = []
    for index in range(max_retries + 1):
        try:
            result = task(index)
            attempts.append(Attempt(index + 1, None))
            return result, attempts
        except FatalError as error:
            attempts.append(Attempt(index + 1, f"fatal: {error}"))
            raise
        except RetryableError as error:
            attempts.append(Attempt(index + 1, f"retryable: {error}"))
            if index == max_retries:
                raise
    raise AssertionError("unreachable")


# ============================================
# 3. 测试（当门禁用）
# ============================================
def test_flaky_task_succeeds_on_third_attempt() -> None:
    calls = {"count": 0}

    def flaky(_attempt: int) -> str:
        calls["count"] += 1
        if calls["count"] < 3:
            raise RetryableError("timeout")
        return "ok"

    result, attempts = run_with_retries(flaky)
    assert result == "ok"
    assert len(attempts) == 3, f"应当尝试 3 次，实际 {len(attempts)}"


def test_retries_exhausted_raises() -> None:
    def always_fail(_attempt: int) -> str:
        raise RetryableError("flaky")

    raised = False
    try:
        run_with_retries(always_fail)
    except RetryableError:
        raised = True
    assert raised, "重试耗尽后应当抛出"


def test_fatal_error_is_not_retried() -> None:
    calls = {"count": 0}

    def broken(_attempt: int) -> str:
        calls["count"] += 1
        raise FatalError("invalid_input")

    raised = False
    try:
        run_with_retries(broken)
    except FatalError:
        raised = True
    assert raised, "致命错误应当直接抛出"
    assert calls["count"] == 1, f"致命错误不应重试，实际调用 {calls['count']} 次"


TESTS = [
    ("flaky 第三次成功", test_flaky_task_succeeds_on_third_attempt),
    ("重试耗尽抛错", test_retries_exhausted_raises),
    ("致命错误不重试", test_fatal_error_is_not_retried),
]


# ============================================
# 4. 门禁与发布
# ============================================
def run_gate(tests) -> tuple[int, list[tuple[str, bool, str]]]:
    """跑一组测试；全过返回 0，有失败返回 1。"""
    results = []
    for name, fn in tests:
        try:
            fn()
            results.append((name, True, ""))
        except AssertionError as error:
            results.append((name, False, str(error) or "断言失败"))
    exit_code = 0 if all(passed for _, passed, _ in results) else 1
    return exit_code, results


def bump_version(version: str) -> str:
    major, minor, patch = (int(part) for part in version.split("."))
    return f"{major}.{minor}.{patch + 1}"


def release_entry(version: str, note: str) -> str:
    return f"v{version}: {note}"


def main():
    configure_console_output()
    banner("Lab 36: 从设计到发布")
    print("一个功能不是「写完代码」就结束了。它要经过：规格 → 计划 → 实现 → 测试 → 门禁 → 发布。")
    print("这个实验用一个最小的「失败重试」功能把六步走一遍。")
    print()

    # [1] 规格
    print("[1] 规格：先把约束和验收标准写下来")
    print(f"  功能: {SPEC['feature']}")
    print(f"  可重试: {sorted(SPEC['retryable'])}")
    print(f"  致命  : {sorted(SPEC['fatal'])}")
    print(f"  上限  : {SPEC['max_retries']} 次")
    print("  验收标准:")
    for item in SPEC["acceptance"]:
        print(f"    - {item}")
    check(len(SPEC["acceptance"]) == 4, "规格里写清了四条验收标准")
    print()

    # [2] 计划
    print("[2] 计划：把规格拆成可验收的任务")
    plan = [
        "T1 定义错误类型（可重试 / 致命）",
        "T2 实现重试循环",
        "T3 写三条测试覆盖成功 / 耗尽 / 致命",
        "T4 接入门禁（退出码）",
        "T5 发布：版本 + 条目 + 标签",
    ]
    for item in plan:
        print(f"  {item}")
    check(len(plan) == 5, "计划拆成五个可验收任务")
    print()

    # [3] 门禁
    print("[3] 门禁：跑测试，把结果变成退出码")
    exit_code, results = run_gate(TESTS)
    for name, passed, message in results:
        print(f"  {'PASS' if passed else 'FAIL'}  {name}" + (f"  —— {message}" if message else ""))
    print(f"  退出码: {exit_code}")
    check(exit_code == 0, "三条测试全部通过，门禁放行")
    print()

    # [4] 反例：按旧规格写的测试会被门禁拦截
    print("[4] 反例：写一条按旧规格的测试（以为致命错误也会重试）")

    def test_outdated_spec_retries_fatal() -> None:
        calls = {"count": 0}

        def broken(_attempt: int) -> str:
            calls["count"] += 1
            raise FatalError("invalid_input")

        try:
            run_with_retries(broken)
        except FatalError:
            pass
        assert calls["count"] > 1, "旧规格认为致命错误也会重试"

    broken_exit, broken_results = run_gate(
        [*TESTS, ("旧规格：致命也重试", test_outdated_spec_retries_fatal)]
    )
    for name, passed, message in broken_results:
        print(f"  {'PASS' if passed else 'FAIL'}  {name}" + (f"  —— {message}" if message else ""))
    print(f"  退出码: {broken_exit}")
    check(broken_exit == 1, "与规格冲突的测试会让门禁拦截（退出码 1）")
    print()

    # [5] 发布
    print("[5] 发布：版本递增 + 条目 + 标签")
    current = "1.23.3"
    next_version = bump_version(current)
    entry = release_entry(next_version, "任务失败重试（最多 2 次，致命错误不重试）")
    print(f"  {current} → {next_version}")
    print(f"  变更条目: {entry}")
    print(f"  标签: v{next_version}")
    check(next_version == "1.23.4", "补丁位递增")
    check(f"v{next_version}" in entry, "条目带上新版本号")
    print()

    # [6] 结论
    expect(
        [
            "规格先行：四条验收标准先于实现",
            "重试上限内可重试错误会重试，致命错误立即抛出",
            "门禁把测试结果变成退出码：全过 0，否则 1",
            "发布包含三件事：版本号、变更条目、标签",
        ]
    )
    key_points(
        [
            "设计阶段产出的是「约束 + 验收标准」，不是代码",
            "测试是规格的可执行版本：改规格必须同时改测试",
            "门禁的价值在于退出码，而不是日志好看",
            "发布是可重复的动作：递增、记录、打标签，一步都不能省",
        ]
    )
    print()
    next_step("回到 docs/v1/README.md，看这套流程在真实仓库里对应哪些脚本")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `SPEC["max_retries"]` 从 `2` 改成 `0`"""
EXPECT = """flaky 任务第一次失败就直接抛出，第三条测试仍然通过"""
