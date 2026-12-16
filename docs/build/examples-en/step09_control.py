"""
Step 9 example: a minimal control plane (state machine / idempotency / admission / reconciliation / event cursor).

Usage:
    uv run python docs/build/examples-en/step09_control.py
"""

from __future__ import annotations

import time
from dataclasses import dataclass, field
from enum import Enum

MAX_ACTIVE = 2


class State(str, Enum):
    QUEUED = "queued"
    RUNNING = "running"
    PAUSING = "pausing"
    PAUSED = "paused"
    INTERRUPTED = "interrupted"
    COMPLETED = "completed"


TRANSITIONS = {
    (State.QUEUED, "start"): State.RUNNING,
    (State.RUNNING, "pause"): State.PAUSING,
    (State.PAUSING, "ack"): State.PAUSED,
    (State.PAUSED, "resume"): State.RUNNING,
    (State.RUNNING, "crash"): State.INTERRUPTED,
    (State.INTERRUPTED, "resume"): State.RUNNING,
    (State.RUNNING, "finish"): State.COMPLETED,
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
        raise IllegalTransition(f"{task.id}: {task.state.value} cannot perform {action}")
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

    # ---- Events ----
    def emit(self, task_id: str, name: str) -> None:
        self.events.append((len(self.events) + 1, task_id, name))

    def read_since(self, cursor: int) -> list[tuple[int, str, str]]:
        return [event for event in self.events if event[0] > cursor]

    # ---- Submission and admission ----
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

    # ---- Control ----
    def pause(self, task_id: str) -> None:
        task = self.tasks[task_id]
        transition(task, "pause")
        transition(task, "ack")
        self.emit(task.id, "task.paused")

    def resume(self, task_id: str) -> None:
        task = self.tasks[task_id]
        transition(task, "resume")
        self.emit(task.id, "task.running")

    # ---- Reconciliation ----
    def reconcile(self, stale_seconds: float = 5.0) -> list[str]:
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


def main() -> int:
    print("=" * 62)
    print("  Step 9: Control plane")
    print("=" * 62)
    print()

    plane = ControlPlane(max_active=2)

    # [1] Idempotency and admission
    first = plane.submit("k1")
    second = plane.submit("k2")
    third = plane.submit("k3")
    duplicate = plane.submit("k1")
    print(f"[1] Submitted three: {first.state.value} / {second.state.value} / {third.state.value}")
    print(f"    Resubmitted k1 → {duplicate.id} ({len(plane.tasks)} tasks total)")
    assert len(plane.tasks) == 3, "The idempotency key should deduplicate"
    assert third.state is State.QUEUED, "Tasks over the limit should queue"

    # [2] Illegal transition
    rejected = False
    try:
        plane.pause(third.id)
    except IllegalTransition as error:
        rejected = True
        print(f"[2] Pausing while queued → rejected: {error}")
    assert rejected

    # [3] Pause and resume
    first.update_step = 120
    plane.pause(first.id)
    plane.resume(first.id)
    print(f"[3] After resume: state={first.state.value}, update_step={first.update_step}")
    assert first.state is State.RUNNING and first.update_step == 120

    # [4] Reconciliation
    second.heartbeat_at = time.monotonic() - 60
    decisions = plane.reconcile(stale_seconds=5.0)
    print(f"[4] Reconcile: {', '.join(decisions)}; task-3 → {third.state.value}")
    assert second.state is State.INTERRUPTED
    assert third.state is State.RUNNING, "A queued task should fill the freed slot"

    # [5] Event cursor
    tail = plane.read_since(2)
    print(f"[5] {len(tail)} events after cursor 2; first={tail[0][2]}")
    assert len(tail) == len(plane.events) - 2
    assert [event[0] for event in plane.events] == list(range(1, len(plane.events) + 1))

    print()
    print(
        "✅ Control plane passed: idempotency, admission, state machine, reconciliation, event cursor"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
