"""P2-1 任务 API 契约收口测试：错误码语义、不派发真实 worker。"""

from __future__ import annotations

from types import SimpleNamespace

from fastapi import FastAPI
from fastapi.testclient import TestClient

from llm_lab.console.api.tasks import router
from llm_lab.console.store.database import Database
from llm_lab.console.store.repositories import TaskRepository


def make_client(tmp_path):
    database = Database(tmp_path / "console.sqlite3")
    database.migrate()
    runtime = SimpleNamespace(
        repository=TaskRepository(database),
        scheduler=None,
        settings=SimpleNamespace(state_dir=tmp_path),
    )
    app = FastAPI()
    app.include_router(router, prefix="/api/console/v1")
    app.state.console_runtime = runtime
    # lifespan 为空:TestClient 只在这三个端点的同步路径上做契约验证
    return TestClient(app)


def doctor_body():
    return {"type": "doctor", "display_name": "环境体检"}


def test_blank_idempotency_key_is_422(tmp_path):
    client = make_client(tmp_path)
    response = client.post(
        "/api/console/v1/tasks",
        headers={"Idempotency-Key": "   "},
        json=doctor_body(),
    )
    assert response.status_code == 422
    assert "idempotency_key" in response.json()["detail"]


def test_action_body_must_carry_action_field(tmp_path):
    client = make_client(tmp_path)
    task = client.post(
        "/api/console/v1/tasks",
        headers={"Idempotency-Key": "k1"},
        json=doctor_body(),
    ).json()

    response = client.post(
        f"/api/console/v1/tasks/{task['id']}/actions",
        json={"confirmation": "force_terminate"},  # 缺 "action" 键
    )
    # 缺键是请求非法(422),不能被「任务不存在(404)」吃掉
    assert response.status_code == 422


def test_action_with_unknown_name_is_422(tmp_path):
    client = make_client(tmp_path)
    task = client.post(
        "/api/console/v1/tasks",
        headers={"Idempotency-Key": "k2"},
        json=doctor_body(),
    ).json()

    response = client.post(
        f"/api/console/v1/tasks/{task['id']}/actions",
        json={"action": "explode"},
    )
    assert response.status_code == 422


def test_action_on_missing_task_is_404(tmp_path):
    client = make_client(tmp_path)
    response = client.post(
        "/api/console/v1/tasks/nonexistent-id/actions",
        json={"action": "cancel"},
    )
    assert response.status_code == 404


def test_force_terminate_requires_exact_confirmation(tmp_path):
    client = make_client(tmp_path)
    task = client.post(
        "/api/console/v1/tasks",
        headers={"Idempotency-Key": "k4"},
        json=doctor_body(),
    ).json()

    # 缺/错 confirmation 是请求体非法(422)，不是任务状态冲突(409)
    response = client.post(
        f"/api/console/v1/tasks/{task['id']}/actions",
        json={"action": "force_terminate"},
    )
    assert response.status_code == 422
    assert "精确确认" in response.json()["detail"]


def test_cancel_action_on_queued_task_succeeds(tmp_path):
    client = make_client(tmp_path)
    task = client.post(
        "/api/console/v1/tasks",
        headers={"Idempotency-Key": "k3"},
        json=doctor_body(),
    ).json()
    assert task["state"] == "queued"

    response = client.post(
        f"/api/console/v1/tasks/{task['id']}/actions",
        json={"action": "cancel"},
    )
    assert response.status_code == 200
    # QUEUED 的取消先进 CANCELING;真正落盘 CANCELED 是调度器
    # 下一 tick 的对账动作(_advance_and_dispatch)——本测试没有调度线程
    assert response.json()["state"] == "canceling"


def test_pause_is_rejected_for_non_training_task(tmp_path):
    from llm_lab.console.domain.models import TaskState

    client = make_client(tmp_path)
    task = client.post(
        "/api/console/v1/tasks",
        headers={"Idempotency-Key": "k-pause-doctor"},
        json=doctor_body(),
    ).json()

    repository = client.app.state.console_runtime.repository
    assert repository.compare_and_set_state(task["id"], TaskState.QUEUED, TaskState.PREPARING)
    assert repository.compare_and_set_state(task["id"], TaskState.PREPARING, TaskState.RUNNING)

    response = client.post(
        f"/api/console/v1/tasks/{task['id']}/actions",
        json={"action": "pause"},
    )
    assert response.status_code == 409
    assert repository.get(task["id"]).state is TaskState.RUNNING
