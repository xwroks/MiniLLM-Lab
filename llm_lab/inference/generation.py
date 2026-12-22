"""统一文本生成引擎。"""

from __future__ import annotations

from collections.abc import Iterator
from dataclasses import dataclass

import torch

from llm_lab.model.architecture import _sample_next_token, generate

from .context import fit_messages_to_context


@dataclass
class GenerationRequest:
    """生成请求：prompt、采样参数与长度上限（构造时校验取值范围）。"""

    prompt: str | None = None
    messages: list[dict[str, str]] | None = None
    input_ids: list[int] | None = None
    max_tokens: int = 128
    temperature: float = 0.7
    top_p: float = 0.9
    stop: str | list[str] | None = None
    seed: int | None = None

    def __post_init__(self) -> None:
        sources = sum(value is not None for value in (self.prompt, self.messages, self.input_ids))
        if sources != 1:
            raise ValueError("prompt、messages、input_ids 必须且只能提供一个")
        if not 0 <= self.temperature <= 2:
            raise ValueError("temperature 必须在 [0, 2] 范围内")
        if not 0 < self.top_p <= 1:
            raise ValueError("top_p 必须在 (0, 1] 范围内")
        if self.max_tokens <= 0:
            raise ValueError("max_tokens 必须大于 0")
        if self.input_ids is not None and not self.input_ids:
            raise ValueError("input_ids 不能为空")
        if self.messages is not None and not self.messages:
            raise ValueError("messages 不能为空")


@dataclass(frozen=True)
class GenerationResult:
    """生成结果：文本、token 数与结束原因。"""

    text: str
    output_token_ids: list[int]
    prompt_tokens: int
    completion_tokens: int
    finish_reason: str

    @property
    def total_tokens(self) -> int:
        return self.prompt_tokens + self.completion_tokens


@dataclass(frozen=True)
class GenerationChunk:
    """流式生成的一个增量块。

    最后一个块可携带本次请求的 token 用量，供 OpenAI 兼容流式响应汇总；
    普通文本块的计数字段保持 ``None``，不影响既有调用方。
    """

    text: str
    token_id: int | None = None
    finish_reason: str | None = None
    prompt_tokens: int | None = None
    completion_tokens: int | None = None


