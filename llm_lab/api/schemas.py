"""Chat Completions 子集的数据模型。

extra="ignore"：这是对外公开的 OpenAI 兼容端点——真实客户端会带来
frequency_penalty、top_k、name 等我们(刻意)不支持的参数，
一律忽略而不是 422 报错。与 console 的任务 API(内部契约,extra="forbid")
策略相反:对外宽松、对内严格。
"""

from typing import Literal

from pydantic import BaseModel, ConfigDict, Field, field_validator


class ChatMessage(BaseModel):
    """一条对话消息（role + content）。"""

    model_config = ConfigDict(extra="ignore")
    role: Literal["system", "user", "assistant"]
    content: str = Field(min_length=1)

    @field_validator("content")
    @classmethod
    def reject_blank_content(cls, value: str) -> str:
        if not value.strip():
            raise ValueError("content 不能为空白")
        return value


class StreamOptions(BaseModel):
    """OpenAI 兼容的流式选项：请求在流末尾附带 token 用量。"""

    model_config = ConfigDict(extra="ignore")
    include_usage: bool = False


class ChatCompletionRequest(BaseModel):
    """Chat Completions 请求体（OpenAI 兼容的最小子集）。"""

    model_config = ConfigDict(extra="ignore")
    model: str | None = None
    messages: list[ChatMessage] = Field(min_length=1)
    max_tokens: int = Field(default=128, gt=0)
    temperature: float = Field(default=0.7, ge=0, le=2)
    top_p: float = Field(default=0.9, gt=0, le=1)
    stream: bool = False
    stream_options: StreamOptions | None = None
    stop: str | list[str] | None = None
    # OpenAI 兼容：指定 seed 后同一请求的采样可复现（用局部随机源，不影响其他请求）
    seed: int | None = None


class Usage(BaseModel):
    """token 用量统计（prompt / completion / total）。"""

    prompt_tokens: int
    completion_tokens: int
    total_tokens: int
