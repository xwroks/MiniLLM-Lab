from __future__ import annotations

import subprocess
import sys
from pathlib import Path


def test_importing_idle_control_plane_does_not_load_torch():
    root = Path(__file__).resolve().parents[2]
    code = "import sys; from llm_lab.console.app import create_console_app; print('torch' in sys.modules)"
    completed = subprocess.run(
        # 并行跑测试时解释器冷启动会变慢，30 秒太紧会变成随机失败
        [sys.executable, "-c", code],
        cwd=root,
        capture_output=True,
        text=True,
        timeout=60,
    )
    assert completed.returncode == 0, completed.stderr
    assert completed.stdout.strip() == "False"
