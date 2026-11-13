"""MiniLLM-Lab 本地训练控制台 FastAPI 应用。"""

from __future__ import annotations

import asyncio
from contextlib import asynccontextmanager, suppress
from dataclasses import dataclass
from pathlib import Path

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse

from llm_lab.console.alerts import AlertService
from llm_lab.console.api import (
    alerts,
    artifacts,
    checkpoints,
    configs,
    data,
    services,
    system,
    tasks,
    websocket,
)
from llm_lab.console.security import InvalidSession, SessionGuard
from llm_lab.console.static_assets import mount_console_assets
from llm_lab.console.store.database import Database
from llm_lab.console.store.repositories import TaskRepository
from llm_lab.console.store.telemetry import TelemetryRepository
from llm_lab.console.supervisor.processes import ProcessSupervisor
from llm_lab.console.supervisor.reconcile import Reconciler
from llm_lab.console.supervisor.resources import ResourceArbiter
from llm_lab.console.supervisor.scheduler import TaskScheduler
from llm_lab.console.telemetry.gpu import GpuTelemetryProvider
from llm_lab.console.telemetry.host import HostTelemetryProvider
from llm_lab.console.telemetry.service import TelemetryService


@dataclass(frozen=True)
class ConsoleSettings:
    project_root: Path
    state_dir: Path
    host: str
    port: int
    session_token: str
    allowed_origins: set[str]
    allowed_hosts: set[str]


@dataclass
class ConsoleRuntime:
    settings: ConsoleSettings
    repository: TaskRepository
    scheduler: TaskScheduler
    session_guard: SessionGuard
    telemetry_repository: TelemetryRepository
    gpu_provider: GpuTelemetryProvider
    alert_service: AlertService


def create_console_app(settings: ConsoleSettings) -> FastAPI:
    database = Database(settings.state_dir / "console.sqlite3")
    database.migrate()
    repository = TaskRepository(database)
    supervisor = ProcessSupervisor(settings.project_root)
    scheduler = TaskScheduler(
        repository,
        supervisor,
        ResourceArbiter(database),
        settings.state_dir,
    )
    guard = SessionGuard(
        settings.session_token,
        allowed_origins=settings.allowed_origins,
        allowed_hosts=settings.allowed_hosts,
    )
    telemetry_repository = TelemetryRepository(database)
    alert_service = AlertService(database)
    gpu_provider = GpuTelemetryProvider()
    telemetry_service = TelemetryService(
        HostTelemetryProvider(settings.project_root),
        telemetry_repository,
        lambda: bool(scheduler.active),
        on_sample=alert_service.evaluate,
    )

    @asynccontextmanager
    async def lifespan(_app: FastAPI):
        Reconciler(repository, settings.state_dir, scheduler=scheduler).run()
        scheduler_task = asyncio.create_task(scheduler.run())
        telemetry_task = asyncio.create_task(telemetry_service.run())
        try:
            yield
        finally:
            scheduler.stop()
            telemetry_service.stop()
            scheduler_task.cancel()
            telemetry_task.cancel()
            with suppress(asyncio.CancelledError):
                await scheduler_task
            with suppress(asyncio.CancelledError):
                await telemetry_task

    app = FastAPI(title="MiniLLM-Lab Training Console", version="1", lifespan=lifespan)
    app.state.console_runtime = ConsoleRuntime(
        settings,
        repository,
        scheduler,
        guard,
        telemetry_repository,
        gpu_provider,
        alert_service,
    )

    @app.middleware("http")
    async def protect_console_api(request: Request, call_next):
        if request.url.path.startswith("/api/console/v1"):
            try:
                guard.validate(
                    request.headers.get("X-Console-Token")
                    or request.cookies.get("llm_lab_console"),
                    request.headers.get("origin"),
                    request.headers.get("host"),
                    require_origin=request.method not in {"GET", "HEAD", "OPTIONS"},
                )
            except InvalidSession as exc:
                return JSONResponse(
                    status_code=403,
                    content={"code": "invalid_session", "message": str(exc)},
                )
        return await call_next(request)

    app.include_router(system.router, prefix="/api/console/v1")
    app.include_router(tasks.router, prefix="/api/console/v1")
    app.include_router(configs.router, prefix="/api/console/v1")
    app.include_router(data.router, prefix="/api/console/v1")
    app.include_router(artifacts.router, prefix="/api/console/v1")
    app.include_router(checkpoints.router, prefix="/api/console/v1")
    app.include_router(services.router, prefix="/api/console/v1")
    app.include_router(alerts.router, prefix="/api/console/v1")
    app.include_router(websocket.router)
    mount_console_assets(app)
    return app
