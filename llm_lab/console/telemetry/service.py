"""训练独立的容错遥测循环。"""

from __future__ import annotations

import asyncio
import logging
from collections import deque

from llm_lab.console.store.telemetry import TelemetryRepository

LOGGER = logging.getLogger(__name__)


class TelemetryService:
    def __init__(
        self,
        provider,
        repository: TelemetryRepository,
        active_tasks,
        max_raw_samples: int = 1800,
        on_sample=None,
    ):
        self.provider = provider
        self.repository = repository
        self.active_tasks = active_tasks
        self.samples = deque(maxlen=max_raw_samples)
        self._stopping = False
        self.on_sample = on_sample or (lambda sample: None)
        self.failures = 0
        self.last_error: str | None = None

    def sample_once(self) -> bool:
        """采集一次；故障只记录，绝不影响训练或调度。"""
        try:
            sample = self.provider.sample()
            self.samples.append(sample)
            self.repository.insert(sample)
            self.on_sample(sample)
        except Exception as exc:
            self.failures += 1
            self.last_error = f"{type(exc).__name__}: {exc}"
            if self.failures == 1 or self.failures % 100 == 0:
                LOGGER.exception("遥测采样失败（连续第 %d 次）", self.failures)
            return False
        self.failures = 0
        self.last_error = None
        return True

    async def run(self) -> None:
        while not self._stopping:
            self.sample_once()
            await asyncio.sleep(2 if self.active_tasks() else 10)

    def stop(self) -> None:
        self._stopping = True
