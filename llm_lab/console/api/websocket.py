"""可按 cursor 重放的控制台事件流。"""

from __future__ import annotations

import asyncio
from dataclasses import asdict

from fastapi import APIRouter, WebSocket, WebSocketDisconnect

from llm_lab.console.security import InvalidSession


router = APIRouter()


@router.websocket("/ws/console/v1/events")
async def event_stream(websocket: WebSocket):
    runtime = websocket.app.state.console_runtime
    try:
        runtime.session_guard.validate(
            websocket.query_params.get("token"),
            websocket.headers.get("origin"),
            websocket.headers.get("host"),
        )
    except InvalidSession:
        await websocket.close(code=4403)
        return
    try:
        cursor = max(0, int(websocket.query_params.get("cursor", "0")))
    except ValueError:
        await websocket.close(code=4400)
        return
    await websocket.accept()
    await websocket.send_json(
        {
            "type": "hello",
            "protocol_version": 1,
            "max_cursor": runtime.repository.max_event_cursor(),
        }
    )
    try:
        while True:
            events = runtime.repository.events_after(cursor, limit=500)
            for event in events:
                cursor = event.id
                await websocket.send_json(
                    {"type": "event", "cursor": cursor, "event": asdict(event)}
                )
            await asyncio.sleep(0.1)
    except (WebSocketDisconnect, asyncio.CancelledError):
        return

