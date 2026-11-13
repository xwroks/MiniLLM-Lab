"""按训练阶段聚合指标并生成可复现报告。"""

from __future__ import annotations

import json
import os
import time
from dataclasses import asdict, dataclass, field
from pathlib import Path
from typing import Any

import torch

from llm_lab.data.batching import crop_to_content, move_batch_to_device

from .metrics import PERPLEXITY_LIMIT, WeightedMetrics, safe_perplexity


@dataclass
class EvaluationResult:
    """一次评估的结果：指标、有效 token 数与样本数。"""

    stage: str
    metrics: dict[str, float | bool]
    samples: list[dict[str, Any]] = field(default_factory=list)
    resource_metrics: dict[str, float | int] = field(default_factory=dict)
    errors: list[str] = field(default_factory=list)
    schema_version: int = 1


def _format_metric(value: float | bool) -> str:
    if isinstance(value, bool):
        return "true" if value else "false"
    return f"{value:.6g}"


def _batch_weight_and_tokens(stage: str, batch) -> tuple[int, int]:
    if stage.casefold() == "dpo":
        samples = int(batch[0].shape[0])
        tokens = int(batch[1][:, 1:].ne(-100).sum() + batch[3][:, 1:].ne(-100).sum())
        return samples, tokens
    valid_tokens = int(batch[1][:, 1:].ne(-100).sum())
    return valid_tokens, valid_tokens


def _model_device(model) -> torch.device:
    """模型所在设备；评估的输入必须搬到同一设备上。"""
    if model is None:
        return torch.device("cpu")
    try:
        return next(model.parameters()).device
    except (AttributeError, StopIteration, TypeError):
        return torch.device("cpu")


def validate_eval_sequence_length(stage: str, data_seq_len: int, model_max_seq_len: int) -> None:
    """评估数据不能长于模型的位置编码上限。

    训练路径会先裁掉尾部 padding 再前向，评估路径不能靠"碰巧裁到"
    掩盖配置错误：数据 seq_len 超过模型上限时直接给出可执行的提示。
    """
    if int(data_seq_len) <= int(model_max_seq_len):
        return
    raise ValueError(
        f"{stage} 数据 seq_len={data_seq_len} 超过模型上限 max_seq_len={model_max_seq_len}；"
        "请使用训练时的配置（seq_len 需与数据一致），或重新运行 MiniLLM-Lab prepare"
    )


class Evaluator:
    """按阶段在验证集上计算 loss / perplexity / 偏好准确率。"""

    def __init__(
        self, output_dir: str | Path | None = None, generation_engine=None, artifacts=None
    ):
        self.output_dir = Path(output_dir) if output_dir is not None else None
        self.generation_engine = generation_engine
        self.artifacts = artifacts

    @torch.no_grad()
    def evaluate(
        self,
        model,
        dataloader,
        strategy,
        context=None,
        prompts: list[str] | None = None,
    ) -> EvaluationResult:
        aggregate = WeightedMetrics()
        total_tokens = 0
        batch_count = 0
        start = time.perf_counter()
        device = _model_device(model)
        if model is not None:
            model.eval()
        if torch.cuda.is_available():
            torch.cuda.reset_peak_memory_stats()

        for batch in dataloader:
            # 先裁尾部 padding 再搬设备：减少传输量，且与训练路径同一份实现。
            batch = move_batch_to_device(crop_to_content(batch), device)
            output = strategy.compute(model, batch, context)
            weight, tokens = _batch_weight_and_tokens(strategy.name, batch)
            aggregate.update(output.metrics, weight)
            total_tokens += tokens
            batch_count += 1
        if batch_count == 0:
            raise ValueError("评估数据集为空")

        elapsed = max(time.perf_counter() - start, 1e-12)
        metrics = aggregate.result()
        if strategy.name.casefold() != "dpo":
            metrics["perplexity"] = safe_perplexity(metrics["loss"])
            metrics["perplexity_truncated"] = metrics["loss"] > PERPLEXITY_LIMIT
            metrics["tokens_per_second"] = total_tokens / elapsed

        samples: list[dict[str, Any]] = []
        errors: list[str] = []
        if prompts:
            if self.generation_engine is None:
                errors.append("已配置固定提示词，但未提供 GenerationEngine")
            else:
                from llm_lab.inference import GenerationRequest

                for prompt in prompts:
                    try:
                        generated = self.generation_engine.generate(
                            GenerationRequest(prompt=prompt, seed=0)
                        )
                        samples.append({"prompt": prompt, "text": generated.text})
                    except Exception as exc:
                        errors.append(f"生成样本失败: {type(exc).__name__}: {exc}")

        peak_memory = int(torch.cuda.max_memory_allocated()) if torch.cuda.is_available() else 0
        result = EvaluationResult(
            stage=strategy.name,
            metrics=metrics,
            samples=samples,
            resource_metrics={
                "total_tokens": total_tokens,
                "elapsed_seconds": elapsed,
                "peak_memory_bytes": peak_memory,
            },
            errors=errors,
        )
        if self.output_dir is not None:
            self._write_report(result)
        if self.artifacts is not None:
            self.artifacts.write_json("metrics.json", asdict(result))
        return result

    def _write_report(self, result: EvaluationResult) -> None:
        self.output_dir.mkdir(parents=True, exist_ok=True)
        target = self.output_dir / "metrics.json"
        temporary = target.with_suffix(".json.tmp")
        temporary.write_text(
            json.dumps(asdict(result), ensure_ascii=False, indent=2), encoding="utf-8"
        )
        os.replace(temporary, target)
        lines = [f"stage: {result.stage}"]
        lines.extend(f"{name}: {_format_metric(value)}" for name, value in result.metrics.items())
        if result.errors:
            lines.extend(f"error: {error}" for error in result.errors)
        # 与 metrics.json 同口径:人类可读摘要也走 tmp+os.replace,
        # 评估中断时不会留下只会让用户困惑的半截文本
        text_target = self.output_dir / "metrics.txt"
        text_tmp = self.output_dir / "metrics.txt.tmp"
        text_tmp.write_text("\n".join(lines) + "\n", encoding="utf-8")
        os.replace(text_tmp, text_target)
