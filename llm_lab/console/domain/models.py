"""任务规格与公共枚举。"""

from __future__ import annotations

from enum import StrEnum
from pathlib import Path
from typing import Annotated, Literal

from pydantic import BaseModel, ConfigDict, Field, field_validator


class TaskState(StrEnum):
    QUEUED = "queued"
    PREPARING = "preparing"
    RUNNING = "running"
    PAUSING = "pausing"
    PAUSED = "paused"
    RESUMING = "resuming"
    CANCELING = "canceling"
    CANCELED = "canceled"
    COMPLETED = "completed"
    FAILED = "failed"
    RETRYING = "retrying"
    INTERRUPTED = "interrupted"


class ResourceClass(StrEnum):
    LIGHTWEIGHT = "lightweight"
    CPU_HEAVY = "cpu_heavy"
    GPU_EXCLUSIVE = "gpu_exclusive"


class TaskAction(StrEnum):
    PAUSE = "pause"
    RESUME = "resume"
    TERMINATE = "terminate"
    FORCE_TERMINATE = "force_terminate"
    RETRY = "retry"
    CANCEL = "cancel"


class _TaskSpecBase(BaseModel):
    model_config = ConfigDict(extra="forbid", frozen=True)

    @field_validator("config_ref", check_fields=False)
    @classmethod
    def known_config_alias(cls, value):
        if value not in {None, "user", "default"}:
            raise ValueError("config_ref 必须是 user 或 default")
        return value

    @field_validator("output_ref", check_fields=False)
    @classmethod
    def output_stays_in_runs(cls, value):
        if value is None:
            return value
        path = Path(value)
        if (
            path.is_absolute()
            or not path.parts
            or path.parts[0] != "runs"
            or any(part in {"", ".", ".."} for part in path.parts)
        ):
            raise ValueError("output_ref 必须是 runs 下的安全相对路径")
        return value


class DoctorTaskSpec(_TaskSpecBase):
    type: Literal["doctor"] = "doctor"
    display_name: str = "环境检查"
    resource_class: Literal[ResourceClass.LIGHTWEIGHT] = ResourceClass.LIGHTWEIGHT


class PrepareTaskSpec(_TaskSpecBase):
    type: Literal["prepare"] = "prepare"
    display_name: str = "数据准备"
    config_ref: str | None = None
    offline: bool = False
    resource_class: Literal[ResourceClass.CPU_HEAVY] = ResourceClass.CPU_HEAVY


class TrainTaskSpec(_TaskSpecBase):
    type: Literal["train.pretrain", "train.sft", "train.dpo"]
    display_name: str = "模型训练"
    config_ref: str | None = None
    profile: str | None = None
    output_ref: str | None = None
    resume_checkpoint_id: str | None = None
    resource_class: Literal[ResourceClass.GPU_EXCLUSIVE] = ResourceClass.GPU_EXCLUSIVE

    @property
    def stage(self) -> str:
        return self.type.split(".", 1)[1]


class EvaluateTaskSpec(_TaskSpecBase):
    type: Literal["evaluate"] = "evaluate"
    display_name: str = "模型评估"
    stage: Literal["pretrain", "sft", "dpo"] = "pretrain"
    checkpoint_id: str
    config_ref: str | None = None
    output_ref: str = "runs/evaluation"
    resource_class: Literal[ResourceClass.GPU_EXCLUSIVE] = ResourceClass.GPU_EXCLUSIVE


class BenchmarkTaskSpec(_TaskSpecBase):
    type: Literal["benchmark"] = "benchmark"
    display_name: str = "资源基准"
    profile: Literal["minimal", "balanced", "throughput"] = "minimal"
    steps: int = Field(default=5, ge=1, le=1000)
    warmup: int = Field(default=1, ge=0, le=100)
    config_ref: str | None = None
    output_ref: str = "runs/benchmark.json"
    cuda_only: bool = False
    resource_class: Literal[ResourceClass.GPU_EXCLUSIVE] = ResourceClass.GPU_EXCLUSIVE


class GenerateTaskSpec(_TaskSpecBase):
    type: Literal["generate"] = "generate"
    display_name: str = "文本生成"
    checkpoint_id: str
    config_ref: str | None = None
    prompt: str = Field(min_length=1, max_length=32768)
    max_tokens: int = Field(default=128, ge=1, le=4096)
    temperature: float = Field(default=0.7, ge=0, le=2)
    top_p: float = Field(default=0.9, gt=0, le=1)
    seed: int | None = None
    resource_class: Literal[ResourceClass.GPU_EXCLUSIVE] = ResourceClass.GPU_EXCLUSIVE


class ServeTaskSpec(_TaskSpecBase):
    type: Literal["serve"] = "serve"
    display_name: str = "推理服务"
    checkpoint_id: str
    config_ref: str | None = None
    host: str = "127.0.0.1"
    port: int = Field(default=8998, ge=1, le=65535)
    max_concurrency: int = Field(default=1, ge=1, le=64)
    resource_class: Literal[ResourceClass.GPU_EXCLUSIVE] = ResourceClass.GPU_EXCLUSIVE

    @field_validator("host")
    @classmethod
    def loopback_only(cls, value: str) -> str:
        if value not in {"127.0.0.1", "localhost", "::1"}:
            raise ValueError("推理服务只允许监听本机回环地址")
        return value


TaskSpec = Annotated[
    DoctorTaskSpec
    | PrepareTaskSpec
    | TrainTaskSpec
    | EvaluateTaskSpec
    | BenchmarkTaskSpec
    | GenerateTaskSpec
    | ServeTaskSpec,
    Field(discriminator="type"),
]
