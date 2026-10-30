"""推理服务的并发准入：立即拒绝、排队超时与默认排队。"""

from __future__ import annotations

import asyncio
import threading

import pytest
from fastapi import HTTPException
from fastapi.testclient import TestClient

from llm_lab.api import create_app
from llm_lab.api.app import _Admission
from llm_lab.inference import GenerationResult


class BlockingEngine:
    """第一条请求会卡住，直到测试释放，用来占满唯一的并发槽位。"""

    def __init__(self) -> None:
        self.started = threading.Event()
        self.release = threading.Event()

    def generate(self, request):
        self.started.set()
        assert self.release.wait(5), "测试没有及时释放阻塞请求"
        return GenerationResult("ok", [1], 1, 1, "stop")


def _post(client: TestClient):
    return client.post(
        "/v1/chat/completions",
        json={"messages": [{"role": "user", "content": "你好"}]},
    )


def test_admission_rejects_immediately_when_full():
    async def scenario():
        semaphore = asyncio.Semaphore(1)
        await semaphore.acquire()
        with pytest.raises(HTTPException) as info:
            await _Admission(semaphore, reject_on_full=True).acquire()
        assert info.value.status_code == 429

    asyncio.run(scenario())


def test_admission_times_out_while_queueing():
    async def scenario():
        semaphore = asyncio.Semaphore(1)
        await semaphore.acquire()
        with pytest.raises(HTTPException) as info:
            await _Admission(semaphore, queue_timeout=0.01).acquire()
        assert info.value.status_code == 429

    asyncio.run(scenario())


def test_app_rejects_occupied_slot_with_429():
    engine = BlockingEngine()
    client = TestClient(create_app(engine, "tiny", reject_on_full=True))
    first: dict[str, object] = {}

    thread = threading.Thread(target=lambda: first.update(result=_post(client)))
    thread.start()
    try:
        assert engine.started.wait(2), "第一条请求没有进入生成"
        assert _post(client).status_code == 429
    finally:
        engine.release.set()
        thread.join(timeout=5)
    assert first["result"].status_code == 200


def test_app_times_out_occupied_slot_with_429():
    engine = BlockingEngine()
    client = TestClient(create_app(engine, "tiny", queue_timeout=0.05))
    first: dict[str, object] = {}

    thread = threading.Thread(target=lambda: first.update(result=_post(client)))
    thread.start()
    try:
        assert engine.started.wait(2), "第一条请求没有进入生成"
        assert _post(client).status_code == 429
    finally:
        engine.release.set()
        thread.join(timeout=5)
    assert first["result"].status_code == 200


def test_app_rejects_invalid_queue_timeout():
    with pytest.raises(ValueError):
        create_app(object(), "tiny", queue_timeout=0)
