"""转换器的记录规范化层：字段映射、角色归一与阶段格式校验。

只做纯数据处理，不读写文件、不碰命令行；I/O 与参数解析留在
``llm_lab/data/convert.py``。
"""

from __future__ import annotations

from collections import Counter
from dataclasses import dataclass, field
from typing import Any

STAGES = ("pretrain", "sft", "dpo")


FORMATS = {
    "pretrain": ("auto", "text"),
    "sft": ("auto", "messages", "instruction"),
    "dpo": ("auto", "conversations", "prompt-response"),
}

ROLE_ALIASES = {
    "user": "user",
    "human": "user",
    "assistant": "assistant",
    "gpt": "assistant",
    "bot": "assistant",
    "ai": "assistant",
    "model": "assistant",
    "system": "system",
}

SUPPORTED_SUFFIXES = (".jsonl", ".jsonl.gz", ".json", ".parquet")


class ConversionError(ValueError):
    """单条样本或输入文件不符合目标格式。"""


@dataclass(frozen=True)
class ConversionOptions:
    """转换选项：格式、字段映射、去重、shuffle、条数上限。"""

    stage: str
    fmt: str = "auto"
    source_field: str = "text"
    min_chars: int = 1
    dedupe: bool = False
    strict: bool = False


@dataclass
class ConversionStats:
    """本次转换的统计（读入、写出、跳过、去重数）。"""

    stage: str
    input: str
    output: str | None
    read: int = 0
    selected: int = 0
    written: int = 0
    skipped: int = 0
    duplicates: int = 0
    reasons: Counter[str] = field(default_factory=Counter)
    examples: list[str] = field(default_factory=list)

    def as_dict(self) -> dict[str, Any]:
        return {
            "stage": self.stage,
            "input": self.input,
            "output": self.output,
            "read": self.read,
            "selected": self.selected,
            "written": self.written,
            "skipped": self.skipped,
            "duplicates": self.duplicates,
            "reasons": dict(self.reasons),
            "examples": self.examples,
        }


@dataclass(frozen=True)
class SourceItem:
    """转换中的一条源记录及其来源位置。"""

    location: str
    record: Any = None
    error: str | None = None


def normalize_stage(stage: str) -> str:
    """校验并规范化阶段名（pretrain/sft/dpo）。"""
    value = str(stage).strip().lower()
    if value not in STAGES:
        raise ConversionError(f"未知阶段 {stage!r}；可选：{', '.join(STAGES)}")
    return value


def normalize_format(stage: str, fmt: str) -> str:
    """校验并规范化输入格式名；`auto` 表示按阶段推断。"""
    value = str(fmt).strip().lower()
    allowed = FORMATS[stage]
    if value not in allowed:
        raise ConversionError(f"{stage} 不支持格式 {fmt!r}；可选：{', '.join(allowed)}")
    return value


def _get_field(record: Any, field_name: str) -> Any:
    current = record
    for part in field_name.split("."):
        if not isinstance(current, dict) or part not in current:
            raise ConversionError(f"缺少字段 {field_name}")
        current = current[part]
    return current


def _require_text(value: Any, field_name: str) -> str:
    if not isinstance(value, str):
        raise ConversionError(f"字段 {field_name} 必须是字符串")
    text = value.strip()
    if not text:
        raise ConversionError(f"字段 {field_name} 为空")
    return text


def _normalize_messages(raw: Any) -> list[dict[str, str]]:
    if not isinstance(raw, list) or not raw:
        raise ConversionError("对话必须是至少包含一条消息的列表")

    messages: list[dict[str, str]] = []
    for index, message in enumerate(raw):
        if not isinstance(message, dict):
            raise ConversionError(f"第 {index + 1} 条消息不是对象")
        role = message.get("role", message.get("from"))
        content = message.get("content", message.get("value"))
        if role is None:
            raise ConversionError(f"第 {index + 1} 条消息缺少 role/from")
        if content is None:
            raise ConversionError(f"第 {index + 1} 条消息缺少 content/value")
        if not isinstance(content, str):
            raise ConversionError(f"第 {index + 1} 条消息的 content 必须是字符串")

        normalized_role = ROLE_ALIASES.get(str(role).strip().lower())
        if normalized_role is None:
            raise ConversionError(f"不支持的消息角色 {role!r}")
        text = content.strip()
        if not text:
            continue
        messages.append({"role": normalized_role, "content": text})

    if not messages:
        raise ConversionError("清洗后没有有效消息")
    return messages


