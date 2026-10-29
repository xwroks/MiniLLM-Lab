"""
Lab 33: 控制面

实验目标：
- 用一个最小状态机说清任务能怎么走、哪些转移必须拒绝
- 实现幂等提交、并发准入、暂停/恢复、崩溃对账
- 用单调游标做事件流，验证重连后不丢不重

用法：
    uv run python labs/33_control_plane.py
"""

import time
from dataclasses import dataclass, field
from enum import Enum

from _common import banner, check, configure_console_output, expect, key_points, next_step

MAX_ACTIVE = 2


class State(str, Enum):
    """任务状态：比业务语义更细，才能表达"正在停下来"。"""

    QUEUED = "queued"
    RUNNING = "running"
    PAUSING = "pausing"
    PAUSED = "paused"
    RESUMING = "resuming"
    INTERRUPTED = "interrupted"
    COMPLETED = "completed"


# 合法转移表：不在表里的转移一律拒绝
TRANSITIONS: dict[tuple[State, str], State] = {
    (State.QUEUED, "start"): State.RUNNING,
    (State.QUEUED, "cancel"): State.COMPLETED,
    (State.RUNNING, "pause"): State.PAUSING,
    (State.PAUSING, "ack"): State.PAUSED,
    (State.PAUSED, "resume"): State.RESUMING,
    (State.RESUMING, "start"): State.RUNNING,
    (State.RUNNING, "crash"): State.INTERRUPTED,
    (State.INTERRUPTED, "resume"): State.RESUMING,
    (State.RUNNING, "finish"): State.COMPLETED,
}


class IllegalTransition(ValueError):
    """当前状态下不允许这个动作。"""


@dataclass
class Task:
    id: str
    key: str
    state: State = State.QUEUED
    update_step: int = 0
    heartbeat_at: float = field(default_factory=time.monotonic)


def transition(task: Task, action: str) -> None:
    """执行一次状态转移；非法转移直接抛错，绝不"尽力而为"。"""
    target = TRANSITIONS.get((task.state, action))
    if target is None:
        raise IllegalTransition(f"{task.id}: {task.state.value} 不能执行 {action}")
    task.state = target
    if action == "start":
        task.heartbeat_at = time.monotonic()


