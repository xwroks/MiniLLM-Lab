"""预处理数据 manifest 的安全只读索引。"""

from __future__ import annotations

from dataclasses import asdict
from pathlib import Path

from fastapi import APIRouter, HTTPException, Request

from llm_lab.data.manifest import DataManifest


router = APIRouter()


def _manifests(project_root: Path) -> list[Path]:
    processed = project_root / "data" / "processed"
    return sorted(processed.glob("*_meta.json")) if processed.exists() else []


def _manifest_item(path: Path) -> dict:
    try:
        manifest = DataManifest.load(path)
    except ValueError as exc:
        return {"id": path.stem, "name": path.name, "valid": False, "error": str(exc)}
    return {"id": path.stem, "name": path.name, "valid": True, **asdict(manifest)}


@router.get("/data")
async def list_data(request: Request):
    root = request.app.state.console_runtime.settings.project_root
    return {"items": [_manifest_item(path) for path in _manifests(root)]}


@router.get("/data/{manifest_id}")
async def data_detail(manifest_id: str, request: Request):
    root = request.app.state.console_runtime.settings.project_root
    for path in _manifests(root):
        if path.stem == manifest_id:
            return _manifest_item(path)
    raise HTTPException(status_code=404, detail="数据 manifest 不存在")

