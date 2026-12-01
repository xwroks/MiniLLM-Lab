#!/usr/bin/env bash
# 构建控制台前端、同步静态资源并打 wheel（macOS）。
set -Eeuo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd -P)
# shellcheck source=../_posix_common.sh
source "$root/scripts/_posix_common.sh"
posix_require_platform macos
posix_build_console "$root"
