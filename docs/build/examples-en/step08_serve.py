"""
Step 8 example: a minimal inference service (contract / validation / concurrency / health).

Usage:
    uv run python docs/build/examples-en/step08_serve.py

Use FastAPI + TestClient to verify four paths in-process; no real port is opened.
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
    """Concurrency admission: fail fast when no slot is available instead of queueing."""

    def __init__(self, limit: int) -> None:
        self._semaphore = threading.BoundedSemaphore(limit)
        self.limit = limit

    def acquire(self) -> bool:
        return self._semaphore.acquire(blocking=False)

    def release(self) -> None:
        self._semaphore.release()


def generate(prompt: str, max_tokens: int) -> str:
    """Deterministic stand-in: the real implementation swaps in a model + KV cache."""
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
            raise HTTPException(status_code=429, detail="Service is busy; please try again later")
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
    print("  Step 8: Serving")
    print("=" * 62)
    print()

    app = build_app()
    client = TestClient(app)

    # [1] Health check
    health = client.get("/health")
    print(f"[1] /health → {health.status_code} {health.json()}")
    assert health.status_code == 200 and health.json()["status"] == "ok"

    # [2] Normal request
    response = client.post("/v1/chat/completions", json={"prompt": "Hello", "max_tokens": 8})
    payload = response.json()
    print(f"[2] Normal request → {response.status_code} text={payload['text']!r}")
    assert response.status_code == 200
    assert (
        payload["usage"]["total_tokens"]
        == payload["usage"]["prompt_tokens"] + payload["usage"]["completion_tokens"]
    )

    # [3] Parameter validation
    bad = client.post("/v1/chat/completions", json={"prompt": "Hello", "temperature": 3})
    print(f"[3] temperature=3 → {bad.status_code}")
    assert bad.status_code == 422, "Out-of-range parameters should return 422"

    # [4] Concurrency limit
    slots = Slots(1)
    assert slots.acquire() is True
    assert slots.acquire() is False
    slots.release()
    assert slots.acquire() is True
    slots.release()
    print("[4] Concurrency: fail immediately when slots are full; recover after release")

    # [5] Unknown path
    missing = client.get("/nope")
    print(f"[5] /nope → {missing.status_code}")
    assert missing.status_code == 404

    print()
    print("✅ Serving passed: health check, contract, 422, 429 logic, 404")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
