#!/usr/bin/env bash
# 本地质量门禁（Linux/macOS），与 scripts/check.bat 等价。
# 用法：bash scripts/check.sh
set -euo pipefail

cd "$(dirname "$0")/.."

if [ ! -x ".venv/bin/python" ]; then
    echo "[FAIL] virtualenv missing. Run: uv sync"
    exit 1
fi

echo "[1/10] ruff check"
uv run ruff check .

echo "[2/10] ruff format check"
uv run ruff format --check .

echo "[3/10] pytest"
uv run pytest -q

echo "[4/10] docs link and anchor audit"
uv run python scripts/audit/check_links.py

echo "[5/10] docs command audit"
uv run python scripts/audit/check_commands.py

echo "[6/10] sync HISTORY anchors from git tags"
uv run python docs/v1/sync_history.py

echo "[7/10] regenerate exercise table and module map"
uv run python scripts/generate_exercises.py
uv run python scripts/generate_module_map.py

echo "[8/10] rebuild tutorial site"
uv run python docs/v1/build.py

echo "[9/10] rebuild build tutorial site"
uv run python docs/build/build.py

echo "[10/10] verify committed site matches sources"
uv run pytest -q tests/test_v1_tutorial.py

echo
echo "[PASS] all checks passed"
