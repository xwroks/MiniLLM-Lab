"""
Lab 38: 服务化

实验目标：
- 用 FastAPI 定义最小推理接口：健康检查、请求契约、错误码
- 用并发闸门在超限时返回 429，而不是无限排队
- 用进程内测试客户端覆盖正常 / 参数错误 / 超限 / 404

用法：
    uv run python labs/38_serving.py
"""

import threading

from _common import banner, check, configure_console_output, expect, key_points, next_step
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
    def __init__(self, limit: int) -> None:
        self._semaphore = threading.BoundedSemaphore(limit)
        self.limit = limit

    def acquire(self) -> bool:
        return self._semaphore.acquire(blocking=False)

    def release(self) -> None:
        self._semaphore.release()


def generate(prompt: str, max_tokens: int) -> str:
    return f"[demo] {prompt}".strip()[: max_tokens * 4]


def build_app(limit: int = MAX_INFLIGHT) -> FastAPI:
    app = FastAPI(title="minilab", version=VERSION)
    slots = Slots(limit)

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


def main():
    configure_console_output()
    banner("Lab 38: 服务化")
    print("服务层要回答四件事：契约、校验、并发、健康。")
    print()

    client = TestClient(build_app())

    health = client.get("/health")
    print(f"[1] /health → {health.status_code} {health.json()}")
    check(health.status_code == 200, "健康检查返回 200")

    response = client.post("/v1/chat/completions", json={"prompt": "你好", "max_tokens": 8})
    payload = response.json()
    print(f"[2] 正常请求 → {response.status_code} text={payload['text']!r}")
    check(response.status_code == 200, "正常请求返回 200")
    check(
        payload["usage"]["total_tokens"]
        == payload["usage"]["prompt_tokens"] + payload["usage"]["completion_tokens"],
        "usage 三项自洽",
    )

    bad = client.post("/v1/chat/completions", json={"prompt": "你好", "temperature": 3})
    print(f"[3] temperature=3 → {bad.status_code}")
    check(bad.status_code == 422, "越界参数返回 422")

    slots = Slots(1)
    check(slots.acquire() and not slots.acquire(), "槽位占满时快速失败")
    slots.release()
    check(slots.acquire(), "释放后可以重新获得槽位")
    slots.release()

    missing = client.get("/nope")
    print(f"[4] /nope → {missing.status_code}")
    check(missing.status_code == 404, "未知路径返回 404")

    expect(
        [
            "健康检查 200，且不依赖模型加载",
            "正常请求 200，usage 三项自洽",
            "越界参数 422，而不是 500",
            "槽位占满返回 429，未知路径 404",
        ]
    )
    key_points(
        [
            "4xx 是客户端问题（422 参数），429 是资源不足，500 是服务内部错误",
            "并发控制要快速失败，不要无限排队",
            "健康检查不能做重活",
            "先定契约，再换生成实现",
        ]
    )
    print()
    next_step("跑 labs/39_control_plane.py，把任务与状态管起来")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `MAX_INFLIGHT` 从 `2` 改成 `1`"""
EXPECT = """并发上限收紧，槽位检查仍能稳定复现"""
