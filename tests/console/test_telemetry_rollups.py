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


def test_rollups_older_than_retention_are_pruned(tmp_path):
    database = Database(tmp_path / "state.sqlite3")
    database.migrate()
    repository = TelemetryRepository(database)
    old = datetime.now(timezone.utc) - timedelta(days=repository.RETENTION_DAYS + 1)
    repository.insert(
        TelemetrySample(
            occurred_at=old,
            scope="host",
            scope_id="local",
            metrics={"cpu_percent": 1.0},
            capabilities={"cpu"},
        )
    )
    repository._last_prune = float("-inf")
    repository.insert(
        TelemetrySample(
            occurred_at=datetime.now(timezone.utc),
            scope="host",
            scope_id="local",
            metrics={"cpu_percent": 2.0},
            capabilities={"cpu"},
        )
    )

    rows = repository.query("host", "local", start=None, end=None, max_points=100)

    assert len(rows) == 1
    assert rows[0].metrics["cpu_percent"] == 2.0
