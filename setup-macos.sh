#!/usr/bin/env bash
# MiniLLM-Lab macOS（Apple Silicon，macOS 11+）一键部署入口。
set -Eeuo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
# shellcheck source=scripts/_posix_common.sh
source "$root/scripts/_posix_common.sh"

posix_parse_setup_args "setup-macos.sh" "macOS" "$@"
posix_require_platform macos
posix_require_apple_silicon

if [[ $setup_allow_cpu == 0 ]]; then
    setup_allow_cpu=1
    echo "macOS detected: CUDA is unavailable; enabling CPU fallback (--allow-cpu)."
fi

posix_run_setup "$root"
