"""隔离 worker 进程监督。"""

from __future__ import annotations

import json
import os
import secrets
import signal
import subprocess
import sys
import time
from dataclasses import dataclass
from enum import StrEnum
from pathlib import Path
from typing import Protocol

from llm_lab.console.domain.models import TaskSpec
from llm_lab.console.workers.control import _write_atomic_json


@dataclass(frozen=True)
class ProcessIdentity:
    pid: int
    started_at: float
    marker: str


@dataclass(frozen=True)
class ProcessHandle:
    pid: int
    started_at: float
    marker: str
    attempt_dir: Path


class ProcessStatus(StrEnum):
    RUNNING = "running"
    EXITED = "exited"
    UNOWNED = "unowned"


class ProcessApi(Protocol):
    def describe(self, pid: int) -> ProcessIdentity | None: ...
    def terminate(self, pid: int) -> None: ...
    def kill(self, pid: int) -> None: ...


class _LocalProcessApi:
    def __init__(self):
        self.identities: dict[int, ProcessIdentity] = {}

    def register(self, identity: ProcessIdentity) -> None:
        self.identities[identity.pid] = identity

    def describe(self, pid: int) -> ProcessIdentity | None:
        try:
            os.kill(pid, 0)
        except OSError:
            return None
        return self.identities.get(pid)

    def terminate(self, pid: int) -> None:
        os.kill(pid, signal.SIGTERM)

    def kill(self, pid: int) -> None:
        os.kill(pid, signal.SIGTERM)


class ProcessSupervisor:
    def __init__(
        self,
        project_root: str | Path,
        *,
        process_api: ProcessApi | None = None,
    ):
        self.project_root = Path(project_root).resolve()
        self.process_api = process_api or _LocalProcessApi()
        self._processes: dict[int, subprocess.Popen] = {}
        self._streams: dict[int, tuple[object, object]] = {}

    def start(
        self,
        task_id: str,
        attempt: int,
        spec: TaskSpec,
        attempt_dir: str | Path,
    ) -> ProcessHandle:
        directory = Path(attempt_dir).resolve()
        directory.mkdir(parents=True, exist_ok=False)
        task_path = directory / "task.json"
        _write_atomic_json(
            task_path,
            {
                "task_id": task_id,
                "attempt": attempt,
                "spec": spec.model_dump(mode="json"),
            },
        )
        _write_atomic_json(directory / "control.json", {"revision": 0, "action": "none"})
        stdout = (directory / "stdout.log").open("wb")
        stderr = (directory / "stderr.log").open("wb")
        marker = secrets.token_urlsafe(24)
        environment = os.environ.copy()
        environment["LLM_LAB_WORKER_MARKER"] = marker
        environment["PYTHONIOENCODING"] = "utf-8"
        creation_flags = (
            subprocess.CREATE_NEW_PROCESS_GROUP
            if sys.platform == "win32"
            else 0
        )
        process = subprocess.Popen(
            [
                sys.executable,
                "-m",
                "llm_lab.console.workers.runner",
                "--task",
                str(task_path),
                "--attempt-dir",
                str(directory),
            ],
            cwd=self.project_root,
            stdin=subprocess.DEVNULL,
            stdout=stdout,
            stderr=stderr,
            env=environment,
            creationflags=creation_flags,
        )
        started_at = time.time()
        handle = ProcessHandle(process.pid, started_at, marker, directory)
        self._processes[process.pid] = process
        self._streams[process.pid] = (stdout, stderr)
        register = getattr(self.process_api, "register", None)
        if callable(register):
            register(ProcessIdentity(process.pid, started_at, marker))
        return handle

    def inspect(self, handle: ProcessHandle) -> ProcessStatus:
        process = self._processes.get(handle.pid)
        if process is not None:
            if process.poll() is None:
                return ProcessStatus.RUNNING
            self._close_streams(handle.pid)
            return ProcessStatus.EXITED
        identity = self.process_api.describe(handle.pid)
        if identity is None:
            self._close_streams(handle.pid)
            return ProcessStatus.EXITED
        if (
            identity.marker != handle.marker
            or abs(identity.started_at - handle.started_at) > 1.0
        ):
            return ProcessStatus.UNOWNED
        return ProcessStatus.RUNNING

    def terminate(self, handle: ProcessHandle, timeout: float = 10.0) -> bool:
        if self.inspect(handle) is not ProcessStatus.RUNNING:
            return False
        process = self._processes.get(handle.pid)
        if process is not None:
            process.terminate()
            try:
                process.wait(timeout=timeout)
            except subprocess.TimeoutExpired:
                return False
            finally:
                self._close_streams(handle.pid)
            return True
        self.process_api.terminate(handle.pid)
        return True

    def kill_tree(self, handle: ProcessHandle) -> bool:
        if self.inspect(handle) is not ProcessStatus.RUNNING:
            return False
        process = self._processes.get(handle.pid)
        if process is not None:
            process.kill()
            process.wait(timeout=5)
            self._close_streams(handle.pid)
            return True
        self.process_api.kill(handle.pid)
        return True

    def exit_code(self, handle: ProcessHandle) -> int | None:
        process = self._processes.get(handle.pid)
        return process.poll() if process is not None else None

    def adopt(self, pid: int, marker: str, attempt_dir: Path, started_at: float) -> ProcessHandle:
        handle = ProcessHandle(pid, started_at, marker, attempt_dir)
        register = getattr(self.process_api, "register", None)
        if callable(register):
            register(ProcessIdentity(pid, started_at, marker))
        return handle

    def _close_streams(self, pid: int) -> None:
        streams = self._streams.pop(pid, None)
        if streams:
            for stream in streams:
                stream.close()
