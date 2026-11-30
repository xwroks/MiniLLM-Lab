from __future__ import annotations

import json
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


def test_config_api_returns_field_paths(tmp_path):
    with make_client(tmp_path) as client:
        response = client.post(
            "/api/console/v1/configs/validate",
            headers=HEADERS,
            json={"training": {"pretrain": {"epochs": 0}}},
        )
    assert response.status_code == 422
    assert response.json()["field_errors"][0]["path"] == "training.pretrain.epochs"


def test_config_file_endpoints_validate_and_resolve_known_files(tmp_path):
    with make_client(tmp_path) as client:
        validated = client.post(
            "/api/console/v1/configs/file/validate", headers=HEADERS, json={"id": "user"}
        )
        resolved = client.post(
            "/api/console/v1/configs/file/resolve", headers=HEADERS, json={"id": "user"}
        )
        missing = client.post(
            "/api/console/v1/configs/file/validate", headers=HEADERS, json={"id": "missing"}
        )

    assert validated.status_code == 200
    assert validated.json()["valid"] is True
    assert resolved.status_code == 200
    assert "runtime_plan" in resolved.json()
    assert missing.status_code == 404


def test_data_api_indexes_known_manifests_only(tmp_path):
    processed = PROJECT_ROOT / "data" / "processed"
    processed.mkdir(parents=True, exist_ok=True)
    manifest = processed / "console_test_meta.json"
    manifest.write_text(
        json.dumps(
            {
                "format_version": 1,
                "stage": "pretrain",
                "count": 2,
                "seq_len": 16,
                "files": {"tokens": "console-test.bin"},
                "tokenizer_fingerprint": "abc",
                "source": "test",
            }
        ),
        encoding="utf-8",
    )
    try:
        with make_client(tmp_path) as client:
            response = client.get("/api/console/v1/data", headers=HEADERS)
        assert response.status_code == 200
        assert any(item["name"] == manifest.name for item in response.json()["items"])
    finally:
        manifest.unlink(missing_ok=True)


def test_default_config_alias_points_to_core_default(tmp_path):
    from llm_lab.console.workers.paths import resolve_config_ref

    path = resolve_config_ref("default")
    assert path is not None and path.is_file()
    assert path.name == "default_config.yaml"
    assert path.parent.name == "core"


def test_config_api_lists_and_validates_default_config(tmp_path):
    with make_client(tmp_path) as client:
        listed = client.get("/api/console/v1/configs", headers=HEADERS)
        validated = client.post(
            "/api/console/v1/configs/file/validate", headers=HEADERS, json={"id": "default"}
        )
        resolved = client.post(
            "/api/console/v1/configs/file/resolve", headers=HEADERS, json={"id": "default"}
        )

    assert listed.status_code == 200
    assert "default" in {item["id"] for item in listed.json()["items"]}
    assert validated.status_code == 200
    assert validated.json()["valid"] is True
    assert resolved.status_code == 200
    assert "runtime_plan" in resolved.json()
