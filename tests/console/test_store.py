from __future__ import annotations

from concurrent.futures import ThreadPoolExecutor

from llm_lab.console.domain.models import DoctorTaskSpec, TaskState
from llm_lab.console.store.database import Database
from llm_lab.console.store.repositories import TaskRepository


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

    assert repository.compare_and_set_state(
        task.id, TaskState.QUEUED, TaskState.PREPARING
    )
    assert not repository.compare_and_set_state(
        task.id, TaskState.QUEUED, TaskState.RUNNING
    )
    assert repository.get(task.id).state is TaskState.PREPARING


def test_concurrent_duplicate_key_creates_one_task(tmp_path):
    repository = make_repository(tmp_path)

    with ThreadPoolExecutor(max_workers=2) as pool:
        tasks = list(
            pool.map(
                lambda _index: repository.create(
                    DoctorTaskSpec(), "concurrent-key"
                ),
                range(2),
            )
        )

    assert tasks[0].id == tasks[1].id
    assert len(repository.list()) == 1


def test_event_sequence_is_unique_per_attempt(tmp_path):
    repository = make_repository(tmp_path)
    task = repository.create(DoctorTaskSpec(), "event-key")
    attempt = repository.create_attempt(task.id)

    first = repository.append_event(
        task.id, attempt.id, 1, "worker.started", "info", {}
    )
    duplicate = repository.append_event(
        task.id, attempt.id, 1, "worker.started", "info", {}
    )

    assert first.id == duplicate.id
    assert repository.events_after(0)[0].sequence == 1
