"""checkpoint 索引、隔离校验和可恢复删除 API。"""

from __future__ import annotations

import json
import subprocess
import sys
from pathlib import Path

from fastapi import APIRouter, HTTPException, Request
from fastapi.responses import JSONResponse

from .artifacts import indexer_for, payload


router = APIRouter()


# 说明：同 api/artifacts.py——scan 与 subprocess.run 都是同步阻塞操作，
# 用 def 路由让 FastAPI 放到线程池执行，避免事件循环被卡死。

@router.get("/checkpoints")
def list_checkpoints(request: Request):
    indexer = indexer_for(request)
    indexer.scan()
    return {"items": [payload(record) for record in indexer.list("checkpoint")]}


@router.post("/checkpoints/{checkpoint_id}/validate")
def validate_checkpoint(checkpoint_id: str, request: Request):
    indexer = indexer_for(request)
    try:
        record = indexer.get(checkpoint_id)
    except KeyError as exc:
        raise HTTPException(status_code=404, detail="checkpoint 不存在") from exc
    completed = subprocess.run(
        [
            sys.executable,
            "-m",
            "llm_lab.console.workers.checkpoint_validate",
            record.canonical_path,
        ],
        cwd=request.app.state.console_runtime.settings.project_root,
        capture_output=True,
        text=True,
        timeout=30,
    )
    if completed.returncode != 0:
        return JSONResponse(
            status_code=422,
            content={"valid": False, "message": completed.stderr[-2000:]},
        )
    return {"valid": True, "metadata": json.loads(completed.stdout)}


@router.delete("/checkpoints/{checkpoint_id}")
async def delete_checkpoint(checkpoint_id: str, request: Request):
    body = await request.json()
    if body.get("confirmation") != "delete":
        raise HTTPException(status_code=422, detail="删除需要精确确认")
    runtime = request.app.state.console_runtime
    indexer = indexer_for(request)
    try:
        record = indexer.get(checkpoint_id)
    except KeyError as exc:
        raise HTTPException(status_code=404, detail="checkpoint 不存在") from exc
    canonical = str(Path(record.canonical_path).resolve(strict=False))
    for task in runtime.repository.list():
        if task.state.value != "paused":
            continue
        result = runtime.repository.latest_attempt_result(task.id) or {}
        referenced = result.get("checkpoint")
        if referenced and str(Path(referenced).resolve(strict=False)) == canonical:
            return JSONResponse(
                status_code=409,
                content={
                    "code": "checkpoint_in_use",
                    "message": "checkpoint 正被暂停任务引用",
                },
            )
    source = Path(record.canonical_path)
    trash = runtime.settings.state_dir / "trash" / "checkpoints"
    trash.mkdir(parents=True, exist_ok=True)
    target = trash / f"{checkpoint_id}-{source.name}"
    source.replace(target)
    indexer.remove(checkpoint_id)
    return {"deleted": True, "recoverable_path": str(target)}
