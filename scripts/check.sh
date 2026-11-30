#!/usr/bin/env bash
# 本地质量门禁（Linux/macOS），与 scripts/check.bat 等价。
# 用法：bash scripts/check.sh
set -euo pipefail

cd "$(dirname "$0")/.."

if [ ! -x ".venv/bin/python" ]; then
    echo "[FAIL] virtualenv missing. Run: uv sync"
    exit 1
fi

echo "[1/12] snapshot worktree state"
SNAPSHOT="$(mktemp)"
uv run python scripts/worktree_snapshot.py snapshot "$SNAPSHOT"

echo "[2/12] ruff check"
uv run ruff check .

echo "[3/12] ruff format check"
uv run ruff format --check .

echo "[4/12] pytest and chart runtime tests"
PYTEST_PARALLEL="$(uv run python scripts/pytest_workers.py)"
uv run pytest -q $PYTEST_PARALLEL ${LLM_LAB_PYTEST_ARGS:-}
if command -v node >/dev/null 2>&1; then
    node --test "docs/v2/charts/tests/*.test.mjs"
else
    echo "[SKIP] node not found - chart runtime unit tests not run"
fi

echo "[5/12] docs link and anchor audit"
uv run python scripts/audit/check_links.py

echo "[6/12] docs command audit"
uv run python scripts/audit/check_commands.py
uv run python scripts/audit/check_names.py
uv run python scripts/audit/check_figures.py

echo "[7/12] verify HISTORY anchors from git tags"
uv run python docs/v2/sync_history.py --check

echo "[8/12] regenerate exercise table and module map"
uv run python scripts/generate_exercises.py
uv run python scripts/generate_module_map.py

echo "[9/12] rebuild tutorial site (chart data first)"
uv run python scripts/export_chart_data.py
uv run python docs/v2/build.py

echo "[10/12] rebuild build tutorial site"
uv run python docs/build/build.py

echo "[11/12] verify committed site matches sources"
uv run pytest -q tests/test_v2_tutorial.py

echo "[12/12] verify worktree is unchanged by the checks"
uv run python scripts/worktree_snapshot.py verify "$SNAPSHOT"
rm -f "$SNAPSHOT"

echo
echo "[PASS] all checks passed"
