from __future__ import annotations

from fastapi.testclient import TestClient

from llm_lab.console.app import ConsoleSettings, create_console_app


def test_mutation_requires_token_origin_and_loopback_host(tmp_path):
    app = create_console_app(
        ConsoleSettings(
            project_root=tmp_path,
            state_dir=tmp_path / "state",
            host="127.0.0.1",
            port=8765,
            session_token="test-secret-token",
            allowed_origins={"http://testserver"},
            allowed_hosts={"testserver"},
        )
    )
    with TestClient(app) as client:
        assert client.post("/api/console/v1/tasks", json={"type": "doctor"}).status_code == 403
        assert (
            client.post(
                "/api/console/v1/tasks",
                headers={"X-Console-Token": "test-secret-token", "Host": "testserver"},
                json={"type": "doctor"},
            ).status_code
            == 403
        )


def test_task_paths_are_aliases_not_arbitrary_files(tmp_path):
    app = create_console_app(
        ConsoleSettings(
            project_root=tmp_path,
            state_dir=tmp_path / "state",
            host="127.0.0.1",
            port=8765,
            session_token="test-secret-token",
            allowed_origins={"http://testserver"},
            allowed_hosts={"testserver"},
        )
    )
    headers = {
        "X-Console-Token": "test-secret-token",
        "Origin": "http://testserver",
        "Host": "testserver",
        "Idempotency-Key": "unsafe-path",
    }
    with TestClient(app) as client:
        response = client.post(
            "/api/console/v1/tasks",
            headers=headers,
            json={"type": "prepare", "config_ref": "../../secret.yaml"},
        )
    assert response.status_code == 422