class ControlPlane:
    """最小控制面：幂等提交 + 准入 + 状态机 + 事件游标。"""

    def __init__(self, max_active: int = MAX_ACTIVE) -> None:
        self.max_active = max_active
        self.tasks: dict[str, Task] = {}
        self.by_key: dict[str, str] = {}
        self.events: list[tuple[int, str, str]] = []  # (cursor, task_id, name)
        self._next_id = 1

    # ---------- 事件流 ----------
    def emit(self, task_id: str, name: str) -> None:
        cursor = len(self.events) + 1
        self.events.append((cursor, task_id, name))

    def read_since(self, cursor: int) -> list[tuple[int, str, str]]:
        """从 cursor 之后读事件；重连时用同一游标不会丢也不会重。"""
        return [item for item in self.events if item[0] > cursor]

    # ---------- 提交与准入 ----------
    def active_count(self) -> int:
        return sum(1 for task in self.tasks.values() if task.state is State.RUNNING)

    def submit(self, key: str) -> Task:
        """幂等：同一个 key 重复提交只会得到同一个任务。"""
        if key in self.by_key:
            return self.tasks[self.by_key[key]]
        task = Task(id=f"task-{self._next_id}", key=key)
        self._next_id += 1
        self.tasks[task.id] = task
        self.by_key[key] = task.id
        self.emit(task.id, "task.queued")
        self.dispatch()
        return task

    def dispatch(self) -> None:
        """准入：有空位就把最早的 queued 任务拉起来。"""
        for task in self.tasks.values():
            if self.active_count() >= self.max_active:
                break
            if task.state is State.QUEUED:
                transition(task, "start")
                self.emit(task.id, "task.running")

    # ---------- 控制动作 ----------
    def pause(self, task_id: str) -> None:
        task = self.tasks[task_id]
        transition(task, "pause")
        self.emit(task.id, "task.pausing")
        # worker 收到控制信号后存档并确认
        transition(task, "ack")
        self.emit(task.id, "task.paused")

    def resume(self, task_id: str) -> None:
        task = self.tasks[task_id]
        transition(task, "resume")
        self.emit(task.id, "task.resuming")
        transition(task, "start")
        self.emit(task.id, "task.running")

    def crash(self, task_id: str) -> None:
        task = self.tasks[task_id]
        transition(task, "crash")
        self.emit(task.id, "task.interrupted")

    # ---------- 对账 ----------
    def reconcile(self, stale_seconds: float = 5.0) -> list[str]:
        """启动/定时对账：活着的心跳就接管，说不清的标记 interrupted。"""
        now = time.monotonic()
        decisions: list[str] = []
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
    banner("Lab 33: 控制面")
    print("控制面要回答四个问题：任务现在是什么状态、还能做什么动作、谁来跑、崩了怎么办。")
    print()

    plane = ControlPlane(max_active=2)

    # [1] 幂等提交
    print("[1] 提交三个任务（上限 2 个并发），并重复提交第一个")
    first = plane.submit("k1")
    second = plane.submit("k2")
    third = plane.submit("k3")
    duplicate = plane.submit("k1")
    print(
        f"  {first.id}={first.state.value}  {second.id}={second.state.value}  "
        f"{third.id}={third.state.value}"
    )
    print(f"  重复提交 k1 → {duplicate.id}（共 {len(plane.tasks)} 个任务）")
    check(len(plane.tasks) == 3, "幂等键去重：重复提交不会创建新任务")
    check(third.state is State.QUEUED, "并发准入：超过上限的任务留在队列里")
    print()

    # [2] 非法转移
    print("[2] 对排队中的任务执行 pause")
    rejected = False
    try:
        plane.pause(third.id)
    except IllegalTransition as error:
        rejected = True
        print(f"  拒绝：{error}")
    check(rejected, "非法状态转移被拒绝")
    print()

    # [3] 暂停与恢复
    print("[3] 暂停 task-1，再恢复")
    first.update_step = 120
    plane.pause(first.id)
    paused_step = first.update_step
    print(f"  暂停时 update_step={paused_step}，状态={first.state.value}")
    plane.resume(first.id)
    print(f"  恢复后状态={first.state.value}，update_step={first.update_step}")
    check(first.state is State.RUNNING and first.update_step == paused_step, "暂停恢复后进度连续")
    print()

    # [4] 崩溃对账
    print("[4] 模拟 task-2 崩溃：心跳过期后对账")
    second.heartbeat_at = time.monotonic() - 60
    decisions = plane.reconcile(stale_seconds=5.0)
    print("  对账结果: " + "，".join(decisions))
    check(second.state is State.INTERRUPTED, "心跳过期的任务被标记 interrupted")
    check(third.state is State.RUNNING, "空出名额后排队的任务被拉起")
    print()

    # [5] 事件游标
    print("[5] 事件流：从游标 3 之后重放")
    tail = plane.read_since(3)
    print(f"  游标 3 之后共 {len(tail)} 条：{[name for _, _, name in tail]}")
    all_events = plane.read_since(0)
    check(len(tail) == len(all_events) - 3, "从游标读事件既不丢也不重")
    check(len({cursor for cursor, _, _ in all_events}) == len(all_events), "游标单调且唯一")
    print()

    # [6] 结论
    expect(
        [
            "同一个幂等键只创建一个任务",
            "并发上限满时，新任务停在 queued",
            "非法转移（排队中暂停）被直接拒绝",
            "暂停/恢复后 update_step 连续",
            "心跳过期被对账成 interrupted，并让出名额",
            "从游标重放事件不丢不重",
        ]
    )
    key_points(
        [
            "状态机把「能做什么」写死，避免各种 if 拼出来的隐式状态",
            "幂等键解决「手抖点两次」和「网络重试」",
            "对账是控制面的兜底：进程死了也要有人把账做平",
            "事件用单调游标，重连时才能续读而不是从头拉",
        ]
    )
    print()
    next_step("回到第 18 章重读训练主线，把「跑到一半被打断」串起来看")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `MAX_ACTIVE` 从 `2` 改成 `1`"""
EXPECT = """只有第一个任务在跑，后两个都停在 queued"""
