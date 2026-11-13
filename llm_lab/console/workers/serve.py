"""受监督推理服务 worker。"""

from __future__ import annotations

import socket
import threading
import time
from collections.abc import Callable

from llm_lab.console.domain.models import ServeTaskSpec

from .paths import resolve_config_ref
from .results import WorkerResult
from .train import _checkpoint_path


def _run_supervised(spec: ServeTaskSpec, should_stop, on_ready) -> WorkerResult:
    from llm_lab.api.server import build_server

    checkpoint = _checkpoint_path(spec.checkpoint_id)
    server = build_server(
        str(checkpoint),
        str(resolve_config_ref(spec.config_ref)) if spec.config_ref else None,
        spec.host,
        spec.port,
        spec.max_concurrency,
    )
    thread = threading.Thread(target=server.run, name="MiniLLM-Lab-inference", daemon=True)
    thread.start()
    deadline = time.monotonic() + 120
    while thread.is_alive() and not server.started:
        if time.monotonic() >= deadline:
            server.should_exit = True
            thread.join(timeout=10)
            return WorkerResult("failed", "readiness_timeout", "推理服务启动超时")
        time.sleep(0.05)
    if not server.started:
        return WorkerResult("failed", "serve_failed", "推理服务未能启动")
    on_ready({"url": f"http://{spec.host}:{spec.port}"})
    while thread.is_alive():
        if should_stop():
            server.should_exit = True
            thread.join(timeout=15)
            if thread.is_alive():
                server.force_exit = True
                return WorkerResult("failed", "shutdown_timeout", "推理服务未在期限内停止")
            return WorkerResult("canceled", summary={"url": f"http://{spec.host}:{spec.port}"})
        time.sleep(0.1)
    return WorkerResult("failed", "serve_exited", "推理服务意外退出")


def run_serve_worker(
    spec: ServeTaskSpec,
    *,
    invoke: Callable[[ServeTaskSpec], None] | None = None,
    validate_checkpoint: bool = True,
    should_stop: Callable[[], bool] = lambda: False,
    on_ready: Callable[[dict], None] = lambda payload: None,
) -> WorkerResult:
    if validate_checkpoint and _checkpoint_path(spec.checkpoint_id) is None:
        return WorkerResult("failed", "checkpoint_not_found", "服务 checkpoint 不存在")
    try:
        family = socket.AF_INET6 if spec.host == "::1" else socket.AF_INET
        with socket.socket(family, socket.SOCK_STREAM) as probe:
            probe.bind((spec.host, spec.port))
    except OSError as exc:
        return WorkerResult("failed", "port_in_use", f"端口不可用: {exc}")
    try:
        if invoke is not None:
            invoke(spec)
        else:
            return _run_supervised(spec, should_stop, on_ready)
    except (OSError, RuntimeError, TypeError, ValueError) as exc:
        return WorkerResult("failed", "serve_failed", str(exc))
    return WorkerResult("completed", summary={"url": f"http://{spec.host}:{spec.port}"})
