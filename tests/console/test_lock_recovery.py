"""P0-3 死锁修复的专项测试：取消看门狗、租约 TTL 回收、CANCELING 强杀。"""

from __future__ import annotations

from pathlib import Path

from llm_lab.console.domain.models import DoctorTaskSpec, ResourceClass, TaskAction, TaskState
from llm_lab.console.domain.state_machine import allowed_actions, transition
from llm_lab.console.store.database import Database
from llm_lab.console.store.repositories import TaskRepository
from llm_lab.console.supervisor.processes import ProcessHandle, ProcessStatus
from llm_lab.console.supervisor.reconcile import Reconciler
from llm_lab.console.supervisor.resources import ResourceArbiter
from llm_lab.console.supervisor.scheduler import TaskScheduler, _ActiveTask


class _FakeSupervisor:
    """只暴露调度器用到的接口：进程一直「运行中」，直到被强杀。"""

    project_root = Path(".")

    def __init__(self):
        self.killed: list[ProcessHandle] = []
        self.stopped: set[int] = set()

    def inspect(self, handle: ProcessHandle) -> ProcessStatus:
        return ProcessStatus.EXITED if handle.pid in self.stopped else ProcessStatus.RUNNING

    def kill_tree(self, handle: ProcessHandle) -> bool:
        self.killed.append(handle)
        self.stopped.add(handle.pid)
        return True

    def exit_code(self, handle: ProcessHandle) -> int:
        return -1


def _scheduler(tmp_path, grace_seconds: float = 30.0):
    database = Database(tmp_path / "console.sqlite3")
    database.migrate()
    repository = TaskRepository(database)
    scheduler = TaskScheduler(
        repository,
        _FakeSupervisor(),
        ResourceArbiter(database),
        tmp_path,
        cancel_grace_seconds=grace_seconds,
    )
    return repository, scheduler


def _active_doctor_task(tmp_path, repository, scheduler):
    """手工装配一个「RUNNING 中、进程活着」的 doctor 任务。"""
    task = repository.create(DoctorTaskSpec(), f"key-{tmp_path.name}")
    repository.compare_and_set_state(task.id, TaskState.QUEUED, TaskState.PREPARING)
    repository.compare_and_set_state(task.id, TaskState.PREPARING, TaskState.RUNNING)
    attempt = repository.create_attempt(task.id)
    repository.set_attempt_process(attempt.id, pid=4242, process_identity="x", started_at="now")
    attempt_dir = tmp_path / "attempts" / task.id / f"attempt-{attempt.attempt_no}"
    attempt_dir.mkdir(parents=True)
    handle = ProcessHandle(pid=4242, started_at=0.0, marker="x", attempt_dir=attempt_dir)
    lease = scheduler.arbiter.try_acquire(task.id, ResourceClass.LIGHTWEIGHT)
    scheduler.active[task.id] = _ActiveTask(task.id, attempt, handle, lease)
    return task.id


def test_cancel_watchdog_kills_tree_after_grace(tmp_path):
    repository, scheduler = _scheduler(tmp_path, grace_seconds=0.0)
    task_id = _active_doctor_task(tmp_path, repository, scheduler)

    repository.compare_and_set_state(task_id, TaskState.RUNNING, TaskState.CANCELING)
    scheduler.tick()

    # 宽限期为 0：tick 内看门狗立即强杀卡死的 worker
    assert len(scheduler.supervisor.killed) == 1


def test_watchdog_respects_grace_window(tmp_path):
    repository, scheduler = _scheduler(tmp_path, grace_seconds=3600.0)
    task_id = _active_doctor_task(tmp_path, repository, scheduler)
    repository.compare_and_set_state(task_id, TaskState.RUNNING, TaskState.CANCELING)

    scheduler.tick()
    # 宽限期未过：进程不能被强杀
    assert scheduler.supervisor.killed == []

    # 手动把「宽限起点」拨到 3601 秒之前，tick 后应立即强杀
    import time

    scheduler._grace_started[task_id] = time.monotonic() - 3601.0
    scheduler.tick()
    assert len(scheduler.supervisor.killed) == 1


def test_killed_worker_is_collected_and_lease_released(tmp_path):
    repository, scheduler = _scheduler(tmp_path, grace_seconds=0.0)
    task_id = _active_doctor_task(tmp_path, repository, scheduler)
    repository.compare_and_set_state(task_id, TaskState.RUNNING, TaskState.CANCELING)
    scheduler.tick()  # 看门狗强杀（进程 → EXITED）

    scheduler.tick()  # 下一次 tick 归集：无 result.json → INTERRUPTED，租约释放

    assert task_id not in scheduler.active
    assert repository.get(task_id).state is TaskState.INTERRUPTED
    # 租约已释放（lightweight 无持久租约行，验证 active 已清空即可）
    assert scheduler.active == {}
    assert scheduler._grace_started.get(task_id) is None


def test_running_task_is_not_touched_by_watchdog(tmp_path):
    repository, scheduler = _scheduler(tmp_path, grace_seconds=0.0)
    task_id = _active_doctor_task(tmp_path, repository, scheduler)
    for _ in range(3):
        scheduler.tick()
    assert scheduler.supervisor.killed == []
    assert task_id in scheduler.active


