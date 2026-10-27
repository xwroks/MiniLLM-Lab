"""告警查询与确认接口。"""

from __future__ import annotations

from dataclasses import asdict

from fastapi import APIRouter, Request

router = APIRouter()


@router.get("/alerts")
async def list_alerts(request: Request):
    service = request.app.state.console_runtime.alert_service
    return {"items": [asdict(alert) for alert in service.list()]}
