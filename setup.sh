#!/usr/bin/env bash
# 兼容入口：按当前系统分发到 setup-linux.sh 或 setup-macos.sh。
# 新脚本请直接调用对应平台的独立文件。
set -Eeuo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
case $(uname -s 2>/dev/null || echo unknown) in
    Linux) exec bash "$root/setup-linux.sh" "$@" ;;
    Darwin) exec bash "$root/setup-macos.sh" "$@" ;;
    *)
        echo "错误：当前系统 $(uname -s 2>/dev/null || echo unknown) 不受支持；仅支持 Linux 与 macOS。" >&2
        echo "Windows 请使用 setup.bat。" >&2
        exit 1
        ;;
esac
