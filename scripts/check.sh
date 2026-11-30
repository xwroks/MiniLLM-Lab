#!/usr/bin/env bash
# 本地质量门禁（Linux/macOS），与 scripts/check.bat 等价。
# 用法：bash scripts/check.sh
set -euo pipefail

cd "$(dirname "$0")/.."

uv_bin=${LLM_LAB_UV:-$(command -v uv || true)}
if [[ -z $uv_bin ]]; then
    for candidate in "${UV_INSTALL_DIR:-}" "${XDG_BIN_HOME:-}" "$HOME/.local/bin"; do
        if [[ -n $candidate && -x $candidate/uv ]]; then
            uv_bin=$candidate/uv
            break
        fi
    done
fi
[[ -n $uv_bin ]] || { echo "[FAIL] uv not found. Install it from https://astral.sh/uv" >&2; exit 1; }

if [ ! -x ".venv/bin/python" ]; then
    echo "[FAIL] virtualenv missing. Run: uv sync"
    exit 1
fi

echo "[1/12] snapshot worktree state"
SNAPSHOT="$(mktemp "${TMPDIR:-/tmp}/minillm-lab-worktree.XXXXXX")"
"$uv_bin" run python scripts/worktree_snapshot.py snapshot "$SNAPSHOT"

echo "[2/12] ruff check"
"$uv_bin" run ruff check .

echo "[3/12] ruff format check"
"$uv_bin" run ruff format --check .

echo "[4/12] pytest and chart runtime tests"
PYTEST_PARALLEL="$("$uv_bin" run python scripts/pytest_workers.py)"
"$uv_bin" run pytest -q $PYTEST_PARALLEL ${LLM_LAB_PYTEST_ARGS:-}
if command -v node >/dev/null 2>&1; then
    node_major=$(node -p 'process.versions.node.split(".")[0]' 2>/dev/null || echo 0)
    if [ "${node_major:-0}" -lt 22 ]; then
        echo "[SKIP] Node ${node_major} < 22 - install Node 22+ to run chart runtime tests"
    else
        node --test "docs/v2/charts/tests/*.test.mjs"
    fi
else
    echo "[SKIP] node not found - chart runtime unit tests not run"
fi

echo "[5/12] docs link and anchor audit"
"$uv_bin" run python scripts/audit/check_links.py

echo "[6/12] docs command audit"
"$uv_bin" run python scripts/audit/check_commands.py
"$uv_bin" run python scripts/audit/check_names.py
"$uv_bin" run python scripts/audit/check_figures.py

echo "[7/12] verify HISTORY anchors from git tags"
"$uv_bin" run python docs/v2/sync_history.py --check

echo "[8/12] regenerate exercise table and module map"
"$uv_bin" run python scripts/generate_exercises.py
"$uv_bin" run python scripts/generate_module_map.py

echo "[9/12] rebuild tutorial site (chart data first)"
"$uv_bin" run python scripts/export_chart_data.py
"$uv_bin" run python docs/v2/build.py

echo "[10/12] rebuild build tutorial site"
"$uv_bin" run python docs/build/build.py

echo "[11/12] verify committed site matches sources"
"$uv_bin" run pytest -q tests/test_v2_tutorial.py

echo "[12/12] verify worktree is unchanged by the checks"
"$uv_bin" run python scripts/worktree_snapshot.py verify "$SNAPSHOT"
rm -f "$SNAPSHOT"

echo
echo "[PASS] all checks passed"
