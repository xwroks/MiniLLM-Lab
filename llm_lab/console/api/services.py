"""受监督本地推理服务视图与停止 API。"""

from __future__ import annotations

import asyncio

from fastapi import APIRouter, HTTPException, Request

from llm_lab.console.domain.models import TaskState
from llm_lab.console.workers.control import ControlFile

router = APIRouter()


@router.get("/services")
async def list_services(request: Request):
    repository = request.app.state.console_runtime.repository
    items = []
    for task in repository.list():
        if task.type != "serve":
            continue
        spec = task.spec
        items.append(
            {
                "id": task.id,
                "state": task.state.value,
                "url": f"http://{spec['host']}:{spec['port']}",
                "checkpoint_id": spec["checkpoint_id"],
                "max_concurrency": spec["max_concurrency"],
            }
        )
    return {"items": items}


@router.post("/services/{task_id}/stop")
async def stop_service(task_id: str, request: Request):
    runtime = request.app.state.console_runtime
    try:
        task = runtime.repository.get(task_id)
    except KeyError as exc:
        raise HTTPException(status_code=404, detail="服务任务不存在") from exc
    if task.type != "serve" or task.state is not TaskState.RUNNING:
        raise HTTPException(status_code=409, detail="服务当前不可停止")
    attempt = runtime.repository.latest_attempt(task.id)
    if attempt is None:
        raise HTTPException(status_code=409, detail="服务缺少活动 attempt")
    if not runtime.repository.compare_and_set_state(
        task.id, TaskState.RUNNING, TaskState.CANCELING
    ):
        raise HTTPException(status_code=409, detail="服务状态已变化")
    revision = runtime.repository.append_action(task.id, attempt.id, "terminate")
    attempt_dir = (
        runtime.settings.state_dir / "attempts" / task.id / f"attempt-{attempt.attempt_no}"
    )
    try:
        await asyncio.to_thread(
            ControlFile(attempt_dir / "control.json").request, "terminate", revision
        )
    except ValueError as exc:
        raise HTTPException(status_code=409, detail="动作已被更新的操作覆盖，请刷新后重试") from exc
    return {"id": task.id, "state": "canceling"}
