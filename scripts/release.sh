#!/usr/bin/env bash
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
[[ -n $uv_bin ]] || { echo "uv not found. Install it from https://astral.sh/uv" >&2; exit 1; }

exec "$uv_bin" run python scripts/release.py "$@"