class GenerationEngine:
    """为 CLI 与 HTTP 服务提供一致的输入校验、上下文和统计语义。"""

    def __init__(self, model, tokenizer):
        self.model = model
        self.tokenizer = tokenizer

    @property
    def max_seq_len(self) -> int:
        return int(self.model.config.max_seq_len)

    @staticmethod
    def _generator(seed: int | None, device) -> torch.Generator | None:
        """带 seed 的请求使用**局部**随机源。

        早前用 `torch.manual_seed` 改的是进程级 RNG：并发请求会互相重置
        随机源，同一个 seed 在不同并发下可能得到不同结果。现在只影响
        本次请求自己的采样。
        """
        if seed is None:
            return None
        generator = torch.Generator(device=device)
        generator.manual_seed(int(seed))
        return generator

    def _prompt_ids(self, request: GenerationRequest) -> list[int]:
        if request.input_ids is not None:
            return list(request.input_ids)
        if request.messages is not None:
            budget = max(1, self.max_seq_len - request.max_tokens)
            _, token_ids = fit_messages_to_context(self.tokenizer, request.messages, budget)
            return token_ids
        return list(self.tokenizer.encode(request.prompt or "", add_special_tokens=True))

    def generate(self, request: GenerationRequest) -> GenerationResult:
        prompt_ids = self._prompt_ids(request)
        if len(prompt_ids) > self.max_seq_len:
            raise ValueError(f"输入长度 {len(prompt_ids)} 超过模型上限 {self.max_seq_len}")
        if len(prompt_ids) == self.max_seq_len:
            return GenerationResult("", [], len(prompt_ids), 0, "length")

        device = next(self.model.parameters()).device
        generator = self._generator(request.seed, device)
        input_tensor = torch.tensor([prompt_ids], dtype=torch.long, device=device)
        available = self.max_seq_len - len(prompt_ids)
        max_new_tokens = min(request.max_tokens, available)
        full_ids = generate(
            self.model,
            input_tensor,
            max_new_tokens=max_new_tokens,
            temperature=request.temperature,
            top_p=request.top_p,
            eos_token_id=self.tokenizer.eos_token_id,
            generator=generator,
        )[0].tolist()
        output_ids = full_ids[len(prompt_ids) :]
        eos_id = self.tokenizer.eos_token_id
        hit_eos = bool(output_ids and eos_id is not None and output_ids[-1] == eos_id)
        text = self.tokenizer.decode(output_ids, skip_special_tokens=True)
        finish_reason = "stop" if hit_eos else "length"

        stops = [request.stop] if isinstance(request.stop, str) else (request.stop or [])
        stop_positions = [text.find(stop) for stop in stops if stop and stop in text]
        if stop_positions:
            text = text[: min(stop_positions)]
            output_ids = self._truncate_ids_at(output_ids, text)
            finish_reason = "stop"

        return GenerationResult(
            text=text,
            output_token_ids=output_ids,
            prompt_tokens=len(prompt_ids),
            completion_tokens=len(output_ids),
            finish_reason=finish_reason,
        )

    def _truncate_ids_at(self, token_ids: list[int], kept_text: str) -> list[int]:
        """按保留文本的长度截断**原始** token 序列。

        早前是把截断后的文本重新 encode：重新分词的边界可能和原来不同，
        completion_tokens 会和实际生成的 token 数对不上。现在保留原 token，
        用二分找出"解码后不超过保留长度"的最大前缀。
        """
        if not token_ids:
            return token_ids
        kept = len(kept_text)
        low, high = 0, len(token_ids)
        while low < high:
            middle = (low + high + 1) // 2
            piece = self.tokenizer.decode(token_ids[:middle], skip_special_tokens=True)
            if len(piece) <= kept:
                low = middle
            else:
                high = middle - 1
        return token_ids[:low]

    def validate(self, request: GenerationRequest) -> None:
        """在开始 HTTP 流之前完成不会运行模型的校验。"""
        prompt_ids = self._prompt_ids(request)
        if len(prompt_ids) > self.max_seq_len:
            raise ValueError(f"输入长度 {len(prompt_ids)} 超过模型上限 {self.max_seq_len}")

    def count_prompt_tokens(self, request: GenerationRequest) -> int:
        """返回请求编码后的 prompt token 数，供流式用量统计使用。"""
        return len(self._prompt_ids(request))

    def stream(self, request: GenerationRequest) -> Iterator[GenerationChunk]:
        """使用 KV cache 逐 token 生成，使首块延迟和取消都真实生效。"""
        prompt_ids = self._prompt_ids(request)
        prompt_tokens = len(prompt_ids)
        if prompt_tokens > self.max_seq_len:
            raise ValueError(f"输入长度 {prompt_tokens} 超过模型上限 {self.max_seq_len}")
        if prompt_tokens == self.max_seq_len:
            yield GenerationChunk(
                text="",
                finish_reason="length",
                prompt_tokens=prompt_tokens,
                completion_tokens=0,
            )
            return
        device = next(self.model.parameters()).device
        generator = self._generator(request.seed, device)
        current = torch.tensor([prompt_ids], dtype=torch.long, device=device)
        limit = min(request.max_tokens, self.max_seq_len - prompt_tokens)
        eos_id = self.tokenizer.eos_token_id
        stops = [request.stop] if isinstance(request.stop, str) else (request.stop or [])
        pending = ""
        hold_back = max(0, max((len(stop) for stop in stops if stop), default=0) - 1)
        generated_tokens = 0
        self.model.eval()
        with torch.no_grad():
            output = self.model(current, use_cache=True)
            cache = output["past_key_values"]
            logits = output["logits"][:, -1, :]
            for index in range(limit):
                token = _sample_next_token(logits, request.temperature, request.top_p, generator)
                token_id = int(token.item())
                generated_tokens += 1
                if eos_id is not None and token_id == eos_id:
                    if pending:
                        yield GenerationChunk(text=pending)
                    yield GenerationChunk(
                        text="",
                        token_id=token_id,
                        finish_reason="stop",
                        prompt_tokens=prompt_tokens,
                        completion_tokens=generated_tokens,
                    )
                    return
                text = self.tokenizer.decode([token_id], skip_special_tokens=True)
                pending += text
                positions = [pending.find(stop) for stop in stops if stop and stop in pending]
                if positions:
                    prefix = pending[: min(positions)]
                    if prefix:
                        yield GenerationChunk(text=prefix)
                    yield GenerationChunk(
                        text="",
                        token_id=token_id,
                        finish_reason="stop",
                        prompt_tokens=prompt_tokens,
                        completion_tokens=generated_tokens,
                    )
                    return
                safe_length = len(pending) - max(0, hold_back)
                if safe_length > 0:
                    yield GenerationChunk(text=pending[:safe_length], token_id=token_id)
                    pending = pending[safe_length:]
                if index + 1 < limit:
                    output = self.model(token, past_key_values=cache, use_cache=True)
                    cache = output["past_key_values"]
                    logits = output["logits"][:, -1, :]
        if pending:
            yield GenerationChunk(text=pending)
        yield GenerationChunk(
            text="",
            finish_reason="length",
            prompt_tokens=prompt_tokens,
            completion_tokens=generated_tokens,
        )
