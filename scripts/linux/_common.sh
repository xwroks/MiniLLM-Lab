#!/usr/bin/env bash
# 由 scripts/linux/*.sh source；不要直接执行。
set -Eeuo pipefail

_linux_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
ROOT=$(cd -- "$_linux_dir/../.." && pwd -P)
# shellcheck source=../_posix_common.sh
source "$ROOT/scripts/_posix_common.sh"
posix_require_platform linux

POSIX_PLATFORM=linux
POSIX_ALLOW_CPU=0
if ! command -v nvidia-smi >/dev/null 2>&1; then
    POSIX_ALLOW_CPU=1
fi
