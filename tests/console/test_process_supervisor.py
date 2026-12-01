from __future__ import annotations

import json
import sys
import time
from pathlib import Path

import pytest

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


@pytest.mark.skipif(sys.platform != "win32", reason="Windows 进程探测")
def test_windows_process_alive_detects_live_process():
    import subprocess

    from llm_lab.console.supervisor.processes import process_alive

    process = subprocess.Popen([sys.executable, "-c", "import time; time.sleep(30)"])
    try:
        assert process_alive(process.pid) is True
    finally:
        process.kill()
        process.wait(timeout=10)


@pytest.mark.skipif(sys.platform != "win32", reason="Windows 进程探测")
def test_windows_exit_code_259_is_treated_as_dead():
    import subprocess

    from llm_lab.console.supervisor.processes import process_alive

    process = subprocess.Popen([sys.executable, "-c", "import sys; sys.exit(259)"])
    process.wait(timeout=10)
    assert process_alive(process.pid) is False, "退出码 259 不能被误判为仍在运行"


@pytest.mark.skipif(sys.platform == "win32", reason="POSIX EPERM 语义")
def test_posix_permission_denied_means_process_exists(monkeypatch):
    import os

    from llm_lab.console.supervisor.processes import process_alive

    def deny(_pid, _signal):
        raise PermissionError

    monkeypatch.setattr(os, "kill", deny)
    assert process_alive(12345) is True, "EPERM 说明进程存在，只是无权操作"


def test_permission_denied_terminate_returns_false(tmp_path):
    class DeniedApi(FakeProcessApi):
        def terminate(self, pid):
            raise PermissionError(pid)

        def kill(self, pid):
            raise PermissionError(pid)

    identity = ProcessIdentity(pid=42, started_at=100.0, marker="task-x")
    supervisor = ProcessSupervisor(tmp_path, process_api=DeniedApi(identity))
    handle = ProcessHandle(pid=42, started_at=100.0, marker="task-x", attempt_dir=tmp_path)

    assert supervisor.terminate(handle, timeout=0) is False
    assert supervisor.kill_tree(handle) is False


def test_describe_does_not_terminate_the_probed_process():
    import subprocess

    from llm_lab.console.supervisor.processes import _LocalProcessApi

    process = subprocess.Popen([sys.executable, "-c", "import time; time.sleep(30)"])
    try:
        assert _LocalProcessApi().describe(process.pid) is None
        time.sleep(0.1)
        assert process.poll() is None, "describe 只能探测存活，不能杀死被探测进程"
    finally:
        process.kill()
        process.wait(timeout=10)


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


@pytest.mark.skipif(sys.platform == "win32", reason="POSIX session isolation")
def test_worker_starts_in_its_own_session(tmp_path, monkeypatch):
    import llm_lab.console.supervisor.processes as processes

    recorded = {}

    class FakePopen:
        pid = 4242

        def poll(self):
            return None

    def fake_popen(*args, **kwargs):
        recorded.update(kwargs)
        return FakePopen()

    monkeypatch.setattr(processes.subprocess, "Popen", fake_popen)
    supervisor = ProcessSupervisor(tmp_path, process_api=FakeProcessApi(None))
    handle = supervisor.start("task-session", 1, DoctorTaskSpec(), tmp_path / "attempt")
    try:
        assert recorded.get("start_new_session") is True
    finally:
        supervisor._processes.clear()
        supervisor._streams.clear()
        handle.attempt_dir.joinpath("stdout.log").unlink(missing_ok=True)
        handle.attempt_dir.joinpath("stderr.log").unlink(missing_ok=True)
