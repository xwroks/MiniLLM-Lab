#!/usr/bin/env bash
# 兼容入口：按当前系统分发到 scripts/linux|macos/prepare_full_run.sh。
set -Eeuo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
case $(uname -s 2>/dev/null || echo unknown) in
    Linux) exec bash "$root/scripts/linux/prepare_full_run.sh" "$@" ;;
    Darwin) exec bash "$root/scripts/macos/prepare_full_run.sh" "$@" ;;
    *)
        echo "错误：scripts/prepare_full_run.sh 仅支持 Linux 与 macOS；Windows 请使用 scripts\\prepare_full_run.bat。" >&2
        exit 1
        ;;
esac
