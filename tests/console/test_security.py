from __future__ import annotations

import os

import pytest

from llm_lab.console.security import (
    InvalidSession,
    PathOutsideRoots,
    PathPolicy,
    SessionGuard,
)


def make_policy(tmp_path):
    runs = tmp_path / "runs"
    runs.mkdir()
    return PathPolicy({"runs": runs})


def test_parent_escape_is_rejected(tmp_path):
    policy = make_policy(tmp_path)

    with pytest.raises(PathOutsideRoots):
        policy.resolve_allowed("runs", "../../secret.txt")


def test_symlink_escape_is_rejected(tmp_path):
    policy = make_policy(tmp_path)
    outside = tmp_path / "outside"
    outside.mkdir()
    link = tmp_path / "runs" / "link"
    try:
        link.symlink_to(outside, target_is_directory=True)
    except OSError as exc:
        pytest.skip(f"当前 Windows 权限不允许创建符号链接: {exc}")

    with pytest.raises(PathOutsideRoots):
        policy.resolve_allowed("runs", "link/file.txt")


def test_unknown_alias_is_rejected(tmp_path):
    policy = make_policy(tmp_path)

    with pytest.raises(PathOutsideRoots):
        policy.resolve_allowed("home", "file.txt")


def test_session_guard_rejects_wrong_origin_host_and_token():
    guard = SessionGuard(
        "secret-token",
        allowed_origins={"http://127.0.0.1:8765"},
        allowed_hosts={"127.0.0.1:8765", "localhost:8765"},
    )

    with pytest.raises(InvalidSession):
        guard.validate("wrong", "http://127.0.0.1:8765", "127.0.0.1:8765")
    with pytest.raises(InvalidSession):
        guard.validate("secret-token", "https://evil.test", "127.0.0.1:8765")
    with pytest.raises(InvalidSession):
        guard.validate("secret-token", "http://127.0.0.1:8765", "evil.test")


def test_session_guard_accepts_allowed_local_request():
    guard = SessionGuard(
        "secret-token",
        allowed_origins={"http://127.0.0.1:8765"},
        allowed_hosts={"127.0.0.1:8765"},
    )

    guard.validate(
        "secret-token", "http://127.0.0.1:8765", "127.0.0.1:8765"
    )
