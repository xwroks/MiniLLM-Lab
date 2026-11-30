"""
Lab 39: 控制面

实验目标：
- 用状态机限定"能做什么"，非法转移直接拒绝
- 用幂等键与准入解决重复提交与超额并发
- 用心跳对账处理崩溃，用游标做事件续读

用法：
    uv run python labs/39_control_plane.py
"""

import time
from dataclasses import dataclass, field
from enum import Enum

from _common import banner, check, configure_console_output, expect, key_points, next_step

MAX_ACTIVE = 2


class State(str, Enum):
    QUEUED = "queued"
    RUNNING = "running"
    PAUSING = "pausing"
    PAUSED = "paused"
    INTERRUPTED = "interrupted"


TRANSITIONS = {
    (State.QUEUED, "start"): State.RUNNING,
    (State.RUNNING, "pause"): State.PAUSING,
    (State.PAUSING, "ack"): State.PAUSED,
    (State.PAUSED, "resume"): State.RUNNING,
    (State.RUNNING, "crash"): State.INTERRUPTED,
    (State.INTERRUPTED, "resume"): State.RUNNING,
}


class IllegalTransition(ValueError):
    pass


@dataclass
class Task:
    id: str
    key: str
    state: State = State.QUEUED
    update_step: int = 0
    heartbeat_at: float = field(default_factory=time.monotonic)


def transition(task: Task, action: str) -> None:
    target = TRANSITIONS.get((task.state, action))
    if target is None:
        raise IllegalTransition(f"{task.id}: {task.state.value} 不能执行 {action}")
    task.state = target
    if action == "start":
        task.heartbeat_at = time.monotonic()


class ControlPlane:
    def __init__(self, max_active: int = MAX_ACTIVE) -> None:
        self.max_active = max_active
        self.tasks: dict[str, Task] = {}
        self.by_key: dict[str, str] = {}
        self.events: list[tuple[int, str, str]] = []
        self._next = 1

    def emit(self, task_id: str, name: str) -> None:
        self.events.append((len(self.events) + 1, task_id, name))

    def read_since(self, cursor: int):
        return [event for event in self.events if event[0] > cursor]

    def active(self) -> int:
        return sum(1 for task in self.tasks.values() if task.state is State.RUNNING)

    def submit(self, key: str) -> Task:
        if key in self.by_key:
            return self.tasks[self.by_key[key]]
        task = Task(id=f"task-{self._next}", key=key)
        self._next += 1
        self.tasks[task.id] = task
        self.by_key[key] = task.id
        self.emit(task.id, "task.queued")
        self.dispatch()
        return task

    def dispatch(self) -> None:
        for task in self.tasks.values():
            if self.active() >= self.max_active:
                break
            if task.state is State.QUEUED:
                transition(task, "start")
                self.emit(task.id, "task.running")

    def pause(self, task_id: str) -> None:
        task = self.tasks[task_id]
        transition(task, "pause")
        transition(task, "ack")
        self.emit(task.id, "task.paused")

    def resume(self, task_id: str) -> None:
        task = self.tasks[task_id]
        transition(task, "resume")
        self.emit(task.id, "task.running")

    def reconcile(self, stale_seconds: float = 5.0):
        now = time.monotonic()
        decisions = []
        for task in self.tasks.values():
            if task.state is not State.RUNNING:
                continue
            if now - task.heartbeat_at <= stale_seconds:
                decisions.append(f"{task.id}: adopted")
                continue
            transition(task, "crash")
            self.emit(task.id, "task.interrupted")
            decisions.append(f"{task.id}: interrupted")
        self.dispatch()
        return decisions


def main():
    configure_console_output()
    banner("Lab 39: 控制面")
    print("控制面管的是任务：状态、准入、对账、事件。")
    print()

    plane = ControlPlane(max_active=MAX_ACTIVE)
    first = plane.submit("k1")
    second = plane.submit("k2")
    third = plane.submit("k3")
    duplicate = plane.submit("k1")
    print(
        f"[1] {first.state.value} / {second.state.value} / {third.state.value}，重复提交 → {duplicate.id}"
    )
    check(len(plane.tasks) == 3, "幂等键去重，重复提交不新建任务")
    expected_second = State.RUNNING if MAX_ACTIVE >= 2 else State.QUEUED
    check(second.state is expected_second, "第二个任务按并发上限决定 running/queued")
    check(third.state is State.QUEUED, "超过并发上限的任务排队")

    rejected = False
    try:
        plane.pause(third.id)
    except IllegalTransition as error:
        rejected = True
        print(f"[2] 排队中暂停 → 拒绝：{error}")
    check(rejected, "非法状态转移被拒绝")

    first.update_step = 120
    plane.pause(first.id)
    plane.resume(first.id)
    print(f"[3] 恢复后 state={first.state.value} update_step={first.update_step}")
    check(first.state is State.RUNNING and first.update_step == 120, "暂停恢复后进度连续")

    second.heartbeat_at = time.monotonic() - 60
    decisions = plane.reconcile(stale_seconds=5.0)
    print(f"[4] 对账：{'，'.join(decisions)}；task-3 → {third.state.value}")
    check(second.state is State.INTERRUPTED, "心跳过期标记 interrupted")
    check(third.state is State.RUNNING, "空出名额后队列任务被拉起")

    tail = plane.read_since(2)
    print(f"[5] 游标 2 之后 {len(tail)} 条事件")
    check(len(tail) == len(plane.events) - 2, "从游标读事件不丢不重")
    check([e[0] for e in plane.events] == list(range(1, len(plane.events) + 1)), "游标单调唯一")

    expect(
        [
            "幂等键只创建一个任务",
            "超限任务停在 queued",
            "排队中暂停被拒绝",
            "心跳过期标记 interrupted 并让出名额",
            "游标重放不丢不重",
        ]
    )
    key_points(
        [
            "状态机把『能做什么』写死，避免隐式状态",
            "中间态（pausing）让『正在停下来』可观察",
            "幂等键解决重试与双击",
            "对账宁可标记，不要猜",
        ]
    )
    print()
    next_step("跑 labs/40_release.py，把测试、门禁与发布串起来")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `MAX_ACTIVE` 从 `2` 改成 `1`"""
EXPECT = """只有第一个任务运行，后两个都停在 queued"""
