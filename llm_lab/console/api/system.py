"""控制台系统端点。"""

from __future__ import annotations

from datetime import datetime

from fastapi import APIRouter, Query, Request

router = APIRouter()


@router.get("/health")
async def health():
    return {"status": "ok"}


@router.get("/bootstrap")
async def bootstrap(request: Request):
    runtime = request.app.state.console_runtime
    return {
        "version": 1,
        "protocol_version": 1,
        "capabilities": {
            "task_types": [
                "doctor",
                "prepare",
                "train.pretrain",
                "train.sft",
                "train.dpo",
                "evaluate",
                "generate",
                "serve",
                "benchmark",
            ],
            "websocket": True,
            "gpu_telemetry": runtime.gpu_provider.detect().state,
        },
        "summary": {
            "task_count": len(runtime.repository.list()),
            "max_event_cursor": runtime.repository.max_event_cursor(),
        },
        "runtime": {"model_loaded": False, "cuda_initialized": False},
    }


@router.get("/system/telemetry")
async def telemetry(
    request: Request,
    scope: str = Query(default="host", pattern="^(host|gpu|process|service)$"),
    scope_id: str = "local",
    start: datetime | None = None,
    end: datetime | None = None,
    max_points: int = Query(default=600, ge=1, le=2000),
):
    runtime = request.app.state.console_runtime
    sampling_error = None
    if scope == "gpu":
        try:
            for sample in runtime.gpu_provider.sample():
                runtime.telemetry_repository.insert(sample)
        except Exception as exc:
            # 运行期 NVML/驱动异常不能把监控端点打成 500：保留已有历史样本，
            # 把错误作为字段返回，前端可以显示能力降级。
            sampling_error = f"{type(exc).__name__}: {exc}"
    samples = runtime.telemetry_repository.query(
        scope, scope_id, start=start, end=end, max_points=max_points
    )
    payload = {
        "scope": scope,
        "scope_id": scope_id,
        "capability": runtime.gpu_provider.detect().state if scope == "gpu" else "available",
        "items": [sample.model_dump(mode="json") for sample in samples],
    }
    if sampling_error is not None:
        payload["sampling_error"] = sampling_error
    return payload
