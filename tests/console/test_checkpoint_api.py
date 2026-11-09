from __future__ import annotations

from fastapi.testclient import TestClient

from llm_lab.console.app import ConsoleSettings, create_console_app
from llm_lab.console.domain.models import TaskState, TrainTaskSpec

HEADERS = {
    "X-Console-Token": "test-secret-token",
    "Origin": "http://testserver",
    "Host": "testserver",
}


def _app(tmp_path):
    project = tmp_path / "project"
    (project / "checkpoints").mkdir(parents=True)
    (project / "runs").mkdir()
    settings = ConsoleSettings(
        project_root=project,
        state_dir=tmp_path / "state",
        host="127.0.0.1",
        port=8765,
        session_token="test-secret-token",
        allowed_origins={"http://testserver"},
        allowed_hosts={"testserver"},
    )
    return create_console_app(settings)


def test_checkpoint_referenced_by_paused_task_cannot_be_deleted(tmp_path):
    app = _app(tmp_path)
    checkpoint = tmp_path / "project" / "checkpoints" / "latest.pth"
    checkpoint.write_bytes(b"checkpoint")
    repository = app.state.console_runtime.repository
    task = repository.create(TrainTaskSpec(type="train.pretrain"), "paused-task")
    repository.compare_and_set_state(task.id, TaskState.QUEUED, TaskState.PAUSED)
    attempt = repository.create_attempt(task.id)
    repository.finish_attempt(
        attempt.id,
        exit_code=0,
        result={"status": "paused", "checkpoint": str(checkpoint)},
    )

    with TestClient(app) as client:
        checkpoint_id = client.get("/api/console/v1/checkpoints", headers=HEADERS).json()["items"][
            0
        ]["id"]
        response = client.request(
            "DELETE",
            f"/api/console/v1/checkpoints/{checkpoint_id}",
            headers=HEADERS,
            json={"confirmation": "delete"},
        )

    assert response.status_code == 409
    assert response.json()["code"] == "checkpoint_in_use"
    assert checkpoint.exists()


def test_artifact_content_rejects_unknown_media_type(tmp_path):
    app = _app(tmp_path)
    binary = tmp_path / "project" / "runs" / "sample.bin"
    binary.write_bytes(b"binary")

    with TestClient(app) as client:
        items = client.get("/api/console/v1/artifacts", headers=HEADERS).json()["items"]
        artifact_id = next(item["id"] for item in items if item["name"] == "sample.bin")
        response = client.get(f"/api/console/v1/artifacts/{artifact_id}/content", headers=HEADERS)

    assert response.status_code == 415


def test_nested_checkpoint_exposes_relative_path(tmp_path):
    app = _app(tmp_path)
    nested = tmp_path / "project" / "checkpoints" / "pretrain_state"
    nested.mkdir(parents=True)
    (nested / "latest.pth").write_bytes(b"checkpoint")

    with TestClient(app) as client:
        items = client.get("/api/console/v1/checkpoints", headers=HEADERS).json()["items"]

    assert len(items) == 1
    assert items[0]["relative_path"] == "pretrain_state/latest.pth"


def test_relative_path_round_trips_to_the_same_file(tmp_path, monkeypatch):
    project = tmp_path / "project"
    nested = project / "checkpoints" / "pretrain_state"
    nested.mkdir(parents=True)
    target = nested / "latest.pth"
    target.write_bytes(b"checkpoint")
    monkeypatch.chdir(project)

    from llm_lab.console.workers.train import _checkpoint_path

    assert _checkpoint_path("pretrain_state/latest.pth") == target.resolve()
