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
        # 默认配置的实际定义在 core/；llm_lab.config 只是再导出层，目录里没有 YAML。
        "default": project_root / "core" / "default_config.yaml",
    }
    return {name: path for name, path in candidates.items() if path.exists()}


def _load_raw(path: Path) -> dict:
    data = yaml.safe_load(path.read_text(encoding="utf-8")) or {}
    if not isinstance(data, dict):
        raise ValueError("配置文件顶层必须是映射")
    return data


def _invalid_response(exc: Exception, message: str = "配置校验失败") -> JSONResponse:
    return JSONResponse(
        status_code=422,
        content={
            "code": "invalid_config",
            "message": message,
            "field_errors": _field_errors(str(exc)),
        },
    )


@router.get("/configs")
async def list_configs(request: Request):
    root = request.app.state.console_runtime.settings.project_root
    return {
        "items": [
            {"id": name, "name": path.name, "yaml": path.read_text(encoding="utf-8")}
            for name, path in _known_configs(root).items()
        ]
    }


def _validate_mapping(raw):
    try:
        config = ExperimentConfig.from_mapping(raw)
    except (TypeError, ValueError) as exc:
        return None, _invalid_response(exc)
    return {"valid": True, "config": asdict(config), "fingerprint": config.fingerprint()}, None


def _resolve_mapping(raw):
    # 硬件探测会导入 PyTorch，仅在显式解析请求时加载，保持控制面空闲轻量。
    from core.hardware import detect_hardware
    from llm_lab.runtime import resolve_runtime_plan

    try:
        config = ExperimentConfig.from_mapping(raw)
        plan = resolve_runtime_plan(config, detect_hardware())
    except (TypeError, ValueError) as exc:
        return None, _invalid_response(exc, str(exc))
    return {
        "config": asdict(config),
        "runtime_plan": asdict(plan),
        "sources": {
            "hardware.profile": "user" if config.hardware.profile != "auto" else "hardware",
            "hardware.device": "user" if config.hardware.device != "auto" else "hardware",
        },
        "yaml": yaml.safe_dump(raw, allow_unicode=True, sort_keys=False),
    }, None


async def _known_config_raw(request: Request, body):
    root = request.app.state.console_runtime.settings.project_root
    config_id = str(body.get("id", "")) if isinstance(body, dict) else ""
    path = _known_configs(root).get(config_id)
    if path is None:
        return None, JSONResponse(
            status_code=404,
            content={"code": "config_not_found", "message": f"未知配置文件: {config_id}"},
        )
    try:
        return _load_raw(path), None
    except (OSError, ValueError) as exc:
        return None, _invalid_response(exc, "配置文件无法读取")


@router.post("/configs/validate")
async def validate_config(request: Request):
    payload, error = _validate_mapping(await request.json())
    return error or payload


@router.post("/configs/resolve")
async def resolve_config(request: Request):
    payload, error = _resolve_mapping(await request.json())
    return error or payload


@router.post("/configs/file/validate")
async def validate_config_file(request: Request):
    raw, error = await _known_config_raw(request, await request.json())
    if error is not None:
        return error
    payload, error = _validate_mapping(raw)
    return error or payload


@router.post("/configs/file/resolve")
async def resolve_config_file(request: Request):
    raw, error = await _known_config_raw(request, await request.json())
    if error is not None:
        return error
    payload, error = _resolve_mapping(raw)
    return error or payload