def test_corrupt_result_is_collected_and_active_entry_removed(tmp_path):
    repository, scheduler = _scheduler(tmp_path)
    task_id = _active_doctor_task(tmp_path, repository, scheduler)
    active = scheduler.active[task_id]
    (active.handle.attempt_dir / "result.json").write_text('{"status": ', encoding="utf-8")
    scheduler.supervisor.stopped.add(active.handle.pid)

    scheduler.tick()

    assert task_id not in scheduler.active
    assert repository.get(task_id).state is TaskState.INTERRUPTED


def test_failed_lease_renewal_terminates_worker(tmp_path, monkeypatch):
    repository, scheduler = _scheduler(tmp_path)
    task = repository.create(DoctorTaskSpec(), "renew-key")
    repository.compare_and_set_state(task.id, TaskState.QUEUED, TaskState.PREPARING)
    repository.compare_and_set_state(task.id, TaskState.PREPARING, TaskState.RUNNING)
    attempt = repository.create_attempt(task.id)
    attempt_dir = tmp_path / "attempts" / task.id / "attempt-1"
    attempt_dir.mkdir(parents=True)
    lease = scheduler.arbiter.try_acquire(task.id, ResourceClass.CPU_HEAVY)
    assert lease is not None and lease.persistent
    handle = ProcessHandle(pid=5151, started_at=0.0, marker="x", attempt_dir=attempt_dir)
    scheduler.active[task.id] = _ActiveTask(task.id, attempt, handle, lease)
    monkeypatch.setattr(scheduler.arbiter, "renew", lambda _lease: False)

    scheduler.tick()

    assert [item.pid for item in scheduler.supervisor.killed] == [5151]


def test_canceling_accepts_force_terminate_action():
    assert transition(TaskState.CANCELING, TaskAction.FORCE_TERMINATE) is TaskState.CANCELING
    assert TaskAction.FORCE_TERMINATE in allowed_actions(TaskState.CANCELING, "train.pretrain")


def test_expired_lease_is_reclaimed_by_next_acquire(tmp_path):
    database = Database(tmp_path / "console.sqlite3")
    database.migrate()
    arbiter = ResourceArbiter(database)

    assert arbiter.try_acquire("crashed-task", ResourceClass.GPU_EXCLUSIVE) is not None

    # 模拟持有者死亡、无人 release：把 expires_at 人工拨到过去
    with database.transaction() as connection:
        connection.execute("UPDATE resource_leases SET expires_at = '2000-01-01T00:00:00+00:00'")

    assert arbiter.try_acquire("next-task", ResourceClass.GPU_EXCLUSIVE) is not None


def test_exhausted_worker_renewal_cannot_resurrect_dead_lease(tmp_path):
    database = Database(tmp_path / "console.sqlite3")
    database.migrate()
    arbiter = ResourceArbiter(database)
    lease = arbiter.try_acquire("task-a", ResourceClass.CPU_HEAVY)

    with database.transaction() as connection:
        connection.execute("UPDATE resource_leases SET expires_at = '2000-01-01T00:00:00+00:00'")
    arbiter.purge_expired()

    # 续约已被回收的租约必须失败（token 不存在）
    assert arbiter.renew(lease) is False


def test_renew_extends_lease_and_release_still_works(tmp_path):
    database = Database(tmp_path / "console.sqlite3")
    database.migrate()
    arbiter = ResourceArbiter(database)

    lease = arbiter.try_acquire("task-a", ResourceClass.CPU_HEAVY)
    assert arbiter.try_acquire("task-b", ResourceClass.CPU_HEAVY) is None

    assert arbiter.renew(lease)

    with database.connect() as connection:
        row = connection.execute(
            "SELECT expires_at FROM resource_leases WHERE task_id = 'task-a'"
        ).fetchone()
    from datetime import datetime

    expires = datetime.fromisoformat(row["expires_at"])
    remaining = (expires - datetime.now(expires.tzinfo)).total_seconds()
    assert remaining > arbiter.LEASE_TTL_SECONDS - 5

    assert arbiter.release(lease)
    assert arbiter.try_acquire("task-b", ResourceClass.CPU_HEAVY) is not None


def test_reconciler_purges_expired_leases_on_startup(tmp_path):
    state_dir = tmp_path / "state"
    database = Database(state_dir / "console.sqlite3")
    database.migrate()
    arbiter = ResourceArbiter(database)
    assert arbiter.try_acquire("dead-task", ResourceClass.CPU_HEAVY) is not None
    with database.transaction() as connection:
        connection.execute("UPDATE resource_leases SET expires_at = '2000-01-01T00:00:00+00:00'")

    repository = TaskRepository(database)
    scheduler = TaskScheduler(repository, _FakeSupervisor(), arbiter, state_dir)

    # Reconciler 启动即回收过期租约：同类资源立刻可用
    Reconciler(repository, state_dir, process_alive=lambda pid: False, scheduler=scheduler).run()
    assert arbiter.try_acquire("next-task", ResourceClass.CPU_HEAVY) is not None
