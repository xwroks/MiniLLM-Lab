from __future__ import annotations

from pathlib import Path

from fastapi.testclient import TestClient

from llm_lab.console.app import ConsoleSettings, create_console_app

PROJECT_ROOT = Path(__file__).resolve().parents[2]
HEADERS = {
    "X-Console-Token": "test-secret-token",
    "Origin": "http://testserver",
    "Host": "testserver",
}


def make_client(tmp_path):
    return TestClient(
        create_console_app(
            ConsoleSettings(
                project_root=PROJECT_ROOT,
                state_dir=tmp_path / "state",
                host="127.0.0.1",
                port=8765,
                session_token="test-secret-token",
                allowed_origins={"http://testserver"},
                allowed_hosts={"testserver"},
            )
        )
    )


def test_spa_route_returns_index(tmp_path):
    with make_client(tmp_path) as client:
        response = client.get("/training")
    assert response.status_code == 200
    assert "text/html" in response.headers["content-type"]
    assert "MiniLLM-Lab 训练控制台" in response.text


def test_api_404_is_not_spa_html(tmp_path):
    with make_client(tmp_path) as client:
        response = client.get("/api/console/v1/not-real", headers=HEADERS)
    assert response.status_code == 404
    assert response.headers["content-type"].startswith("application/json")
