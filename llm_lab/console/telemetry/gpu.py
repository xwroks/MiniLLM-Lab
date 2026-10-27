"""惰性加载、能力降级的可选 NVML 遥测。"""

from __future__ import annotations

from dataclasses import dataclass

from .models import TelemetrySample


@dataclass(frozen=True)
class GpuCapability:
    state: str
    message: str | None = None


class _PynvmlAdapter:
    def __init__(self):
        import pynvml

        self.nvml = pynvml

    def initialize(self):
        self.nvml.nvmlInit()

    def count(self):
        return self.nvml.nvmlDeviceGetCount()

    def handle(self, index):
        return self.nvml.nvmlDeviceGetHandleByIndex(index)

    def name(self, index):
        return str(self.nvml.nvmlDeviceGetName(self.handle(index)))

    def utilization(self, index):
        value = self.nvml.nvmlDeviceGetUtilizationRates(self.handle(index))
        return {"gpu_percent": value.gpu, "memory_percent": value.memory}

    def memory(self, index):
        value = self.nvml.nvmlDeviceGetMemoryInfo(self.handle(index))
        return {"used_bytes": value.used, "total_bytes": value.total}

    def temperature(self, index):
        return self.nvml.nvmlDeviceGetTemperature(
            self.handle(index), self.nvml.NVML_TEMPERATURE_GPU
        )

    def power(self, index):
        return self.nvml.nvmlDeviceGetPowerUsage(self.handle(index)) / 1000.0


class GpuTelemetryProvider:
    def __init__(self, adapter=None):
        self.adapter = adapter
        self._capability: GpuCapability | None = None

    def detect(self) -> GpuCapability:
        if self._capability is not None:
            return self._capability
        try:
            if self.adapter is None:
                self.adapter = _PynvmlAdapter()
            self.adapter.initialize()
            self.adapter.count()
        except ImportError as exc:
            self._capability = GpuCapability("unsupported", str(exc))
        except PermissionError as exc:
            self._capability = GpuCapability("permission_denied", str(exc))
        except Exception as exc:
            self._capability = GpuCapability("driver_error", str(exc))
        else:
            self._capability = GpuCapability("available")
        return self._capability

    def sample(self) -> list[TelemetrySample]:
        if self.detect().state != "available":
            return []
        samples = []
        for index in range(self.adapter.count()):
            metrics = {}
            capabilities = {"utilization", "memory"}
            metrics.update(self.adapter.utilization(index))
            metrics.update(self.adapter.memory(index))
            for name, capability, getter in (
                ("temperature_c", "temperature", self.adapter.temperature),
                ("power_watts", "power", self.adapter.power),
            ):
                try:
                    metrics[name] = getter(index)
                except Exception:
                    continue
                capabilities.add(capability)
            samples.append(
                TelemetrySample(
                    scope="gpu",
                    scope_id=str(index),
                    metrics=metrics,
                    capabilities=capabilities,
                )
            )
        return samples
