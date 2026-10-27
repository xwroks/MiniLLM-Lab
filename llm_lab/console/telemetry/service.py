"""训练独立的容错遥测循环。"""

from __future__ import annotations

import asyncio
from collections import deque

from llm_lab.console.store.telemetry import TelemetryRepository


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

    async def run(self) -> None:
        while not self._stopping:
            try:
                sample = self.provider.sample()
                self.samples.append(sample)
                self.repository.insert(sample)
                self.on_sample(sample)
            except Exception:
                # 遥测故障不得影响训练或调度。
                pass
            await asyncio.sleep(2 if self.active_tasks() else 10)

    def stop(self) -> None:
        self._stopping = True
