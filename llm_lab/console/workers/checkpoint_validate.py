"""在隔离子进程中读取 checkpoint 元数据。"""

from __future__ import annotations

import json
import sys
from pathlib import Path


def main(argv: list[str] | None = None) -> int:
    import torch

    path = Path((argv or sys.argv[1:])[0])
    payload = torch.load(path, map_location="cpu", weights_only=True)
    print(
        json.dumps(
            {
                "format_version": payload.get("format_version"),
                "compatibility": payload.get("compatibility"),
                "trainer_state": payload.get("trainer_state"),
            },
            ensure_ascii=False,
        )
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
