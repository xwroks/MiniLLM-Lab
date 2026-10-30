"""受控并发的 OpenAI Chat Completions 子集。"""

import asyncio
import json
import logging
import time
import uuid

from fastapi import FastAPI, HTTPException
from fastapi.responses import StreamingResponse

from llm_lab import __version__
from llm_lab.inference import GenerationRequest

from .schemas import ChatCompletionRequest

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


def create_app(engine, model_name: str, max_concurrency: int = 1) -> FastAPI:
    """创建 OpenAI 兼容的推理服务（Chat Completions + 流式）。"""
    if max_concurrency <= 0:
        raise ValueError("max_concurrency 必须大于 0")
    app = FastAPI(title="LLM-Lab Chat Completions", version="1.0")
    semaphore = asyncio.Semaphore(max_concurrency)
    app.state.generation_semaphore = semaphore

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
        )
        completion_id = f"chatcmpl-{uuid.uuid4().hex}"
        created = int(time.time())
        if request.stream:
            validate = getattr(engine, "validate", None)
            if callable(validate):
                try:
                    validate(generation_request)
                except ValueError as exc:
                    raise HTTPException(status_code=400, detail=str(exc)) from exc

            async def event_stream():
                iterator = None
                try:
                    async with semaphore:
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

            return StreamingResponse(event_stream(), media_type="text/event-stream")
        try:
            async with semaphore:
                result = await asyncio.to_thread(engine.generate, generation_request)
        except ValueError as exc:
            raise HTTPException(status_code=400, detail=str(exc)) from exc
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
