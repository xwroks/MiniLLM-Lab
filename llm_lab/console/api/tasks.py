"""任务 REST API。"""

from __future__ import annotations

import asyncio
from dataclasses import asdict

from fastapi import APIRouter, Header, HTTPException, Query, Request, status
from pydantic import TypeAdapter, ValidationError

from llm_lab.console.domain.models import TaskAction, TaskSpec
from llm_lab.console.domain.state_machine import IllegalTransition, allowed_actions, transition
from llm_lab.console.store.repositories import IdempotencyConflict
from llm_lab.console.workers.control import ControlFile

router = APIRouter()


def _task_payload(task) -> dict:
    payload = asdict(task)
    payload["state"] = task.state.value
    payload["allowed_actions"] = sorted(
        action.value for action in allowed_actions(task.state, task.type)
    )
    return payload


def _event_payload(event) -> dict:
    payload = asdict(event)
    return payload


@router.get("/tasks")
async def list_tasks(request: Request):
    repository = request.app.state.console_runtime.repository
    return {"items": [_task_payload(task) for task in repository.list()]}


@router.post("/tasks", status_code=status.HTTP_201_CREATED)
async def create_task(
    request: Request,
    idempotency_key: str = Header(alias="Idempotency-Key"),
):
    try:
        body = await request.json()
        spec = TypeAdapter(TaskSpec).validate_python(body)
    except (ValidationError, ValueError) as exc:
        raise HTTPException(status_code=422, detail=str(exc)) from exc
    repository = request.app.state.console_runtime.repository
    try:
        task = repository.create(spec, idempotency_key)
    except IdempotencyConflict as exc:
        raise HTTPException(status_code=409, detail=str(exc)) from exc
    except ValueError as exc:
        # 空白 Idempotency-Key 属于请求本身的错误,不是服务端故障
        raise HTTPException(status_code=422, detail=str(exc)) from exc
    return _task_payload(task)


@router.get("/tasks/{task_id}")
async def task_detail(task_id: str, request: Request):
    repository = request.app.state.console_runtime.repository
    try:
        return _task_payload(repository.get(task_id))
    except KeyError as exc:
        raise HTTPException(status_code=404, detail="任务不存在") from exc


@router.post("/tasks/{task_id}/actions")
async def task_action(task_id: str, request: Request):
    runtime = request.app.state.console_runtime
    repository = runtime.repository
    try:
        task = repository.get(task_id)
    except KeyError as exc:
        raise HTTPException(status_code=404, detail="任务不存在") from exc
    try:
        body = await request.json()
        action = TaskAction(body["action"])
    except (KeyError, TypeError) as exc:
        raise HTTPException(status_code=422, detail='请求体需要 {"action": "<动作名>"}') from exc
    except ValueError as exc:
        # 未知动作名:请求非法,而不是任务不存在/冲突
        raise HTTPException(status_code=422, detail=f"未知动作: {exc}") from exc
    if action is TaskAction.FORCE_TERMINATE and body.get("confirmation") != "force_terminate":
        # 确认字段缺失/写错是请求体不合法(422),不是任务状态冲突(409);
        # 与 DELETE /checkpoints/{id} 的确认语义保持一致
        raise HTTPException(status_code=422, detail="强制终止需要精确确认")
    if action not in allowed_actions(task.state, task.type):
        # transition 只认识「状态 + 动作」，不认识任务类型；这里必须用
        # allowed_actions 再过滤一次，避免对 doctor/evaluate 等非训练任务
        # 下发 PAUSE/RESUME 后被看门狗误杀。
        raise HTTPException(
            status_code=409,
            detail=f"{task.state.value} 的 {task.type} 任务不允许执行 {action.value}",
        )
    try:
        target = transition(task.state, action)
    except (ValueError, IllegalTransition) as exc:
        raise HTTPException(status_code=409, detail=str(exc)) from exc
    if not repository.compare_and_set_state(task.id, task.state, target):
        raise HTTPException(status_code=409, detail="任务状态已变化，请刷新")
    attempt = repository.latest_attempt(task.id)
    revision = repository.append_action(task.id, attempt.id if attempt else None, action.value)
    if attempt is not None:
        attempt_dir = (
            runtime.settings.state_dir / "attempts" / task.id / f"attempt-{attempt.attempt_no}"
        )
        try:
            await asyncio.to_thread(
                ControlFile(attempt_dir / "control.json").request, action.value, revision
            )
        except ValueError as exc:
            # 并发动作可能已写入更高 revision；状态已提交，让客户端刷新后重试。
            raise HTTPException(
                status_code=409, detail="动作已被更新的操作覆盖，请刷新后重试"
            ) from exc
    if action is TaskAction.FORCE_TERMINATE:
        runtime.scheduler.force_terminate(task.id)
    return _task_payload(repository.get(task.id))


@router.get("/tasks/{task_id}/events")
async def task_events(
    task_id: str,
    request: Request,
    cursor: int = Query(default=0, ge=0),
    limit: int = Query(default=1000, ge=1, le=5000),
):
    repository = request.app.state.console_runtime.repository
    try:
        repository.get(task_id)
    except KeyError as exc:
        raise HTTPException(status_code=404, detail="任务不存在") from exc
    events = repository.task_events_after(task_id, cursor, limit)
    return {
        "items": [_event_payload(event) for event in events],
        "next_cursor": events[-1].id if events else cursor,
    }


@router.get("/tasks/{task_id}/logs")
async def task_logs(
    task_id: str,
    request: Request,
    stream: str = Query(default="stdout", pattern="^(stdout|stderr)$"),
    offset: int = Query(default=0, ge=0),
    limit: int = Query(default=65536, ge=1, le=1048576),
):
    runtime = request.app.state.console_runtime
    attempt = runtime.repository.latest_attempt(task_id)
    if attempt is None:
        return {"text": "", "next_offset": offset, "eof": True}
    path = (
        runtime.settings.state_dir
        / "attempts"
        / task_id
        / f"attempt-{attempt.attempt_no}"
        / f"{stream}.log"
    )
    if not path.exists():
        return {"text": "", "next_offset": offset, "eof": True}
    with path.open("rb") as handle:
        handle.seek(offset)
        data = handle.read(limit)
    return {
        "text": data.decode("utf-8", errors="replace"),
        "next_offset": offset + len(data),
        "eof": len(data) < limit,
    }
