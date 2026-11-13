"""把本地数据转换成 MiniLLM-Lab 训练格式的命令行入口。

示例：
    uv run python scripts/convert_dataset.py --stage pretrain --input corpus.jsonl
    uv run python scripts/convert_dataset.py --stage sft --input sft.jsonl
    uv run python scripts/convert_dataset.py --stage dpo --input pairs.jsonl --dry-run
"""

from __future__ import annotations

import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))

from llm_lab.data.convert import main  # noqa: E402

if __name__ == "__main__":
    raise SystemExit(main())
