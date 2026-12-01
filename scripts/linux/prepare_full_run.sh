#!/usr/bin/env bash
# 正式训练准备（Linux）。等价于 scripts/windows/prepare_full_run.bat。
set -Eeuo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd -P)
# shellcheck source=../_posix_common.sh
source "$root/scripts/_posix_common.sh"

posix_parse_prepare_args "scripts/linux/prepare_full_run.sh" "$@"
posix_require_platform linux
posix_run_prepare "$root" linux
