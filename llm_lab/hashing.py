"""文件指纹工具。

训练侧的 checkpoint/数据指纹与控制台的产物索引都需要「同一个文件 →
同一个 sha256」，此前在 `training/runner.py` 与 `console/artifacts/indexer.py`
各写了一份一模一样的实现，这里收敛成一处。
"""

from __future__ import annotations

import hashlib
from pathlib import Path

BLOCK_SIZE = 1024 * 1024


def sha256_file(path: str | Path) -> str:
    """分块计算文件的 sha256，返回十六进制字符串。

    分块读取避免把大 checkpoint 一次性读进内存。
    """
    digest = hashlib.sha256()
    with Path(path).open("rb") as handle:
        for block in iter(lambda: handle.read(BLOCK_SIZE), b""):
            digest.update(block)
    return digest.hexdigest()
