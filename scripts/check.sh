#!/usr/bin/env bash
# 兼容入口：按当前系统分发到 scripts/linux/check.sh 或 scripts/macos/check.sh。
set -Eeuo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
case $(uname -s 2>/dev/null || echo unknown) in
    Linux) exec bash "$root/scripts/linux/check.sh" "$@" ;;
    Darwin) exec bash "$root/scripts/macos/check.sh" "$@" ;;
    *)
        echo "错误：scripts/check.sh 仅支持 Linux 与 macOS；Windows 请使用 scripts\\check.bat。" >&2
        exit 1
        ;;
esac
