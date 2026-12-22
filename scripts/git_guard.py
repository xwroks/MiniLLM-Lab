#!/usr/bin/env python3
"""Reject commits whose identity or message would add a prohibited contributor."""

from __future__ import annotations

import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
FORBIDDEN = (
    bytes.fromhex("636c61756465").decode("ascii"),
    bytes.fromhex("616e7468726f706963").decode("ascii"),
)
EXPECTED_NAME = "xwroks"
EXPECTED_EMAIL = "236943744+xwroks@users.noreply.github.com"


def git(*args: str) -> str:
    result = subprocess.run(
        ["git", *args],
        cwd=ROOT,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
    )
    return result.stdout.strip()


def fail(reason: str) -> int:
    print(f"commit blocked: {reason}", file=sys.stderr)
    return 1


def main() -> int:
    if len(sys.argv) < 2:
        return fail("missing commit message file")
    message_file = Path(sys.argv[1])
    message = (
        message_file.read_text(encoding="utf-8", errors="replace") if message_file.exists() else ""
    )
    identities = [git("var", "GIT_AUTHOR_IDENT"), git("var", "GIT_COMMITTER_IDENT")]
    expected_prefix = f"{EXPECTED_NAME} <{EXPECTED_EMAIL}>"
    for ident in identities:
        if not ident.startswith(expected_prefix):
            return fail(f"author/committer must be {expected_prefix}")
    haystack = "\n".join([message, *identities]).lower()
    for token in FORBIDDEN:
        if token.lower() in haystack:
            return fail("prohibited contributor identity or marker found in commit metadata")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
