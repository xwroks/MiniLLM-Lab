"""对话上下文预算管理。"""

from __future__ import annotations

from collections.abc import Sequence
from collections.abc import Mapping


class ContextLengthError(ValueError):
    """即使裁剪历史消息后，上下文仍超出模型容量。"""


def _encode_messages(tokenizer, messages: Sequence[dict[str, str]]) -> list[int]:
    """使用分词器模板编码，缺少模板时退化为稳定的角色文本格式。"""
    try:
        encoded = tokenizer.apply_chat_template(
            list(messages), tokenize=True, add_generation_prompt=True
        )
        if isinstance(encoded, Mapping):
            encoded = encoded["input_ids"]
        return list(encoded)
    except (AttributeError, ValueError, TypeError):
        text = "".join(
            f"<{message['role']}>\n{message['content']}\n" for message in messages
        ) + "<assistant>\n"
        return list(tokenizer.encode(text, add_special_tokens=True))


def fit_messages_to_context(
    tokenizer,
    messages: Sequence[dict[str, str]],
    max_tokens: int,
) -> tuple[list[dict[str, str]], list[int]]:
    """按完整消息裁剪历史，并优先保留 system 与最新消息。"""
    if max_tokens <= 0:
        raise ValueError("max_tokens 必须大于 0")
    if not messages:
        raise ValueError("messages 不能为空")

    fitted = [dict(message) for message in messages]
    while True:
        token_ids = _encode_messages(tokenizer, fitted)
        if len(token_ids) <= max_tokens:
            return fitted, token_ids

        protected = {len(fitted) - 1}
        if fitted and fitted[0].get("role") == "system":
            protected.add(0)
        removable = next(
            (index for index in range(len(fitted)) if index not in protected), None
        )
        if removable is None:
            raise ContextLengthError(
                f"必要消息需要 {len(token_ids)} 个 token，超过上限 {max_tokens}"
            )
        fitted.pop(removable)
