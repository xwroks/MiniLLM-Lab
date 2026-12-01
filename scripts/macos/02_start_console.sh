#!/usr/bin/env bash
# 启动 Web 训练控制台。
set -Eeuo pipefail

source "$(dirname -- "${BASH_SOURCE[0]}")/_common.sh"

port=0
no_open=0
while (($#)); do
    case "$1" in
        --port)
            shift
            port=${1:?missing port}
            ;;
        --no-open) no_open=1 ;;
        -h | --help)
            echo "usage: $0 [--port 8765] [--no-open]"
            exit 0
            ;;
        *)
            echo "unknown option: $1" >&2
            exit 2
            ;;
    esac
    shift
done

posix_init "$ROOT"
"$LLMLAB_EXE" doctor

console_args=(console --host 127.0.0.1 --port "$port")
if [[ $no_open == 1 ]]; then
    console_args+=(--no-open)
fi
"$LLMLAB_EXE" "${console_args[@]}"
