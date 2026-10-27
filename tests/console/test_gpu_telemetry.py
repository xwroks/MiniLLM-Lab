from __future__ import annotations

from llm_lab.console.telemetry.gpu import GpuTelemetryProvider


class FakeNvml:
    def __init__(self, *, permission=False, power_error=False):
        self.permission = permission
        self.power_error = power_error

    def initialize(self):
        if self.permission:
            raise PermissionError("denied")

    def count(self):
        return 1

    def name(self, index):
        return "Fake GPU"

    def utilization(self, index):
        return {"gpu_percent": 50, "memory_percent": 25}

    def memory(self, index):
        return {"used_bytes": 100, "total_bytes": 1000}

    def temperature(self, index):
        return 55

    def power(self, index):
        if self.power_error:
            raise RuntimeError("not supported")
        return 80.0


def test_permission_denied_degrades_without_exception():
    provider = GpuTelemetryProvider(FakeNvml(permission=True))

    assert provider.detect().state == "permission_denied"
    assert provider.sample() == []


def test_missing_power_metric_is_omitted_not_zero():
    sample = GpuTelemetryProvider(FakeNvml(power_error=True)).sample()[0]

    assert "power_watts" not in sample.metrics
    assert sample.metrics["gpu_percent"] == 50
