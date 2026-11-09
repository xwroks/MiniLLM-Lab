from __future__ import annotations

import json
import time
from pathlib import Path

from llm_lab.console.domain.models import DoctorTaskSpec
from llm_lab.console.supervisor.processes import (
    ProcessHandle,
    ProcessIdentity,
    ProcessStatus,
    ProcessSupervisor,
)
from llm_lab.console.workers.event_io import JsonlEventReader

PROJECT_ROOT = Path(__file__).resolve().parents[2]


class FakeProcessApi:
    def __init__(self, identity):
        self.identity = identity
        self.killed = []

    def describe(self, _pid):
        return self.identity

    def terminate(self, pid):
        self.killed.append(("terminate", pid))

    def kill(self, pid):
        self.killed.append(("kill", pid))


def test_process_with_same_pid_but_wrong_identity_is_not_adopted(tmp_path):
    process_api = FakeProcessApi(ProcessIdentity(pid=42, started_at=200.0, marker="other"))
    supervisor = ProcessSupervisor(tmp_path, process_api=process_api)
    handle = ProcessHandle(
        pid=42,
        started_at=100.0,
        marker="task-x",
        attempt_dir=tmp_path,
    )

    status = supervisor.inspect(handle)

    assert status is ProcessStatus.UNOWNED
    supervisor.terminate(handle, timeout=0)
    assert process_api.killed == []


def test_doctor_worker_writes_result_and_events(tmp_path):
    supervisor = ProcessSupervisor(PROJECT_ROOT)
    handle = supervisor.start("task-doctor", 1, DoctorTaskSpec(), tmp_path / "attempt")

    deadline = time.monotonic() + 20
    while supervisor.inspect(handle) is ProcessStatus.RUNNING:
        if time.monotonic() >= deadline:
            supervisor.kill_tree(handle)
            raise AssertionError("doctor worker 未在 20 秒内结束")
        time.sleep(0.05)

    result = json.loads((handle.attempt_dir / "result.json").read_text(encoding="utf-8"))
    events = JsonlEventReader(handle.attempt_dir / "events.jsonl").read_from(0)
    assert result["status"] == "completed"
    assert [event.event_type for event in events.events] == [
        "worker.started",
        "worker.completed",
    ]
    # 进程退出后不能把 Popen 对象永久留在 _processes 里，但退出码还要能读到
    assert handle.pid not in supervisor._processes
    assert supervisor.exit_code(handle) == 0
