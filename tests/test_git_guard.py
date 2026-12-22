from __future__ import annotations

import os
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
GUARD = ROOT / "scripts" / "git_guard.py"
EXPECTED_EMAIL = "236943744+xwroks@users.noreply.github.com"
PROHIBITED = bytes.fromhex("636c61756465").decode("ascii")


def _run_guard(tmp_path: Path, message: str, name: str = "xwroks", email: str = EXPECTED_EMAIL):
    msg = tmp_path / "COMMIT_EDITMSG"
    msg.write_text(message, encoding="utf-8")
    env = os.environ.copy()
    env.update(
        {
            "GIT_AUTHOR_NAME": name,
            "GIT_AUTHOR_EMAIL": email,
            "GIT_COMMITTER_NAME": name,
            "GIT_COMMITTER_EMAIL": email,
        }
    )
    return subprocess.run(
        [sys.executable, str(GUARD), str(msg)],
        cwd=ROOT,
        env=env,
        capture_output=True,
        text=True,
        encoding="utf-8",
    )


def test_guard_accepts_repository_owner(tmp_path: Path):
    result = _run_guard(tmp_path, "chore: normal change")
    assert result.returncode == 0, result.stderr


def test_guard_rejects_prohibited_marker_in_message(tmp_path: Path):
    result = _run_guard(tmp_path, f"feat: add {PROHIBITED} helper")
    assert result.returncode != 0
    assert "commit blocked" in result.stderr


def test_guard_rejects_unexpected_identity(tmp_path: Path):
    result = _run_guard(
        tmp_path, "chore: normal change", name="other-user", email="other@example.com"
    )
    assert result.returncode != 0
    assert "commit blocked" in result.stderr
