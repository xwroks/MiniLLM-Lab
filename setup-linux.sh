#!/usr/bin/env bash
# MiniLLM-Lab Linux 一键部署入口。
set -Eeuo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
# shellcheck source=scripts/_posix_common.sh
source "$root/scripts/_posix_common.sh"

posix_parse_setup_args "setup-linux.sh" "Linux" "$@"
posix_require_platform linux

if [[ $setup_allow_cpu == 0 ]] && ! command -v nvidia-smi >/dev/null 2>&1; then
    setup_allow_cpu=1
    echo "No NVIDIA GPU detected; enabling CPU fallback (--allow-cpu)."
fi

posix_run_setup "$root"
