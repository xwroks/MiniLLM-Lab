"""隔离 worker 进程监督。"""

from __future__ import annotations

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


def _windows_process_alive(pid: int) -> bool:
    """用 OpenProcess + WaitForSingleObject(0) 探测 PID，绝不向它发送信号。

    不能依赖 GetExitCodeProcess == STILL_ACTIVE：进程以退出码 259 结束时
    同样会得到 STILL_ACTIVE。等待句柄超时（WAIT_TIMEOUT）才是可靠的存活信号。
    """
    import ctypes
    from ctypes import wintypes

    process_query_limited_information = 0x1000
    synchronize = 0x00100000
    wait_timeout = 0x102
    error_access_denied = 5
    kernel32 = ctypes.WinDLL("kernel32", use_last_error=True)
    kernel32.OpenProcess.argtypes = [wintypes.DWORD, wintypes.BOOL, wintypes.DWORD]
    kernel32.OpenProcess.restype = wintypes.HANDLE
    kernel32.WaitForSingleObject.argtypes = [wintypes.HANDLE, wintypes.DWORD]
    kernel32.WaitForSingleObject.restype = wintypes.DWORD
    kernel32.CloseHandle.argtypes = [wintypes.HANDLE]
    kernel32.CloseHandle.restype = wintypes.BOOL
    handle = kernel32.OpenProcess(process_query_limited_information | synchronize, False, pid)
    if not handle:
        # 进程存在但不属于当前用户时同样算存活。
        return ctypes.get_last_error() == error_access_denied
    try:
        # 不能只看 GetExitCodeProcess == STILL_ACTIVE(259)：进程真的以
        # 259 退出时也会返回这个值。WaitForSingleObject(0) 直接判断句柄
        # 是否仍处于未触发状态，不会与退出码混淆。
        return kernel32.WaitForSingleObject(handle, 0) == wait_timeout
    finally:
        kernel32.CloseHandle(handle)


def process_alive(pid: int) -> bool:
    """探测 PID 是否存活。

    Windows 上 ``os.kill(pid, 0)`` 不是探测：CPython 会直接调用
    TerminateProcess，把 worker 杀掉。因此 Windows 必须走 OpenProcess。
    """
    if pid <= 0:
        return False
    if sys.platform == "win32":
        return _windows_process_alive(pid)
    try:
        os.kill(pid, 0)
    except PermissionError:
        # 进程存在，只是属于其他用户；与 Windows 的 ACCESS_DENIED 保持一致。
        return True
    except OSError:
        return False
    return True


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
        if not process_alive(pid):
            # 进程已退出：顺手清掉身份记录，避免长期运行后只增不减。
            self.identities.pop(pid, None)
            return None
        return self.identities.get(pid)

    def unregister(self, pid: int) -> None:
        self.identities.pop(pid, None)

    def terminate(self, pid: int) -> None:
        os.kill(pid, signal.SIGTERM)

    def kill(self, pid: int) -> None:
        # 硬杀必须与 terminate(SIGTERM)区分开:能捕获/忽略 SIGTERM 的
        # worker 会让 kill_tree 假装成功实际杀不死(表现为租约看门狗失效)。
        # Windows 的 signal 模块没有 SIGKILL;os.kill(非 CTRL_* 信号)
        # 底层就是 TerminateProcess,信号值只充当退出码,等价硬杀。
        code = 9 if sys.platform == "win32" else signal.SIGKILL
        os.kill(pid, code)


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
        self._exit_codes: dict[int, int | None] = {}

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
        popen_kwargs: dict = {}
        if sys.platform == "win32":
            popen_kwargs["creationflags"] = subprocess.CREATE_NEW_PROCESS_GROUP
        else:
            # 独立 session：控制台终端 Ctrl-C 不会把同进程组的 worker
            # 一起打进 KeyboardInterrupt（否则训练会被记成 failed）。
            popen_kwargs["start_new_session"] = True
        try:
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
                **popen_kwargs,
            )
        except BaseException:
            # Popen 抛异常时尚未登记进 _streams,句柄只能在这里收
            stdout.close()
            stderr.close()
            raise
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
            code = process.poll()
            if code is None:
                return ProcessStatus.RUNNING
            # 退出码要留到 finish_attempt 读取，但 Popen 对象本身不能永久驻留。
            self._exit_codes[handle.pid] = code
            self._processes.pop(handle.pid, None)
            self._close_streams(handle.pid)
            return ProcessStatus.EXITED
        identity = self.process_api.describe(handle.pid)
        if identity is None:
            self._close_streams(handle.pid)
            return ProcessStatus.EXITED
        if identity.marker != handle.marker or abs(identity.started_at - handle.started_at) > 1.0:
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
            self._exit_codes[handle.pid] = process.returncode
            self._processes.pop(handle.pid, None)
            return True
        try:
            self.process_api.terminate(handle.pid)
        except PermissionError:
            # 能证明存活但无权发信号：交给调用方决定是否标记失败，
            # 不能让异常穿透看门狗/API。
            return False
        return True

    def kill_tree(self, handle: ProcessHandle) -> bool:
        if self.inspect(handle) is not ProcessStatus.RUNNING:
            return False
        process = self._processes.get(handle.pid)
        if process is not None:
            process.kill()
            try:
                process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                # 硬杀后等待超时极罕见( OS 级异常);先收流再上报失败,
                # 让调用方(看门狗)下一 tick 仍有机会重试
                self._close_streams(handle.pid)
                return False
            self._exit_codes[handle.pid] = process.returncode
            self._processes.pop(handle.pid, None)
            self._close_streams(handle.pid)
            return True
        try:
            self.process_api.kill(handle.pid)
        except PermissionError:
            return False
        return True

    def exit_code(self, handle: ProcessHandle) -> int | None:
        if handle.pid in self._exit_codes:
            return self._exit_codes[handle.pid]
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
        unregister = getattr(self.process_api, "unregister", None)
        if callable(unregister):
            unregister(pid)
