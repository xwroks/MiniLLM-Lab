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


def _checkpoint_payload(record, root: Path) -> dict:
    """checkpoint 列表项：补一个相对于 checkpoints/ 的路径。

    前端此前把 ``name``（basename）当 id 回传，导致
    ``checkpoints/pretrain_state/latest.pth`` 这类嵌套文件解析成
    ``checkpoints/latest.pth``，任务直接失败；同时多个同名 latest.pth
    在下拉框里无法区分。
    """
    value = payload(record)
    try:
        value["relative_path"] = Path(record.canonical_path).relative_to(root).as_posix()
    except ValueError:
        value["relative_path"] = None
    return value


@router.get("/checkpoints")
def list_checkpoints(request: Request):
    runtime = request.app.state.console_runtime
    root = (runtime.settings.project_root / "checkpoints").resolve(strict=False)
    indexer = indexer_for(request)
    indexer.scan()
    return {
        "items": [
            _checkpoint_payload(record, root)
            for record in indexer.list("checkpoint")
            if indexer.is_allowed(record)
        ]
    }


@router.post("/checkpoints/{checkpoint_id}/validate")
def validate_checkpoint(checkpoint_id: str, request: Request):
    indexer = indexer_for(request)
    try:
        record = indexer.get(checkpoint_id)
    except KeyError as exc:
        raise HTTPException(status_code=404, detail="checkpoint 不存在") from exc
    if not indexer.is_allowed(record) or not Path(record.canonical_path).is_file():
        raise HTTPException(status_code=404, detail="checkpoint 已被删除或移动")
    try:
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
    except subprocess.TimeoutExpired:
        return JSONResponse(
            status_code=422,
            content={"valid": False, "message": "checkpoint 校验超时"},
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
    if not indexer.is_allowed(record):
        raise HTTPException(status_code=404, detail="checkpoint 不存在")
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
    if not source.is_file():
        indexer.remove(checkpoint_id)
        raise HTTPException(status_code=404, detail="checkpoint 已被删除或移动")
    trash = runtime.settings.state_dir / "trash" / "checkpoints"
    trash.mkdir(parents=True, exist_ok=True)
    target = trash / f"{checkpoint_id}-{source.name}"
    try:
        source.replace(target)
    except FileNotFoundError as exc:
        indexer.remove(checkpoint_id)
        raise HTTPException(status_code=404, detail="checkpoint 已被删除或移动") from exc
    indexer.remove(checkpoint_id)
    return {"deleted": True, "recoverable_path": str(target)}
