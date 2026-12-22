"""受控并发的 OpenAI Chat Completions 子集。"""

import asyncio
import json
import logging
import time
import uuid

from fastapi import FastAPI, HTTPException
from fastapi.responses import HTMLResponse, StreamingResponse

from llm_lab import __version__
from llm_lab.inference import GenerationRequest

from .schemas import ChatCompletionRequest
from .ui import WEB_UI_HTML

LOGGER = logging.getLogger(__name__)
_END = object()


def _next_or_end(iterator):
    try:
        return next(iterator)
    except StopIteration:
        return _END


def _sse(payload) -> str:
    if isinstance(payload, str):
        return f"data: {payload}\n\n"
    return f"data: {json.dumps(payload, ensure_ascii=False, separators=(',', ':'))}\n\n"


class _Admission:
    """并发准入：可立即拒绝（429），也可只等待有限时间（超时 429）。"""

    def __init__(
        self,
        semaphore: asyncio.Semaphore,
        reject_on_full: bool = False,
        queue_timeout: float | None = None,
    ) -> None:
        self.semaphore = semaphore
        self.reject_on_full = reject_on_full
        self.queue_timeout = queue_timeout
        self.acquired = False

    async def acquire(self) -> None:
        if self.reject_on_full and self.semaphore.locked():
            raise HTTPException(status_code=429, detail="服务繁忙，请稍后重试")
        if self.queue_timeout is None:
            await self.semaphore.acquire()
        else:
            try:
                await asyncio.wait_for(self.semaphore.acquire(), timeout=self.queue_timeout)
            except asyncio.TimeoutError:
                raise HTTPException(status_code=429, detail="服务繁忙，请稍后重试") from None
        self.acquired = True

    def release(self) -> None:
        if self.acquired:
            self.semaphore.release()
            self.acquired = False


def create_app(
    engine,
    model_name: str,
    max_concurrency: int = 1,
    *,
    reject_on_full: bool = False,
    queue_timeout: float | None = None,
) -> FastAPI:
    """创建 OpenAI 兼容的推理服务（Chat Completions + 流式）。"""
    if max_concurrency <= 0:
        raise ValueError("max_concurrency 必须大于 0")
    if queue_timeout is not None and queue_timeout <= 0:
        raise ValueError("queue_timeout 必须大于 0 或为 None")
    app = FastAPI(title="MiniLLM-Lab Chat Completions", version="1.0")
    semaphore = asyncio.Semaphore(max_concurrency)
    app.state.generation_semaphore = semaphore

    @app.get("/", include_in_schema=False)
    async def chat_ui():
        """内置轻量聊天窗口（单文件，无外部资源依赖）。"""
        return HTMLResponse(
            WEB_UI_HTML,
            headers={
                "Cache-Control": "no-cache, must-revalidate",
                "X-Content-Type-Options": "nosniff",
                "Referrer-Policy": "no-referrer",
            },
        )

    @app.get("/health")
    async def health():
        return {
            "status": "ok",
            "model": model_name,
            "version": __version__,
            "max_concurrency": max_concurrency,
        }

    @app.post("/v1/chat/completions")
    async def chat_completions(request: ChatCompletionRequest):
        generation_request = GenerationRequest(
            messages=[message.model_dump() for message in request.messages],
            max_tokens=request.max_tokens,
            temperature=request.temperature,
            top_p=request.top_p,
            stop=request.stop,
            seed=request.seed,
        )
        completion_id = f"chatcmpl-{uuid.uuid4().hex}"
        created = int(time.time())
        if request.stream:
            include_usage = bool(request.stream_options and request.stream_options.include_usage)
            validate = getattr(engine, "validate", None)
            if callable(validate):
                try:
                    validate(generation_request)
                except ValueError as exc:
                    raise HTTPException(status_code=400, detail=str(exc)) from exc

            admission = _Admission(semaphore, reject_on_full, queue_timeout)
            await admission.acquire()

            async def event_stream():
                iterator = None
                stream_prompt_tokens = None
                stream_completion_tokens = None
                count_prompt = getattr(engine, "count_prompt_tokens", None)
                if callable(count_prompt):
                    try:
                        stream_prompt_tokens = int(count_prompt(generation_request))
                    except Exception:
                        stream_prompt_tokens = None
                try:
                    iterator = engine.stream(generation_request)
                    yield _sse(
                        {
                            "id": completion_id,
                            "object": "chat.completion.chunk",
                            "created": created,
                            "model": model_name,
                            "choices": [
                                {
                                    "index": 0,
                                    "delta": {"role": "assistant"},
                                    "finish_reason": None,
                                }
                            ],
                        }
                    )
                    while True:
                        chunk = await asyncio.to_thread(_next_or_end, iterator)
                        if chunk is _END:
                            break
                        if getattr(chunk, "prompt_tokens", None) is not None:
                            stream_prompt_tokens = chunk.prompt_tokens
                        if getattr(chunk, "completion_tokens", None) is not None:
                            stream_completion_tokens = chunk.completion_tokens
                        delta = {"content": chunk.text} if chunk.text else {}
                        yield _sse(
                            {
                                "id": completion_id,
                                "object": "chat.completion.chunk",
                                "created": created,
                                "model": model_name,
                                "choices": [
                                    {
                                        "index": 0,
                                        "delta": delta,
                                        "finish_reason": chunk.finish_reason,
                                    }
                                ],
                            }
                        )
                    if include_usage:
                        prompt_tokens = stream_prompt_tokens or 0
                        completion_tokens = stream_completion_tokens or 0
                        yield _sse(
                            {
                                "id": completion_id,
                                "object": "chat.completion.chunk",
                                "created": created,
                                "model": model_name,
                                "choices": [],
                                "usage": {
                                    "prompt_tokens": prompt_tokens,
                                    "completion_tokens": completion_tokens,
                                    "total_tokens": prompt_tokens + completion_tokens,
                                },
                            }
                        )
                    yield _sse("[DONE]")
                except asyncio.CancelledError:
                    raise
                except Exception:
                    LOGGER.exception("流式生成失败")
                    yield _sse({"error": {"message": "生成失败", "type": "generation_error"}})
                finally:
                    close = getattr(iterator, "close", None)
                    if close is not None:
                        close()
                    admission.release()

            try:
                return StreamingResponse(event_stream(), media_type="text/event-stream")
            except Exception:
                admission.release()
                raise
        admission = _Admission(semaphore, reject_on_full, queue_timeout)
        await admission.acquire()
        try:
            result = await asyncio.to_thread(engine.generate, generation_request)
        except ValueError as exc:
            raise HTTPException(status_code=400, detail=str(exc)) from exc
        finally:
            admission.release()
        return {
            "id": completion_id,
            "object": "chat.completion",
            "created": created,
            "model": model_name,
            "choices": [
                {
                    "index": 0,
                    "message": {"role": "assistant", "content": result.text},
                    "finish_reason": result.finish_reason,
                }
            ],
            "usage": {
                "prompt_tokens": result.prompt_tokens,
                "completion_tokens": result.completion_tokens,
                "total_tokens": result.total_tokens,
            },
        }

    return app
