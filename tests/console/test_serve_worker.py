from __future__ import annotations

import socket

import pytest
from pydantic import ValidationError

from llm_lab.console.domain.models import ServeTaskSpec
from llm_lab.console.workers.serve import run_serve_worker


def test_busy_port_fails_cleanly():
    with socket.socket() as occupied:
        occupied.bind(("127.0.0.1", 0))
        occupied.listen()
        port = occupied.getsockname()[1]
        result = run_serve_worker(
            ServeTaskSpec(type="serve", checkpoint_id="cp", port=port),
            invoke=lambda spec: None,
            validate_checkpoint=False,
        )

    assert result.status == "failed"
    assert result.error_code == "port_in_use"


def test_serve_spec_rejects_non_loopback_host():
    with pytest.raises(ValidationError):
        ServeTaskSpec(
            type="serve", checkpoint_id="cp", host="0.0.0.0", port=8998
        )
