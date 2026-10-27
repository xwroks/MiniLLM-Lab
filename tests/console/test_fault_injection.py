from __future__ import annotations

from llm_lab.console.domain.models import DoctorTaskSpec, TaskState
from llm_lab.console.store.database import Database
from llm_lab.console.store.repositories import TaskRepository
from llm_lab.console.supervisor.reconcile import Reconciler


def test_worker_crash_without_result_never_reports_false_completion(tmp_path):
    database = Database(tmp_path / "state" / "console.sqlite3")
    database.migrate()
    repository = TaskRepository(database)
    task = repository.create(DoctorTaskSpec(), "crash")
    repository.compare_and_set_state(task.id, TaskState.QUEUED, TaskState.RUNNING)
    attempt = repository.create_attempt(task.id)
    repository.set_attempt_process(
        attempt.id, pid=999999, process_identity="gone", started_at="now"
    )

    Reconciler(repository, tmp_path / "state", process_alive=lambda pid: False).run()

    assert repository.get(task.id).state is TaskState.INTERRUPTED
