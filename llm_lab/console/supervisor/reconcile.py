"""控制平面重启后的证据优先任务对账。"""

from __future__ import annotations

import json
import os
from collections.abc import Callable
from dataclasses import dataclass
from pathlib import Path

from llm_lab.console.domain.models import TaskState


@dataclass(frozen=True)
class ReconciliationDecision:
    task_id: str
    decision: str
    reason: str


@dataclass(frozen=True)
class ReconciliationReport:
    decisions: tuple[ReconciliationDecision, ...]

    def for_task(self, task_id: str) -> ReconciliationDecision:
        return next(item for item in self.decisions if item.task_id == task_id)


def _alive(pid: int) -> bool:
    try:
        os.kill(pid, 0)
    except OSError:
        return False
    return True


class Reconciler:
    ACTIVE_STATES = {
        TaskState.PREPARING,
        TaskState.RUNNING,
        TaskState.PAUSING,
        TaskState.RESUMING,
        TaskState.CANCELING,
    }

    def __init__(
        self,
        repository,
        state_dir: str | Path,
        *,
        process_alive: Callable[[int], bool] = _alive,
        scheduler=None,
    ):
        self.repository = repository
        self.state_dir = Path(state_dir)
        self.process_alive = process_alive
        self.scheduler = scheduler

    def run(self) -> ReconciliationReport:
        decisions = []
        if self.scheduler is not None:
            # 启动时先回收孤儿租约：上次控制面/worker 异常退出留下的
            # 过期租如果不清掉，同类新任务会一直拿不到租约
            self.scheduler.arbiter.purge_expired()
        for task in self.repository.list():
            if task.state not in self.ACTIVE_STATES:
                continue
            attempt = self.repository.latest_attempt(task.id)
            if attempt is None:
                self.repository.compare_and_set_state(task.id, task.state, TaskState.INTERRUPTED)
                self._release(task.id)
                decisions.append(ReconciliationDecision(task.id, "interrupted", "无 attempt 证据"))
                continue
            directory = self.state_dir / "attempts" / task.id / f"attempt-{attempt.attempt_no}"
            result_path = directory / "result.json"
            if result_path.exists():
                try:
                    result = json.loads(result_path.read_text(encoding="utf-8"))
                except (OSError, ValueError):
                    result = None
                if result:
                    status = result.get("status") if isinstance(result, dict) else None
                    target = {
                        "completed": TaskState.COMPLETED,
                        "paused": TaskState.PAUSED,
                        "failed": TaskState.FAILED,
                        "terminated": TaskState.INTERRUPTED,
                        "canceled": TaskState.CANCELED,
                        "interrupted": TaskState.INTERRUPTED,
                    }.get(status, TaskState.INTERRUPTED)
                    self.repository.compare_and_set_state(task.id, task.state, target)
                    self.repository.finish_attempt(attempt.id, exit_code=None, result=result)
                    self._release(task.id)
                    decisions.append(
                        ReconciliationDecision(
                            task.id,
                            "paused" if target is TaskState.PAUSED else target.value,
                            "采用已验证 worker result",
                        )
                    )
                    continue
            heartbeat_path = directory / "heartbeat.json"
            heartbeat = None
            try:
                heartbeat = json.loads(heartbeat_path.read_text(encoding="utf-8"))
            except (OSError, ValueError):
                pass
            owned = bool(
                isinstance(heartbeat, dict)
                and attempt.pid is not None
                and heartbeat.get("pid") == attempt.pid
                and heartbeat.get("marker") == attempt.process_identity
                and self.process_alive(attempt.pid)
            )
            if owned:
                if self.scheduler is not None:
                    self.scheduler.adopt(task, attempt, directory, heartbeat)
                decisions.append(
                    ReconciliationDecision(task.id, "adopted", "进程身份与 heartbeat 一致")
                )
                continue
            self.repository.compare_and_set_state(task.id, task.state, TaskState.INTERRUPTED)
            self._release(task.id)
            decisions.append(
                ReconciliationDecision(task.id, "interrupted", "无法证明 worker 仍存活")
            )
        return ReconciliationReport(tuple(decisions))

    def _release(self, task_id: str) -> None:
        if self.scheduler is not None:
            self.scheduler.arbiter.release_for_task(task_id)