def _require_assistant_turn(messages: list[dict[str, str]]) -> None:
    if messages[-1]["role"] != "assistant":
        raise ConversionError("最后一条消息必须是 assistant")
    if not any(message["role"] == "assistant" for message in messages):
        raise ConversionError("对话中没有 assistant 回复")


def _normalize_pretrain(record: Any, options: ConversionOptions) -> dict[str, str]:
    if isinstance(record, str):
        text = record.strip()
    elif isinstance(record, dict) and options.source_field == "text" and "text" not in record:
        # 兼容 input/output 两段式语料：拼接后作为一篇文档
        parts = [
            record[key].strip()
            for key in ("input", "output")
            if isinstance(record.get(key), str) and record[key].strip()
        ]
        text = "\n".join(parts)
    else:
        text = _require_text(_get_field(record, options.source_field), options.source_field)
    if not text:
        raise ConversionError("文本为空")
    return {"text": text}


def _sft_from_messages(record: dict[str, Any]) -> dict[str, list[dict[str, str]]]:
    raw = record.get("conversations", record.get("messages"))
    if raw is None:
        raise ConversionError("缺少 conversations/messages 字段")
    messages = _normalize_messages(raw)
    _require_assistant_turn(messages)
    return {"conversations": messages}


def _sft_from_instruction(record: dict[str, Any]) -> dict[str, list[dict[str, str]]]:
    instruction = record.get("instruction", record.get("query", record.get("prompt")))
    output = record.get("output", record.get("response", record.get("answer")))
    if output is None:
        raise ConversionError("缺少 output/response/answer 字段")

    extra_input = record.get("input", "")
    if extra_input is None:
        extra_input = ""
    if not isinstance(extra_input, str):
        raise ConversionError("字段 input 必须是字符串")

    if instruction is None:
        # 兼容 {"input": "...", "output": "..."}：input 直接作为用户提问
        instruction_text = _require_text(extra_input, "input")
        extra_input = ""
    else:
        instruction_text = _require_text(instruction, "instruction")
    output_text = _require_text(output, "output")

    user_text = instruction_text
    if extra_input.strip():
        user_text = f"{instruction_text}\n\n{extra_input.strip()}"

    messages: list[dict[str, str]] = []
    system = record.get("system")
    if isinstance(system, str) and system.strip():
        messages.append({"role": "system", "content": system.strip()})
    messages.extend(
        [
            {"role": "user", "content": user_text},
            {"role": "assistant", "content": output_text},
        ]
    )
    return {"conversations": messages}


def _normalize_sft(record: Any, options: ConversionOptions) -> dict[str, list[dict[str, str]]]:
    if not isinstance(record, dict):
        raise ConversionError("SFT 样本必须是 JSON 对象")

    fmt = options.fmt
    if fmt == "auto":
        if "conversations" in record or "messages" in record:
            fmt = "messages"
        elif any(
            key in record
            for key in (
                "instruction",
                "query",
                "prompt",
                "output",
                "response",
                "answer",
                "input",
            )
        ):
            fmt = "instruction"
        else:
            raise ConversionError(
                "无法识别 SFT 格式（缺少 conversations/messages 或 input/output）"
            )

    if fmt == "messages":
        return _sft_from_messages(record)
    return _sft_from_instruction(record)


def _prompt_from_value(raw: Any) -> list[dict[str, str]]:
    if isinstance(raw, str):
        text = raw.strip()
        if not text:
            raise ConversionError("prompt 为空")
        return [{"role": "user", "content": text}]
    messages = _normalize_messages(raw)
    if messages[-1]["role"] == "assistant":
        raise ConversionError("prompt 不能以 assistant 结尾")
    return messages


