from __future__ import annotations

import json

from llm_lab.console.workers.control import ControlFile, ControlReader


def test_control_reader_only_returns_new_revision(tmp_path):
    control = ControlFile(tmp_path / "control.json")
    control.request("terminate", 2)
    reader = ControlReader(control.path)

    assert reader.read_if_new(1).revision == 2
    assert reader.read_if_new(2) is None


def test_control_file_atomically_replaces_complete_json(tmp_path):
    control = ControlFile(tmp_path / "control.json")
    control.request("pause", 1)
    control.request("terminate", 2)

    payload = json.loads(control.path.read_text(encoding="utf-8"))
    assert payload == {"action": "terminate", "revision": 2}
    assert list(tmp_path.glob("*.tmp")) == []


def test_control_revision_must_increase(tmp_path):
    control = ControlFile(tmp_path / "control.json")
    control.request("pause", 2)

    try:
        control.request("terminate", 2)
    except ValueError as exc:
        assert "递增" in str(exc)
    else:
        raise AssertionError("相同 revision 应被拒绝")


def test_concurrent_requests_never_leave_an_older_revision(tmp_path):
    from concurrent.futures import ThreadPoolExecutor

    path = tmp_path / "control.json"

    def write(revision: int) -> None:
        try:
            ControlFile(path).request("terminate" if revision == 2 else "pause", revision)
        except ValueError:
            # 较新的 revision 先写入时，旧请求会被严格递增检查拒绝。
            pass

    for _ in range(20):
        path.unlink(missing_ok=True)
        with ThreadPoolExecutor(max_workers=2) as pool:
            list(pool.map(write, (1, 2)))
        assert ControlReader(path).read_if_new(0).revision == 2


def test_control_reader_retries_windows_permission_error(tmp_path, monkeypatch):
    import llm_lab.console.workers.control as control

    ControlFile(tmp_path / "control.json").request("pause", 1)
    original_read = type(tmp_path).read_text
    calls = []

    def flaky_read(self, *args, **kwargs):
        calls.append(1)
        if len(calls) == 1:
            raise PermissionError("writer is replacing")
        return original_read(self, *args, **kwargs)

    monkeypatch.setattr(type(tmp_path), "read_text", flaky_read)
    monkeypatch.setattr(control.time, "sleep", lambda _seconds: None)

    request = ControlReader(tmp_path / "control.json").read_if_new(0)
    assert request is not None and request.revision == 1
    assert len(calls) == 2


def test_control_replace_retries_windows_permission_error(tmp_path, monkeypatch):
    import llm_lab.console.workers.control as control

    calls = []

    def flaky_replace(source, target):
        calls.append((source, target))
        if len(calls) == 1:
            raise PermissionError("target is being read")
        return original_replace(source, target)

    import os

    original_replace = os.replace
    monkeypatch.setattr(control.os, "replace", flaky_replace)
    monkeypatch.setattr(control.time, "sleep", lambda _seconds: None)

    ControlFile(tmp_path / "control.json").request("pause", 1)

    assert len(calls) == 2
    assert json.loads((tmp_path / "control.json").read_text(encoding="utf-8")) == {
        "action": "pause",
        "revision": 1,
    }
