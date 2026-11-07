"""
第 8 步示例：最小推理服务（契约 / 校验 / 并发 / 健康）。

运行：
    uv run python docs/build/examples/step08_serve.py

用 FastAPI + TestClient 在进程内验证四条路径，不需要真的起端口。
"""

from __future__ import annotations

import threading

from fastapi import FastAPI, HTTPException
from fastapi.testclient import TestClient
from pydantic import BaseModel, Field

MAX_INFLIGHT = 2
VERSION = "0.1.0"


class ChatRequest(BaseModel):
    prompt: str = Field(min_length=1)
    max_tokens: int = Field(default=16, ge=1, le=256)
    temperature: float = Field(default=0.7, ge=0.0, le=2.0)


class Usage(BaseModel):
    prompt_tokens: int
    completion_tokens: int
    total_tokens: int


class ChatResponse(BaseModel):
    text: str
    usage: Usage


class Slots:
    """并发准入：拿不到槽位就快速失败，而不是排队。"""

    def __init__(self, limit: int) -> None:
        self._semaphore = threading.BoundedSemaphore(limit)
        self.limit = limit

    def acquire(self) -> bool:
        return self._semaphore.acquire(blocking=False)

    def release(self) -> None:
        self._semaphore.release()


def generate(prompt: str, max_tokens: int) -> str:
    """确定性替身：真实实现会换成模型 + KV cache。"""
    text = f"[demo] {prompt}".strip()
    return text[: max_tokens * 4]


def build_app(max_inflight: int = MAX_INFLIGHT) -> FastAPI:
    app = FastAPI(title="minilab", version=VERSION)
    slots = Slots(max_inflight)

    @app.get("/health")
    def health() -> dict:
        return {"status": "ok", "version": VERSION, "max_inflight": slots.limit}

    @app.post("/v1/chat/completions", response_model=ChatResponse)
    def chat(request: ChatRequest) -> ChatResponse:
        if not slots.acquire():
            raise HTTPException(status_code=429, detail="服务繁忙，请稍后重试")
        try:
            text = generate(request.prompt, request.max_tokens)
            prompt_tokens = len(request.prompt)
            completion_tokens = len(text)
            return ChatResponse(
                text=text,
                usage=Usage(
                    prompt_tokens=prompt_tokens,
                    completion_tokens=completion_tokens,
                    total_tokens=prompt_tokens + completion_tokens,
                ),
            )
        finally:
            slots.release()

    return app


def main() -> int:
    print("=" * 62)
    print("  第 8 步：服务化")
    print("=" * 62)
    print()

    app = build_app()
    client = TestClient(app)

    # [1] 健康检查
    health = client.get("/health")
    print(f"[1] /health → {health.status_code} {health.json()}")
    assert health.status_code == 200 and health.json()["status"] == "ok"

    # [2] 正常请求
    response = client.post("/v1/chat/completions", json={"prompt": "你好", "max_tokens": 8})
    payload = response.json()
    print(f"[2] 正常请求 → {response.status_code} text={payload['text']!r}")
    assert response.status_code == 200
    assert (
        payload["usage"]["total_tokens"]
        == payload["usage"]["prompt_tokens"] + payload["usage"]["completion_tokens"]
    )

    # [3] 参数校验
    bad = client.post("/v1/chat/completions", json={"prompt": "你好", "temperature": 3})
    print(f"[3] temperature=3 → {bad.status_code}")
    assert bad.status_code == 422, "越界参数应返回 422"

    # [4] 并发超限
    slots = Slots(1)
    assert slots.acquire() is True
    assert slots.acquire() is False
    slots.release()
    assert slots.acquire() is True
    slots.release()
    print("[4] 并发：占满槽位后立即失败，释放后恢复")

    # [5] 未知路径
    missing = client.get("/nope")
    print(f"[5] /nope → {missing.status_code}")
    assert missing.status_code == 404

    print()
    print("✅ 服务化通过：健康检查、契约、422、429 逻辑、404")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
