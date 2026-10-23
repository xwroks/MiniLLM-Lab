"""不依赖第三方库的跨平台主机遥测。"""

from __future__ import annotations

import os
import shutil
import time
from dataclasses import dataclass
from pathlib import Path

from .models import TelemetrySample


@dataclass(frozen=True)
class Counters:
    at: float
    values: dict[str, int]


def derive_rate(previous: Counters, current: Counters, name: str) -> float | None:
    elapsed = current.at - previous.at
    before = previous.values.get(name)
    after = current.values.get(name)
    if elapsed <= 0 or before is None or after is None or after < before:
        return None
    return (after - before) / elapsed


class HostTelemetryProvider:
    def __init__(self, disk_root: str | Path):
        self.disk_root = Path(disk_root)

    def sample(self) -> TelemetrySample:
        disk = shutil.disk_usage(self.disk_root)
        metrics: dict[str, float | int | None] = {
            "disk_total_bytes": disk.total,
            "disk_used_bytes": disk.used,
            "disk_free_bytes": disk.free,
            "disk_used_percent": disk.used / max(1, disk.total) * 100,
            "cpu_count": os.cpu_count(),
        }
        capabilities = {"disk", "cpu_count"}
        try:
            load1, load5, load15 = os.getloadavg()
        except (AttributeError, OSError):
            pass
        else:
            metrics.update(load_1m=load1, load_5m=load5, load_15m=load15)
            capabilities.add("load_average")
        return TelemetrySample(
            occurred_at=time.time(),
            scope="host",
            scope_id="local",
            metrics=metrics,
            capabilities=capabilities,
        )
