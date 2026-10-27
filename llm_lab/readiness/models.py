"""训练就绪报告的数据模型。"""

from __future__ import annotations

from dataclasses import asdict, dataclass, field
from datetime import datetime, timezone
from typing import Any, Literal

CheckStatus = Literal["pass", "warn", "fail", "skip"]


@dataclass(frozen=True)
class CheckResult:
    """单条检查结果：id、状态（pass/warn/fail）、说明与补救建议。"""

    id: str
    status: CheckStatus
    message: str
    details: dict[str, Any] = field(default_factory=dict)
    remediation: str | None = None

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class ReadinessReport:
    """一组检查结果，可渲染为 text 或 json。"""

    scope: str
    checks: tuple[CheckResult, ...]
    schema_version: int = 1
    generated_at: str = field(default_factory=lambda: datetime.now(timezone.utc).isoformat())

    @property
    def ready(self) -> bool:
        return not any(check.status == "fail" for check in self.checks)

    def by_id(self, check_id: str) -> CheckResult:
        return next(check for check in self.checks if check.id == check_id)

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": self.schema_version,
            "scope": self.scope,
            "generated_at": self.generated_at,
            "ready": self.ready,
            "checks": [check.to_dict() for check in self.checks],
        }
