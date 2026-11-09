from __future__ import annotations

from concurrent.futures import ThreadPoolExecutor

import pytest

from llm_lab.console.domain.models import DoctorTaskSpec, PrepareTaskSpec, TaskState
from llm_lab.console.store.database import Database
from llm_lab.console.store.repositories import IdempotencyConflict, TaskRepository


def make_repository(tmp_path):
    database = Database(tmp_path / "console.sqlite3")
    database.migrate()
    return TaskRepository(database)


def test_create_task_is_idempotent(tmp_path):
    repository = make_repository(tmp_path)
    first = repository.create(DoctorTaskSpec(), "same-key")
    second = repository.create(DoctorTaskSpec(), "same-key")

    assert first.id == second.id
    assert len(repository.list()) == 1


def test_state_compare_and_set_detects_race(tmp_path):
    repository = make_repository(tmp_path)
    task = repository.create(DoctorTaskSpec(), "key")

    assert repository.compare_and_set_state(task.id, TaskState.QUEUED, TaskState.PREPARING)
    assert not repository.compare_and_set_state(task.id, TaskState.QUEUED, TaskState.RUNNING)
    assert repository.get(task.id).state is TaskState.PREPARING


def test_concurrent_duplicate_key_creates_one_task(tmp_path):
    repository = make_repository(tmp_path)

    with ThreadPoolExecutor(max_workers=2) as pool:
        tasks = list(
            pool.map(
                lambda _index: repository.create(DoctorTaskSpec(), "concurrent-key"),
                range(2),
            )
        )

    assert tasks[0].id == tasks[1].id
    assert len(repository.list()) == 1


def test_event_sequence_is_unique_per_attempt(tmp_path):
    repository = make_repository(tmp_path)
    task = repository.create(DoctorTaskSpec(), "event-key")
    attempt = repository.create_attempt(task.id)

    first = repository.append_event(task.id, attempt.id, 1, "worker.started", "info", {})
    duplicate = repository.append_event(task.id, attempt.id, 1, "worker.started", "info", {})
    following = repository.append_event(task.id, attempt.id, 2, "worker.completed", "info", {})

    assert first.id == duplicate.id
    # 重复事件不能消耗 AUTOINCREMENT id：否则前端游标会出现空洞
    assert following.id == first.id + 1
    assert repository.events_after(0)[0].sequence == 1


def test_idempotency_key_rejects_different_request(tmp_path):
    repository = make_repository(tmp_path)
    repository.create(DoctorTaskSpec(), "same-key")

    with pytest.raises(IdempotencyConflict):
        repository.create(PrepareTaskSpec(), "same-key")
