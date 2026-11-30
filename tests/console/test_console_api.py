from __future__ import annotations

import time
from pathlib import Path

from fastapi.testclient import TestClient

from llm_lab.console.app import ConsoleSettings, create_console_app

PROJECT_ROOT = Path(__file__).resolve().parents[2]


def make_client(tmp_path):
    settings = ConsoleSettings(
        project_root=PROJECT_ROOT,
        state_dir=tmp_path / "state",
        host="127.0.0.1",
        port=8765,
        session_token="test-secret-token",
        allowed_origins={"http://testserver"},
        allowed_hosts={"testserver"},
    )
    return TestClient(create_console_app(settings))


def auth_headers(idempotency_key=None):
    headers = {
        "X-Console-Token": "test-secret-token",
        "Origin": "http://testserver",
        "Host": "testserver",
    }
    if idempotency_key:
        headers["Idempotency-Key"] = idempotency_key
    return headers


def wait_for_terminal(client, task_id, timeout=90):
    # doctor worker 需要导入 PyTorch 并跑硬件检查；在并行测试（16 worker）
    # 或冷缓存下 20 秒不够，会把真实回归掩盖成随机超时。
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        response = client.get(f"/api/console/v1/tasks/{task_id}", headers=auth_headers())
        task = response.json()
        if task["state"] in {"completed", "failed", "canceled", "interrupted"}:
            return task
        time.sleep(0.05)
    raise AssertionError("任务未在期限内结束")


def test_mutation_requires_valid_local_session(tmp_path):
    with make_client(tmp_path) as client:
        response = client.post(
            "/api/console/v1/tasks",
            headers={"Origin": "https://evil.test", "Host": "testserver"},
            json={"type": "doctor"},
        )
    assert response.status_code == 403


def test_safe_read_allows_browser_request_without_origin(tmp_path):
    with make_client(tmp_path) as client:
        response = client.get(
            "/api/console/v1/tasks",
            headers={
                "X-Console-Token": "test-secret-token",
                "Host": "testserver",
            },
        )

    assert response.status_code == 200


def test_mutation_without_origin_is_rejected(tmp_path):
    with make_client(tmp_path) as client:
        response = client.post(
            "/api/console/v1/tasks",
            headers={
                "X-Console-Token": "test-secret-token",
                "Host": "testserver",
            },
            json={"type": "doctor"},
        )

    assert response.status_code == 403


def test_duplicate_post_returns_same_task(tmp_path):
    with make_client(tmp_path) as client:
        headers = auth_headers("doctor-1")
        first = client.post("/api/console/v1/tasks", headers=headers, json={"type": "doctor"})
        second = client.post("/api/console/v1/tasks", headers=headers, json={"type": "doctor"})

    assert first.status_code == second.status_code == 201
    assert first.json()["id"] == second.json()["id"]


def test_doctor_task_completes_and_events_replay(tmp_path):
    with make_client(tmp_path) as client:
        created = client.post(
            "/api/console/v1/tasks",
            headers=auth_headers("doctor-complete"),
            json={"type": "doctor"},
        ).json()
        completed = wait_for_terminal(client, created["id"])
        events = client.get(
            f"/api/console/v1/tasks/{created['id']}/events?cursor=0",
            headers=auth_headers(),
        ).json()

    assert completed["state"] == "completed"
    assert [event["event_type"] for event in events["items"]] == [
        "worker.started",
        "worker.completed",
    ]
    assert events["next_cursor"] >= 2


def test_websocket_cursor_replays_only_missing_events(tmp_path):
    with make_client(tmp_path) as client:
        created = client.post(
            "/api/console/v1/tasks",
            headers=auth_headers("doctor-websocket"),
            json={"type": "doctor"},
        ).json()
        wait_for_terminal(client, created["id"])
        all_events = client.get(
            f"/api/console/v1/tasks/{created['id']}/events?cursor=0",
            headers=auth_headers(),
        ).json()["items"]
        first_cursor = all_events[0]["id"]

        with client.websocket_connect(
            f"/ws/console/v1/events?cursor={first_cursor}&token=test-secret-token",
            headers={"Origin": "http://testserver", "Host": "testserver"},
        ) as socket:
            hello = socket.receive_json()
            replayed = socket.receive_json()

    assert hello["type"] == "hello"
    assert replayed["cursor"] > first_cursor
    assert replayed["event"]["event_type"] == "worker.completed"


def test_reusing_idempotency_key_for_different_spec_is_conflict(tmp_path):
    with make_client(tmp_path) as client:
        first = client.post(
            "/api/console/v1/tasks",
            headers=auth_headers("reused-key"),
            json={"type": "doctor"},
        )
        second = client.post(
            "/api/console/v1/tasks",
            headers=auth_headers("reused-key"),
            json={"type": "prepare", "offline": False},
        )

    assert first.status_code == 201
    assert second.status_code == 409


def test_gpu_telemetry_sampling_failure_degrades_without_500(tmp_path):
    from types import SimpleNamespace

    class FailingGpu:
        def sample(self):
            raise RuntimeError("driver vanished")

        def detect(self):
            return SimpleNamespace(state="error")

    with make_client(tmp_path) as client:
        client.app.state.console_runtime.gpu_provider = FailingGpu()
        response = client.get(
            "/api/console/v1/system/telemetry?scope=gpu",
            headers=auth_headers(),
        )

    assert response.status_code == 200
    assert "driver vanished" in response.json()["sampling_error"]
