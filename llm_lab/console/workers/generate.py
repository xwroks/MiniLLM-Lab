"""可取消、可释放资源的流式生成任务适配器。"""

from __future__ import annotations

from collections.abc import Callable
from dataclasses import dataclass

from llm_lab.console.domain.models import GenerateTaskSpec

from .paths import resolve_config_ref
from .results import WorkerResult
from .train import _checkpoint_path


@dataclass
class GenerationWorkerContext:
    should_terminate: Callable[[], bool]
    emit: Callable[[str, dict], None]
    release: Callable[[], None] = lambda: None


def run_generate_worker(
    spec: GenerateTaskSpec,
    context: GenerationWorkerContext,
    *,
    engine=None,
) -> WorkerResult:
    if engine is None:
        checkpoint = _checkpoint_path(spec.checkpoint_id)
        if checkpoint is None:
            return WorkerResult("failed", "checkpoint_not_found", "生成 checkpoint 不存在")
        from pipeline.serve.server import load_generation_engine

        config_path = resolve_config_ref(spec.config_ref)
        engine = load_generation_engine(str(checkpoint), str(config_path) if config_path else None)
    from llm_lab.inference import GenerationRequest

    request = GenerationRequest(
        prompt=spec.prompt,
        max_tokens=spec.max_tokens,
        temperature=spec.temperature,
        top_p=spec.top_p,
        seed=spec.seed,
    )
    iterator = engine.stream(request)
    preview = ""
    finish_reason = None
    try:
        for chunk in iterator:
            if context.should_terminate():
                return WorkerResult(
                    "terminated",
                    summary={"preview": preview[:8192], "finish_reason": "canceled"},
                )
            text = str(chunk.text)
            preview = (preview + text)[-8192:]
            finish_reason = chunk.finish_reason or finish_reason
            context.emit(
                "generation.chunk",
                {"text": text[:2048], "finish_reason": chunk.finish_reason},
            )
    except (OSError, RuntimeError, TypeError, ValueError) as exc:
        return WorkerResult("failed", "generation_failed", str(exc))
    finally:
        close = getattr(iterator, "close", None)
        if callable(close):
            close()
        context.release()
    return WorkerResult(
        "completed",
        summary={"preview": preview, "finish_reason": finish_reason or "length"},
    )
