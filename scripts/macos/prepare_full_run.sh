#!/usr/bin/env bash
# 正式训练准备（macOS Apple Silicon，CPU）。
set -Eeuo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd -P)
# shellcheck source=../_posix_common.sh
source "$root/scripts/_posix_common.sh"

posix_parse_prepare_args "scripts/macos/prepare_full_run.sh" "$@"
posix_require_platform macos
posix_run_prepare "$root" macos
