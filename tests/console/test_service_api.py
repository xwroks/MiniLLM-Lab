from __future__ import annotations

from fastapi.testclient import TestClient

from llm_lab.console.app import ConsoleSettings, create_console_app
from llm_lab.console.domain.models import ServeTaskSpec


def test_service_api_lists_loopback_service_without_proxying(tmp_path):
    project = tmp_path / "project"
    project.mkdir()
    app = create_console_app(
        ConsoleSettings(
            project_root=project,
            state_dir=tmp_path / "state",
            host="127.0.0.1",
            port=8765,
            session_token="test-secret-token",
            allowed_origins={"http://testserver"},
            allowed_hosts={"testserver"},
        )
    )
    app.state.console_runtime.repository.create(
        ServeTaskSpec(type="serve", checkpoint_id="cp", port=8998), "serve-1"
    )
    headers = {
        "X-Console-Token": "test-secret-token",
        "Host": "testserver",
    }

    with TestClient(app) as client:
        response = client.get("/api/console/v1/services", headers=headers)

    assert response.status_code == 200
    assert response.json()["items"][0]["url"] == "http://127.0.0.1:8998"
