from __future__ import annotations

from concurrent.futures import ThreadPoolExecutor

from llm_lab.console.domain.models import ResourceClass
from llm_lab.console.store.database import Database
from llm_lab.console.supervisor.resources import ResourceArbiter


def make_arbiter(tmp_path):
    database = Database(tmp_path / "console.sqlite3")
    database.migrate()
    return ResourceArbiter(database)


def test_only_one_gpu_lease_wins_under_race(tmp_path):
    arbiter = make_arbiter(tmp_path)

    with ThreadPoolExecutor(max_workers=2) as pool:
        leases = list(
            pool.map(
                lambda task_id: arbiter.try_acquire(
                    task_id, ResourceClass.GPU_EXCLUSIVE
                ),
                ["a", "b"],
            )
        )

    assert sum(lease is not None for lease in leases) == 1


def test_lightweight_can_run_with_gpu_task(tmp_path):
    arbiter = make_arbiter(tmp_path)

    assert arbiter.try_acquire("gpu", ResourceClass.GPU_EXCLUSIVE)
    assert arbiter.try_acquire("doctor", ResourceClass.LIGHTWEIGHT)


def test_release_allows_next_heavy_task(tmp_path):
    arbiter = make_arbiter(tmp_path)
    first = arbiter.try_acquire("a", ResourceClass.CPU_HEAVY)
    assert first is not None
    assert arbiter.try_acquire("b", ResourceClass.CPU_HEAVY) is None

    arbiter.release(first)

    assert arbiter.try_acquire("b", ResourceClass.CPU_HEAVY) is not None


def test_wrong_task_cannot_release_another_lease(tmp_path):
    arbiter = make_arbiter(tmp_path)
    lease = arbiter.try_acquire("owner", ResourceClass.GPU_EXCLUSIVE)
    assert lease is not None

    impostor = lease.__class__(
        task_id="other",
        resource_class=lease.resource_class,
        token=lease.token,
        persistent=lease.persistent,
    )
    assert not arbiter.release(impostor)
    assert arbiter.try_acquire("next", ResourceClass.GPU_EXCLUSIVE) is None
