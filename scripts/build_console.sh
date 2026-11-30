#!/usr/bin/env bash
# Build the console frontend, refresh the packaged static assets, build a
# wheel and run the release checks. Mirrors scripts/build_console.bat.
# Usage: bash scripts/build_console.sh
set -euo pipefail

cd "$(dirname "$0")/.."
PROJECT_ROOT="$(pwd)"
CONSOLE_ROOT="$PROJECT_ROOT/console"
STAMP="$(date +%Y%m%d-%H%M%S)"
WHEEL_ROOT="$PROJECT_ROOT/dist/console-$STAMP"

uv_bin=${LLM_LAB_UV:-$(command -v uv || true)}
if [[ -z $uv_bin ]]; then
    for candidate in "${UV_INSTALL_DIR:-}" "${XDG_BIN_HOME:-}" "$HOME/.local/bin"; do
        if [[ -n $candidate && -x $candidate/uv ]]; then
            uv_bin=$candidate/uv
            break
        fi
    done
fi
[[ -n $uv_bin ]] || { echo "uv not found. Install it from https://astral.sh/uv" >&2; exit 1; }

echo "[1/5] frontend tests, typecheck and production build"
cd "$CONSOLE_ROOT"
npm run test:run
npm run typecheck
npm run build
cd "$PROJECT_ROOT"

echo "[2/5] sync packaged static assets"
"$uv_bin" run python scripts/sync_console_static.py

echo "[3/5] build wheel"
mkdir -p "$WHEEL_ROOT"
"$uv_bin" build --wheel --out-dir "$WHEEL_ROOT"

echo "[4/5] distribution and idle-resource checks"
"$uv_bin" run pytest -q tests/console/test_distribution.py tests/console/test_idle_resources.py

echo "[5/5] clean generated build artifacts"
rm -rf "$PROJECT_ROOT/build" "$PROJECT_ROOT/MiniLLM_Lab.egg-info"

echo "Console build completed. Wheel: $WHEEL_ROOT"
