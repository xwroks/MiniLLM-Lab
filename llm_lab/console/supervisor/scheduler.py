"""本机任务派发与 worker 结果归集。"""

from __future__ import annotations

import asyncio
import json
import logging
import time
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path

from pydantic import TypeAdapter

from llm_lab.console.domain.models import (
    ResourceClass,
    ServeTaskSpec,
    TaskSpec,
    TaskState,
    TrainTaskSpec,
)
from llm_lab.console.store.repositories import AttemptRecord, TaskRepository
from llm_lab.console.workers.event_io import JsonlEventReader

from .processes import ProcessHandle, ProcessStatus, ProcessSupervisor
from .resources import Lease, ResourceArbiter

LOGGER = logging.getLogger(__name__)


# 取消/暂停的宽限期：worker 收到 control 请求后应在窗口内自行退出。
# 超时不退（例如 worker 卡在阻塞 IO/死循环）→ 看门狗强杀进程树，防死锁。
CANCEL_GRACE_SECONDS = 30.0


def resolve_resume_checkpoint(
    project_root: str | Path,
    stage: str,
    previous_checkpoint: str | None,
) -> Path:
    """选择恢复训练用的 checkpoint。

    优先使用 worker result 里记录的暂停 checkpoint；崩溃对账产生的
    interrupted 任务没有 result checkpoint，此时回退到 CLI 同款的
    ``checkpoints/<stage>_state/latest.pth``，而不是让“恢复训练”按钮必然失败。
    """
    if previous_checkpoint:
        return Path(previous_checkpoint)

    state_dir = Path(project_root) / "checkpoints" / f"{stage}_state"
    index = state_dir / "index.json"
    if not index.is_file():
        raise ValueError(f"{stage} 没有可恢复的 checkpoint：缺少 {index}")
    try:
        data = json.loads(index.read_text(encoding="utf-8"))
    except (OSError, ValueError) as exc:
        raise ValueError(f"{stage} 的 checkpoint 索引无法解析: {index}") from exc
    latest = data.get("latest") if isinstance(data, dict) else None
    if not isinstance(latest, str) or not latest or Path(latest).name != latest:
        raise ValueError(f"{stage} 的 checkpoint 索引包含非法 latest: {latest!r}")
    checkpoint = state_dir / latest
    if not checkpoint.is_file():
        raise ValueError(f"{stage} 的 checkpoint 索引指向不存在的文件: {checkpoint}")
    return checkpoint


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
        cancel_grace_seconds: float = CANCEL_GRACE_SECONDS,
    ):
        self.repository = repository
        self.supervisor = supervisor
        self.arbiter = arbiter
        self.state_dir = state_dir
        self.active: dict[str, _ActiveTask] = {}
        self._stopping = False
        self._grace_started: dict[str, float] = {}
        self.cancel_grace_seconds = cancel_grace_seconds
        self._tick_failures = 0
        # 单任务收集失败的连续次数(键=task_id):用于隔离坏任务并限流日志
        self._collect_failures: dict[str, int] = {}

    async def run(self) -> None:
        while not self._stopping:
            try:
                self.tick()
                self._tick_failures = 0
            except Exception:
                # 单次 tick 异常（事件文件半写 / SQLite 瞬时锁冲突 / 单任务
                # 数据异常）不应让调度循环死亡——否则所有任务从此全部卡死。
                # 静默吞掉又会让故障不可观测：首错与每第 100 次连续失败
                # 各记一次日志（含堆栈），中间的不刷屏。
                self._tick_failures += 1
                if self._tick_failures == 1 or self._tick_failures % 100 == 0:
                    LOGGER.exception("调度 tick 连续第 %d 次失败（循环继续）", self._tick_failures)
            await asyncio.sleep(0.05)

    def stop(self) -> None:
        self._stopping = True

    def tick(self) -> None:
        self._collect_active()
        self._renew_leases()
        self._watchdog()
        self._advance_and_dispatch()

    def _renew_leases(self) -> None:
        """给活跃任务的持久租约续期，防止 TTL 把正在运行的任务回收掉。"""
        for task_id, active in list(self.active.items()):
            if not active.lease.persistent:
                continue
            if self.arbiter.renew(active.lease):
                continue
            # 续期失败说明租约已被回收（如系统休眠超过 TTL）。此时若不停止
            # worker，另一个同类任务可以合法拿到同一资源，造成两个 GPU 任务并发。
            LOGGER.error("任务 %s 的资源租约已失效，终止 worker 以避免资源并发", task_id)
            self.supervisor.kill_tree(active.handle)

    def _watchdog(self) -> None:
        """取消/暂停宽限看门狗：worker 超时不退就强杀，避免 CANCELING 永久卡死。"""
        for task_id, active in list(self.active.items()):
            task = self.repository.get(task_id)
            if task.state not in {TaskState.CANCELING, TaskState.PAUSING}:
                self._grace_started.pop(task_id, None)
                continue
            started = self._grace_started.setdefault(task_id, time.monotonic())
            if time.monotonic() - started < self.cancel_grace_seconds:
                continue
            self._grace_started.pop(task_id, None)
            self.supervisor.kill_tree(active.handle)

    def _advance_and_dispatch(self) -> None:
        """一次全表遍历同时做「状态收尾」与「队列派发」。

        tick 每 50ms 跑一次；拆成两遍 list() 在每秒里是约 40 次多余的
        SQLite 连接 + WAL 写。合并后语义不变：先收尾（CANCELING→CANCELED、
        RETRYING→QUEUED）再派发，同一任务可在同一 tick 里完成收尾+派发。
        """
        for task in self.repository.list():
            if task.id in self.active:
                continue
            state = task.state
            if state is TaskState.CANCELING:
                self.repository.compare_and_set_state(
                    task.id, TaskState.CANCELING, TaskState.CANCELED
                )
                continue
            if state is TaskState.RETRYING:
                if not self.repository.compare_and_set_state(
                    task.id, TaskState.RETRYING, TaskState.QUEUED
                ):
                    continue  # 状态已被并发修改,下一 tick 再对账
                state = TaskState.QUEUED
            if state in {TaskState.QUEUED, TaskState.RESUMING}:
                # 传收尾后的真实状态:task 是 list() 的旧快照,
                # RETRYING→QUEUED 之后若仍按 task.state 派发,
                # CAS(RETRYING→RUNNING) 必然失败,白耗一个 tick
                self._dispatch_task(task, state)

    def _dispatch_task(self, task, source: TaskState | None = None) -> None:
        resource_class = ResourceClass(task.resource_class)
        lease = self.arbiter.try_acquire(task.id, resource_class)
        if lease is None:
            return
        source = source or task.state
        preparing = TaskState.PREPARING if source is TaskState.QUEUED else TaskState.RUNNING
        if not self.repository.compare_and_set_state(task.id, source, preparing):
            self.arbiter.release(lease)
            return
        handle: ProcessHandle | None = None
        try:
            attempt = self.repository.create_attempt(task.id)
            spec = TypeAdapter(TaskSpec).validate_python(task.spec)
            if source is TaskState.RESUMING and isinstance(spec, TrainTaskSpec):
                previous = self.repository.latest_attempt_result(task.id) or {}
                checkpoint_path = resolve_resume_checkpoint(
                    self.supervisor.project_root,
                    spec.stage,
                    previous.get("checkpoint"),
                ).resolve(strict=False)
                checkpoint_root = (self.supervisor.project_root / "checkpoints").resolve(
                    strict=False
                )
                try:
                    relative_checkpoint = checkpoint_path.relative_to(checkpoint_root)
                except ValueError as exc:
                    raise ValueError("暂停 checkpoint 不在项目 checkpoints 目录") from exc
                spec = spec.model_copy(
                    update={"resume_checkpoint_id": relative_checkpoint.as_posix()}
                )
            attempt_dir = self.state_dir / "attempts" / task.id / f"attempt-{attempt.attempt_no}"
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
            self.active[task.id] = _ActiveTask(task.id, attempt, handle, lease)
        except BaseException:
            # 进程可能已经启动（例如 set_attempt_process 写库失败）。不杀进程
            # 就释放租约，会让孤儿 worker 占着 GPU 与新任务并发。
            LOGGER.exception("任务 %s 派发失败，回收进程与租约", task.id)
            if handle is not None:
                self.supervisor.kill_tree(handle)
            self.repository.compare_and_set_state(task.id, preparing, TaskState.FAILED)
            self.arbiter.release(lease)

    def _collect_active(self) -> None:
        for task_id, active in list(self.active.items()):
            try:
                self._collect_one(task_id, active)
            except Exception:
                # 单个任务的事件/result 文件损坏(半写、非法 JSON)或 DB 瞬时
                # 错误不能拖死整个 tick:否则 _renew_leases/_watchdog/派发
                # 全部停摆,所有队列任务一起卡死。这里按任务隔离,连续
                # 失败只记首次与每 100 次。
                count = self._collect_failures.get(task_id, 0) + 1
                self._collect_failures[task_id] = count
                if count == 1 or count % 100 == 0:
                    LOGGER.exception(
                        "任务 %s 的事件/结果收集失败(连续第 %d 次,已隔离该任务)",
                        task_id,
                        count,
                    )
                continue
            self._collect_failures.pop(task_id, None)

    def _collect_one(self, task_id: str, active: _ActiveTask) -> None:
        reader = JsonlEventReader(active.handle.attempt_dir / "events.jsonl")
        result = reader.read_from(active.event_offset)
        if result.skipped:
            LOGGER.warning("任务 %s 有 %d 条损坏事件被跳过", task_id, result.skipped)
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
            return

        result_path = active.handle.attempt_dir / "result.json"
        try:
            worker_result = (
                json.loads(result_path.read_text(encoding="utf-8"))
                if result_path.exists()
                else {"status": "interrupted", "error": {"message": "worker 无结果退出"}}
            )
        except (OSError, ValueError) as exc:
            # 结果文件半写/损坏时不能抛异常：那会让任务永久留在 active、
            # 租约被无限续期，所有同类任务一起饿死。降级为 interrupted 收尾。
            worker_result = {
                "status": "interrupted",
                "error": {"code": "result_unreadable", "message": f"worker 结果无法解析: {exc}"},
            }
        if not isinstance(worker_result, dict):
            worker_result = {
                "status": "interrupted",
                "error": {"code": "result_unreadable", "message": "worker 结果不是 JSON 对象"},
            }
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
        self._grace_started.pop(task_id, None)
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
