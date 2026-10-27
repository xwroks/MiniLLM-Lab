"""类型化实验配置的只读、校验与解析 API。"""

from __future__ import annotations

from dataclasses import asdict
from pathlib import Path

import yaml
from fastapi import APIRouter, Request
from fastapi.responses import JSONResponse

from core.config_schema import ExperimentConfig

router = APIRouter()


def _field_errors(message: str) -> list[dict[str, str]]:
    errors = []
    for line in message.splitlines():
        item = line.removeprefix("- ").strip()
        if " 必须" in item or " 只能" in item or " 非法" in item:
            errors.append({"path": item.split(" ", 1)[0], "message": item})
    return errors or [{"path": "config", "message": message}]


def _known_configs(project_root: Path) -> dict[str, Path]:
    candidates = {
        "user": project_root / "user_config.yaml",
        "default": project_root / "llm_lab" / "config" / "default_config.yaml",
    }
    return {name: path for name, path in candidates.items() if path.exists()}


@router.get("/configs")
async def list_configs(request: Request):
    root = request.app.state.console_runtime.settings.project_root
    return {
        "items": [
            {"id": name, "name": path.name, "yaml": path.read_text(encoding="utf-8")}
            for name, path in _known_configs(root).items()
        ]
    }


@router.post("/configs/validate")
async def validate_config(request: Request):
    raw = await request.json()
    try:
        config = ExperimentConfig.from_mapping(raw)
    except (TypeError, ValueError) as exc:
        return JSONResponse(
            status_code=422,
            content={
                "code": "invalid_config",
                "message": "配置校验失败",
                "field_errors": _field_errors(str(exc)),
            },
        )
    return {"valid": True, "config": asdict(config), "fingerprint": config.fingerprint()}


@router.post("/configs/resolve")
async def resolve_config(request: Request):
    # 硬件探测会导入 PyTorch，仅在显式解析请求时加载，保持控制面空闲轻量。
    from core.hardware import detect_hardware
    from llm_lab.runtime import resolve_runtime_plan

    raw = await request.json()
    try:
        config = ExperimentConfig.from_mapping(raw)
        plan = resolve_runtime_plan(config, detect_hardware())
    except (TypeError, ValueError) as exc:
        return JSONResponse(
            status_code=422,
            content={
                "code": "invalid_config",
                "message": str(exc),
                "field_errors": _field_errors(str(exc)),
            },
        )
    return {
        "config": asdict(config),
        "runtime_plan": asdict(plan),
        "sources": {
            "hardware.profile": "user" if config.hardware.profile != "auto" else "hardware",
            "hardware.device": "user" if config.hardware.device != "auto" else "hardware",
        },
        "yaml": yaml.safe_dump(raw, allow_unicode=True, sort_keys=False),
    }
