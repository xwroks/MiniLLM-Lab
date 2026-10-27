from __future__ import annotations

from llm_lab.console.alerts.service import AlertService
from llm_lab.console.store.database import Database
from llm_lab.console.telemetry.models import TelemetrySample


def test_repeated_low_disk_samples_update_one_alert(tmp_path):
    database = Database(tmp_path / "state.sqlite3")
    database.migrate()
    service = AlertService(database)
    for free in (2_000_000_000, 1_900_000_000):
        service.evaluate(
            TelemetrySample(
                scope="host",
                scope_id="local",
                metrics={"disk_free_bytes": free, "disk_total_bytes": 100_000_000_000},
                capabilities={"disk"},
            )
        )

    alerts = service.active(code="disk_low")

    assert len(alerts) == 1
    assert alerts[0].severity in {"warning", "critical"}
