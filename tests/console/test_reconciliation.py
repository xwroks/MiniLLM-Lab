from __future__ import annotations

import json

from llm_lab.console.domain.models import DoctorTaskSpec, TaskState, TrainTaskSpec
from llm_lab.console.store.database import Database
from llm_lab.console.store.repositories import TaskRepository
from llm_lab.console.supervisor.reconcile import Reconciler


def _setup(tmp_path, spec, state):
    database = Database(tmp_path / "state" / "console.sqlite3")
    database.migrate()
    repository = TaskRepository(database)
    task = repository.create(spec, f"key-{state}")
    repository.compare_and_set_state(task.id, TaskState.QUEUED, state)
    attempt = repository.create_attempt(task.id)
    repository.set_attempt_process(attempt.id, pid=42, process_identity="marker", started_at="now")
    attempt_dir = tmp_path / "state" / "attempts" / task.id / "attempt-1"
    attempt_dir.mkdir(parents=True)
    return repository, task, attempt_dir


def test_live_owned_process_with_stale_heartbeat_is_adopted_not_killed(tmp_path):
    repository, task, attempt_dir = _setup(tmp_path, DoctorTaskSpec(), TaskState.RUNNING)
    (attempt_dir / "heartbeat.json").write_text(
        json.dumps({"pid": 42, "marker": "marker", "updated_at": 1}), encoding="utf-8"
    )
    reconciler = Reconciler(repository, tmp_path / "state", process_alive=lambda pid: True)

    report = reconciler.run()

    assert report.for_task(task.id).decision == "adopted"
    assert repository.get(task.id).state is TaskState.RUNNING


def test_missing_process_without_result_is_interrupted(tmp_path):
    repository, task, _ = _setup(tmp_path, DoctorTaskSpec(), TaskState.RUNNING)

    report = Reconciler(repository, tmp_path / "state", process_alive=lambda pid: False).run()

    assert report.for_task(task.id).decision == "interrupted"
    assert repository.get(task.id).state is TaskState.INTERRUPTED


def test_pause_result_wins_over_missing_process(tmp_path):
    repository, task, attempt_dir = _setup(
        tmp_path, TrainTaskSpec(type="train.pretrain"), TaskState.PAUSING
    )
    (attempt_dir / "result.json").write_text(
        json.dumps({"status": "paused", "checkpoint": "latest.pth"}), encoding="utf-8"
    )

    report = Reconciler(repository, tmp_path / "state", process_alive=lambda pid: False).run()

    assert report.for_task(task.id).decision == "paused"
    assert repository.get(task.id).state is TaskState.PAUSED


def test_canceled_result_maps_to_canceled_not_interrupted(tmp_path):
    repository, task, attempt_dir = _setup(tmp_path, DoctorTaskSpec(), TaskState.CANCELING)
    (attempt_dir / "result.json").write_text(json.dumps({"status": "canceled"}), encoding="utf-8")

    report = Reconciler(repository, tmp_path / "state", process_alive=lambda pid: False).run()

    assert report.for_task(task.id).decision == "canceled"
    assert repository.get(task.id).state is TaskState.CANCELED
