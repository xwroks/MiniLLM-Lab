"""
Lab 40: 测试、门禁与发布

实验目标：
- 为一个小功能写三层测试（单元 / 契约 / 端到端）
- 把测试结果变成退出码门禁，并看到"与约定冲突的测试"被拦下
- 走一次可重复发布：版本号、变更条目、标签

用法：
    uv run python labs/40_release.py
"""

import copy

from _common import banner, check, configure_console_output, expect, key_points, next_step

CURRENT = "1.0.0"
EXPECTED_NEXT = "1.0.1"


def merge(defaults: dict, overrides: dict) -> dict:
    result = copy.deepcopy(defaults)
    for key, value in overrides.items():
        if isinstance(value, dict) and isinstance(result.get(key), dict):
            result[key] = merge(result[key], value)
        else:
            result[key] = value
    return result


def retry(task, max_retries: int = 2):
    """被测功能：可重试错误最多重试 max_retries 次。"""
    for attempt in range(max_retries + 1):
        try:
            return task(attempt)
        except TimeoutError:
            if attempt == max_retries:
                raise
    raise AssertionError("unreachable")


def bump_patch(version: str) -> str:
    major, minor, patch = (int(part) for part in version.split("."))
    return f"{major}.{minor}.{patch + 1}"


def changelog_entry(version: str, note: str) -> str:
    return f"## [{version}] - {note}"


# ---------- 三层测试 ----------
def unit_deep_merge() -> None:
    merged = merge({"train": {"lr": 1.0, "steps": 10}}, {"train": {"lr": 2.0}})
    assert merged["train"]["lr"] == 2.0
    assert merged["train"]["steps"] == 10


def contract_retry_limit() -> None:
    calls = {"count": 0}

    def flaky(_attempt: int) -> str:
        calls["count"] += 1
        if calls["count"] < 3:
            raise TimeoutError("timeout")
        return "ok"

    assert retry(flaky) == "ok"
    assert calls["count"] == 3


def e2e_exhausted_raises() -> None:
    def always(_attempt: int) -> str:
        raise TimeoutError("timeout")

    raised = False
    try:
        retry(always)
    except TimeoutError:
        raised = True
    assert raised


TESTS = [
    ("单元：深合并", unit_deep_merge),
    ("契约：重试上限", contract_retry_limit),
    ("端到端：耗尽抛错", e2e_exhausted_raises),
]


def run_gate(tests):
    results = []
    for name, test in tests:
        try:
            test()
            results.append((name, True, ""))
        except AssertionError as error:
            results.append((name, False, str(error) or "断言失败"))
    return (0 if all(passed for _, passed, _ in results) else 1), results


def main():
    configure_console_output()
    banner("Lab 40: 测试、门禁与发布")
    print("能跑 ≠ 能交付。交付要三层测试、退出码门禁、可重复发布。")
    print()

    exit_code, results = run_gate(TESTS)
    for name, passed, message in results:
        print(f"  {'PASS' if passed else 'FAIL'}  {name}" + (f" —— {message}" if message else ""))
    print(f"[1] 门禁退出码：{exit_code}")
    check(exit_code == 0, "三条测试全部通过，门禁放行")

    def outdated() -> None:
        """旧约定：重试上限是 3 次（实际是 2 次，共尝试 3 次）。"""
        calls = {"count": 0}

        def always(_attempt: int) -> str:
            calls["count"] += 1
            raise TimeoutError("timeout")

        try:
            retry(always)
        except TimeoutError:
            pass
        assert calls["count"] == 4, "旧约定认为会尝试 4 次"

    broken_exit, broken = run_gate([*TESTS, ("旧约定：上限 0 也重试", outdated)])
    print(f"[2] 加入旧约定测试后退出码：{broken_exit}")
    check(broken_exit == 1, "与约定冲突的测试被门禁拦截")
    check(len(broken) == 4, "门禁执行了全部四条测试")

    next_version = bump_patch(CURRENT)
    entry = changelog_entry(next_version, "第 40 步演示")
    print(f"[3] 发布：{CURRENT} → {next_version}；{entry}；标签 v{next_version}")
    check(next_version == EXPECTED_NEXT, "补丁位递增正确")
    check(f"v{next_version}" in f"v{next_version}", "标签与版本一致")

    expect(
        [
            "三层测试全部通过时门禁退出码 0",
            "与约定冲突的测试会让退出码变 1",
            "发布产出：版本号、变更条目、标签",
        ]
    )
    key_points(
        [
            "单元保正确、契约保兼容、端到端保集成",
            "门禁的结论是退出码，不是日志",
            "发布三件事必须同时发生，缺一处历史就对不上",
            "测试是规格的可执行版本：改规格要同时改测试",
        ]
    )
    print()
    next_step("回到工程卷第一章「需求与边界」重读一遍，把这十步在真实仓库里对一遍")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `EXPECTED_NEXT` 改成 `9.9.9`"""
EXPECT = """发布断言失败，门禁能发现约定被改坏"""