def _conversation_from_value(
    prompt: list[dict[str, str]], raw: Any, field_name: str
) -> list[dict[str, str]]:
    if isinstance(raw, str):
        response = raw.strip()
        if not response:
            raise ConversionError(f"{field_name} 为空")
        return prompt + [{"role": "assistant", "content": response}]

    messages = _normalize_messages(raw)
    full = prompt + messages
    _require_assistant_turn(full)
    return full


def _dpo_from_prompt_response(
    record: dict[str, Any], prompt_raw: Any | None = None
) -> dict[str, list[dict[str, str]]]:
    if prompt_raw is None:
        prompt_raw = record.get(
            "prompt",
            record.get("question", record.get("instruction", record.get("input"))),
        )
    if prompt_raw is None:
        raise ConversionError("缺少 prompt/question/instruction 字段")
    if "chosen" not in record or "rejected" not in record:
        raise ConversionError("缺少 chosen/rejected 字段")

    prompt = _prompt_from_value(prompt_raw)
    chosen = _conversation_from_value(prompt, record["chosen"], "chosen")
    rejected = _conversation_from_value(prompt, record["rejected"], "rejected")
    return {"chosen": chosen, "rejected": rejected}


def _dpo_from_conversations(record: dict[str, Any]) -> dict[str, list[dict[str, str]]]:
    if "chosen" not in record or "rejected" not in record:
        raise ConversionError("缺少 chosen/rejected 字段")
    chosen = _normalize_messages(record["chosen"])
    rejected = _normalize_messages(record["rejected"])
    _require_assistant_turn(chosen)
    _require_assistant_turn(rejected)

    if chosen[:-1] != rejected[:-1]:
        raise ConversionError("chosen 和 rejected 的 prompt 不一致")
    return {"chosen": chosen, "rejected": rejected}


def _dpo_from_legacy(record: dict[str, Any]) -> dict[str, list[dict[str, str]]]:
    prompt = _normalize_messages(record["conversations"])
    if prompt[-1]["role"] == "assistant":
        raise ConversionError("conversations 只能是 prompt，不能包含最后的 assistant 回复")
    chosen_text = _require_text(record["chosen"], "chosen")
    rejected_text = _require_text(record["rejected"], "rejected")
    return {
        "chosen": prompt + [{"role": "assistant", "content": chosen_text}],
        "rejected": prompt + [{"role": "assistant", "content": rejected_text}],
    }


def _normalize_dpo(record: Any, options: ConversionOptions) -> dict[str, list[dict[str, str]]]:
    if not isinstance(record, dict):
        raise ConversionError("DPO 样本必须是 JSON 对象")

    fmt = options.fmt
    if fmt == "auto":
        if (
            "conversations" in record
            and isinstance(record.get("chosen"), str)
            and isinstance(record.get("rejected"), str)
        ):
            fmt = "legacy"
        elif isinstance(record.get("chosen"), list) or isinstance(record.get("rejected"), list):
            fmt = "conversations"
        elif "chosen" in record and "rejected" in record:
            fmt = "prompt-response"
        else:
            raise ConversionError("无法识别 DPO 格式（缺少 chosen/rejected）")

    if fmt == "legacy":
        return _dpo_from_legacy(record)
    if fmt == "conversations":
        return _dpo_from_conversations(record)
    return _dpo_from_prompt_response(record)


def normalize_record(record: Any, options: ConversionOptions) -> dict[str, Any]:
    """把单条源记录转换成项目训练格式；失败抛 ConversionError。"""
    stage = normalize_stage(options.stage)
    fmt = normalize_format(stage, options.fmt)
    normalized = ConversionOptions(
        stage=stage,
        fmt=fmt,
        source_field=options.source_field,
        min_chars=options.min_chars,
        dedupe=options.dedupe,
        strict=options.strict,
    )

    if stage == "pretrain":
        return _normalize_pretrain(record, normalized)
    if stage == "sft":
        return _normalize_sft(record, normalized)
    return _normalize_dpo(record, normalized)


def _record_chars(stage: str, record: dict[str, Any]) -> int:
    if stage == "pretrain":
        return len(record.get("text", ""))
    if stage == "sft":
        return sum(len(message["content"]) for message in record["conversations"])
    return sum(
        len(message["content"]) for side in ("chosen", "rejected") for message in record[side]
    )
