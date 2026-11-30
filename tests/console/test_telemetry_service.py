from __future__ import annotations

import logging

from llm_lab.console.telemetry.service import TelemetryService


class _FailingProvider:
    def sample(self):
        raise RuntimeError("nvml exploded")


class _Repository:
    def insert(self, sample):  # pragma: no cover - 不应被调用
        raise AssertionError("失败时不应写库")


def test_telemetry_service_records_and_logs_failure(caplog):
    service = TelemetryService(_FailingProvider(), _Repository(), lambda: False)

    with caplog.at_level(logging.ERROR):
        assert service.sample_once() is False

    assert service.failures == 1
    assert service.last_error is not None and "nvml exploded" in service.last_error
    assert "遥测采样失败" in caplog.text
