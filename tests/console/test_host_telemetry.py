from __future__ import annotations

from llm_lab.console.telemetry.host import Counters, HostTelemetryProvider, derive_rate


def test_counter_reset_does_not_create_negative_rate():
    previous = Counters(at=20, values={"read_bytes": 1000})
    current = Counters(at=21, values={"read_bytes": 10})

    assert derive_rate(previous, current, "read_bytes") is None


def test_host_sample_reports_unavailable_as_capability_not_fake_zero(tmp_path):
    sample = HostTelemetryProvider(tmp_path).sample()

    assert sample.scope == "host"
    assert sample.scope_id == "local"
    assert sample.metrics["disk_total_bytes"] > 0
    assert "disk" in sample.capabilities

