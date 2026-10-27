"""`tests/lab_runner.py` 的缓存行为。

30 个 lab 若被多个测试文件各跑一遍，测试会从 1 分钟涨到 2 分钟以上。
这里锁住"每个 lab 在一次会话里最多跑两次"的约定，避免以后有人
新写一个测试文件时又直接 `subprocess.run` 一遍。
"""

from __future__ import annotations

import lab_runner


def test_repeated_calls_reuse_the_same_run(monkeypatch):
    lab_runner.clear_cache()
    calls: list[str] = []

    def fake_execute(path):
        calls.append(path.name)
        return f"output #{len(calls)}"

    monkeypatch.setattr(lab_runner, "_execute", fake_execute)

    lab = lab_runner.LABS / "01_vector.py"
    first = lab_runner.run_lab(lab)
    second = lab_runner.run_lab(lab)
    assert first == second == ["output #1"]
    assert calls == ["01_vector.py"], "第二次取值不应重新执行 lab"


def test_second_run_is_executed_only_when_requested(monkeypatch):
    lab_runner.clear_cache()
    calls: list[str] = []

    def fake_execute(path):
        calls.append(path.name)
        return f"output #{len(calls)}"

    monkeypatch.setattr(lab_runner, "_execute", fake_execute)

    lab = lab_runner.LABS / "01_vector.py"
    assert lab_runner.run_lab(lab) == ["output #1"]
    assert calls == ["01_vector.py"]

    both = lab_runner.run_lab(lab, runs=2)
    assert both == ["output #1", "output #2"]
    assert calls == ["01_vector.py", "01_vector.py"], "比对第二次输出时才补跑一次"


def test_runs_parameter_is_validated():
    lab = lab_runner.LABS / "01_vector.py"
    for bad in (0, 3):
        try:
            lab_runner.run_lab(lab, runs=bad)
        except ValueError:
            continue
        raise AssertionError(f"runs={bad} 应当报错")
