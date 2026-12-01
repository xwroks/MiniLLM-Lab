#!/usr/bin/env bash
# 由 scripts/macos/*.sh source；不要直接执行。
set -Eeuo pipefail

_macos_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
ROOT=$(cd -- "$_macos_dir/../.." && pwd -P)
# shellcheck source=../_posix_common.sh
source "$ROOT/scripts/_posix_common.sh"
posix_require_platform macos

POSIX_PLATFORM=macos
POSIX_ALLOW_CPU=1
