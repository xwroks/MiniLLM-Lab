#!/usr/bin/env bash
# 本地质量门禁（Linux）。
set -Eeuo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd -P)
# shellcheck source=../_posix_common.sh
source "$root/scripts/_posix_common.sh"
posix_require_platform linux
posix_run_gate "$root" linux
