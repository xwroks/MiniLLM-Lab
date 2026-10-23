"""本机任务派发与 worker 结果归集。"""

from __future__ import annotations

import asyncio
import json
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path

from pydantic import TypeAdapter

from llm_lab.console.domain.models import ResourceClass, ServeTaskSpec, TaskSpec, TaskState, TrainTaskSpec
from llm_lab.console.store.repositories import AttemptRecord, TaskRepository
from llm_lab.console.workers.event_io import JsonlEventReader

from .processes import ProcessHandle, ProcessStatus, ProcessSupervisor
from .resources import Lease, ResourceArbiter


@dataclass
class _ActiveTask:
    task_id: str
    attempt: AttemptRecord
    handle: ProcessHandle
    lease: Lease
    event_offset: int = 0


class TaskScheduler:
    def __init__(
        self,
        repository: TaskRepository,
        supervisor: ProcessSupervisor,
        arbiter: ResourceArbiter,
        state_dir: Path,
    ):
        self.repository = repository
        self.supervisor = supervisor
        self.arbiter = arbiter
        self.state_dir = state_dir
        self.active: dict[str, _ActiveTask] = {}
        self._stopping = False

    async def run(self) -> None:
        while not self._stopping:
            self.tick()
            await asyncio.sleep(0.05)

    def stop(self) -> None:
        self._stopping = True

    def tick(self) -> None:
        self._collect_active()
        self._advance_pending_actions()
        self._dispatch_queued()

    def _advance_pending_actions(self) -> None:
        for task in self.repository.list():
            if task.id in self.active:
                continue
            if task.state is TaskState.CANCELING:
                self.repository.compare_and_set_state(
                    task.id, TaskState.CANCELING, TaskState.CANCELED
                )
            elif task.state is TaskState.RETRYING:
                self.repository.compare_and_set_state(
                    task.id, TaskState.RETRYING, TaskState.QUEUED
                )

    def _dispatch_queued(self) -> None:
        for task in self.repository.list():
            if task.state not in {TaskState.QUEUED, TaskState.RESUMING} or task.id in self.active:
                continue
            resource_class = ResourceClass(task.resource_class)
            lease = self.arbiter.try_acquire(task.id, resource_class)
            if lease is None:
                continue
            source = task.state
            preparing = (
                TaskState.PREPARING if source is TaskState.QUEUED else TaskState.RUNNING
            )
            if not self.repository.compare_and_set_state(task.id, source, preparing):
                self.arbiter.release(lease)
                continue
            try:
                attempt = self.repository.create_attempt(task.id)
                spec = TypeAdapter(TaskSpec).validate_python(task.spec)
                if source is TaskState.RESUMING and isinstance(spec, TrainTaskSpec):
                    previous = self.repository.latest_attempt_result(task.id) or {}
                    checkpoint = previous.get("checkpoint")
                    if not checkpoint:
                        raise ValueError("暂停任务没有可恢复 checkpoint")
                    checkpoint_path = Path(checkpoint).resolve(strict=False)
                    checkpoint_root = (self.supervisor.project_root / "checkpoints").resolve(strict=False)
                    try:
                        relative_checkpoint = checkpoint_path.relative_to(checkpoint_root)
                    except ValueError as exc:
                        raise ValueError("暂停 checkpoint 不在项目 checkpoints 目录") from exc
                    spec = spec.model_copy(update={
                        "resume_checkpoint_id": relative_checkpoint.as_posix()
                    })
                attempt_dir = (
                    self.state_dir
                    / "attempts"
                    / task.id
                    / f"attempt-{attempt.attempt_no}"
                )
                handle = self.supervisor.start(
                    task.id,
                    attempt.attempt_no,
                    spec,
                    attempt_dir,
                )
                self.repository.set_attempt_process(
                    attempt.id,
                    pid=handle.pid,
                    process_identity=handle.marker,
                    started_at=datetime.now(timezone.utc).isoformat(),
                )
                if source is TaskState.QUEUED and not isinstance(spec, ServeTaskSpec):
                    self.repository.compare_and_set_state(
                        task.id, TaskState.PREPARING, TaskState.RUNNING
                    )
                self.active[task.id] = _ActiveTask(
                    task.id, attempt, handle, lease
                )
            except BaseException:
                self.repository.compare_and_set_state(
                    task.id, preparing, TaskState.FAILED
                )
                self.arbiter.release(lease)

    def _collect_active(self) -> None:
        for task_id, active in list(self.active.items()):
            reader = JsonlEventReader(active.handle.attempt_dir / "events.jsonl")
            result = reader.read_from(active.event_offset)
            for event in result.events:
                self.repository.append_event(
                    task_id,
                    active.attempt.id,
                    event.sequence,
                    event.event_type,
                    event.level,
                    event.payload,
                    event.occurred_at.isoformat(),
                )
                if event.event_type == "serve.ready":
                    self.repository.compare_and_set_state(
                        task_id, TaskState.PREPARING, TaskState.RUNNING
                    )
            active.event_offset = result.next_offset
            if self.supervisor.inspect(active.handle) is ProcessStatus.RUNNING:
                continue

            result_path = active.handle.attempt_dir / "result.json"
            worker_result = (
                json.loads(result_path.read_text(encoding="utf-8"))
                if result_path.exists()
                else {"status": "interrupted", "error": {"message": "worker 无结果退出"}}
            )
            current = self.repository.get(task_id).state
            target = {
                "completed": TaskState.COMPLETED,
                "failed": TaskState.FAILED,
                "paused": TaskState.PAUSED,
                "terminated": TaskState.INTERRUPTED,
                "canceled": TaskState.CANCELED,
            }.get(worker_result.get("status"), TaskState.INTERRUPTED)
            self.repository.compare_and_set_state(task_id, current, target)
            self.repository.finish_attempt(
                active.attempt.id,
                exit_code=self.supervisor.exit_code(active.handle),
                result=worker_result,
            )
            self.arbiter.release(active.lease)
            del self.active[task_id]

    def force_terminate(self, task_id: str) -> bool:
        active = self.active.get(task_id)
        return bool(active and self.supervisor.kill_tree(active.handle))

    def terminate_active(self, task_id: str) -> bool:
        active = self.active.get(task_id)
        return bool(active and self.supervisor.terminate(active.handle, timeout=10.0))

    def adopt(self, task, attempt: AttemptRecord, attempt_dir: Path, heartbeat: dict) -> None:
        resource_class = ResourceClass(task.resource_class)
        lease = self.arbiter.lease_for_task(task.id, resource_class)
        handle = self.supervisor.adopt(
            int(heartbeat["pid"]),
            str(heartbeat["marker"]),
            attempt_dir,
            float(heartbeat.get("updated_at", 0)),
        )
        self.active[task.id] = _ActiveTask(task.id, attempt, handle, lease)
