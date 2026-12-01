#!/usr/bin/env bash
# 发布入口（Linux）。
set -Eeuo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd -P)
# shellcheck source=../_posix_common.sh
source "$root/scripts/_posix_common.sh"
posix_require_platform linux
posix_release "$root" "$@"
