"""无副作用的确定性告警规则。"""

from __future__ import annotations


def disk_alert(metrics: dict[str, float | int | None]) -> tuple[str, str] | None:
    free = metrics.get("disk_free_bytes")
    total = metrics.get("disk_total_bytes")
    if free is None or total is None or total <= 0:
        return None
    critical = max(1_000_000_000, float(total) * 0.02)
    warning = max(5_000_000_000, float(total) * 0.10)
    if float(free) < critical:
        return "critical", "磁盘余量已低于 checkpoint 安全阈值"
    if float(free) < warning:
        return "warning", "磁盘余量偏低"
    return None
