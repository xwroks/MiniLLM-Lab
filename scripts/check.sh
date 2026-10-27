#!/usr/bin/env bash
# 本地质量门禁（Linux/macOS），与 scripts/check.bat 等价。
# 用法：bash scripts/check.sh
set -euo pipefail

cd "$(dirname "$0")/.."

if [ ! -x ".venv/bin/python" ]; then
    echo "[FAIL] virtualenv missing. Run: uv sync"
    exit 1
fi

echo "[1/8] ruff check"
uv run ruff check .

echo "[2/8] ruff format check"
uv run ruff format --check .

echo "[3/8] pytest"
uv run pytest -q

echo "[4/8] docs link and anchor audit"
uv run python scripts/audit/check_links.py

echo "[5/8] docs command audit"
uv run python scripts/audit/check_commands.py

echo "[6/8] regenerate exercise table from labs"
uv run python scripts/generate_exercises.py

echo "[7/8] rebuild tutorial site"
uv run python docs/v1/build.py

echo "[8/8] verify committed site matches sources"
uv run pytest -q tests/test_v1_tutorial.py

echo
echo "[PASS] all checks passed"
