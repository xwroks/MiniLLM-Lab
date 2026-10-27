from __future__ import annotations

import subprocess
import sys
from pathlib import Path


def test_importing_idle_control_plane_does_not_load_torch():
    root = Path(__file__).resolve().parents[2]
    code = "import sys; from llm_lab.console.app import create_console_app; print('torch' in sys.modules)"
    completed = subprocess.run(
        [sys.executable, "-c", code], cwd=root, capture_output=True, text=True, timeout=30
    )
    assert completed.returncode == 0, completed.stderr
    assert completed.stdout.strip() == "False"
