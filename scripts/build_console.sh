#!/usr/bin/env bash
# 兼容入口：按当前系统分发到 scripts/linux|macos/build_console.sh。
set -Eeuo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
case $(uname -s 2>/dev/null || echo unknown) in
    Linux) exec bash "$root/scripts/linux/build_console.sh" "$@" ;;
    Darwin) exec bash "$root/scripts/macos/build_console.sh" "$@" ;;
    *)
        echo "错误：scripts/build_console.sh 仅支持 Linux 与 macOS；Windows 请使用 scripts\\build_console.bat。" >&2
        exit 1
        ;;
esac
