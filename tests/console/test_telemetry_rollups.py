from __future__ import annotations

from datetime import datetime, timedelta, timezone

from llm_lab.console.store.database import Database
from llm_lab.console.store.telemetry import TelemetryRepository
from llm_lab.console.telemetry.models import TelemetrySample


def test_rollup_query_respects_point_limit(tmp_path):
    database = Database(tmp_path / "state.sqlite3")
    database.migrate()
    repository = TelemetryRepository(database)
    start = datetime(2026, 1, 1, tzinfo=timezone.utc)
    for index in range(1200):
        repository.insert(
            TelemetrySample(
                occurred_at=start + timedelta(seconds=index * 10),
                scope="host",
                scope_id="local",
                metrics={"cpu_percent": float(index % 100)},
                capabilities={"cpu"},
            )
        )

    result = repository.query("host", "local", start=None, end=None, max_points=60)

    assert len(result) <= 60
    assert result[0].occurred_at <= result[-1].occurred_at
