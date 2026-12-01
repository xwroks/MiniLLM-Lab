#!/usr/bin/env bash
# 启动 OpenAI 兼容推理服务。
set -Eeuo pipefail

source "$(dirname -- "${BASH_SOURCE[0]}")/_common.sh"

checkpoint=""
config=""
port=8998
max_concurrency=1

while (($#)); do
    case "$1" in
        --checkpoint)
            shift
            checkpoint=${1:?missing checkpoint path}
            ;;
        --config)
            shift
            config=${1:?missing config path}
            ;;
        --port)
            shift
            port=${1:?missing port}
            ;;
        --max-concurrency)
            shift
            max_concurrency=${1:?missing max concurrency}
            ;;
        -h | --help)
            echo "usage: $0 [--checkpoint PATH] [--config PATH] [--port 8998] [--max-concurrency 1]"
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
if [[ -z $checkpoint ]]; then
    for name in dpo_best sft_best pretrain_best; do
        if [[ -z $checkpoint && -f "checkpoints/$name.pth" ]]; then
            checkpoint="checkpoints/$name.pth"
        fi
    done
fi
if [[ -z $checkpoint || ! -f $checkpoint ]]; then
    echo "No trained checkpoint found. Complete at least pretraining or pass --checkpoint." >&2
    exit 1
fi
checkpoint="$(cd -- "$(dirname -- "$checkpoint")" && pwd -P)/$(basename -- "$checkpoint")"

serve_args=(serve --checkpoint "$checkpoint" --host 127.0.0.1 --port "$port" --max-concurrency "$max_concurrency")
if [[ -n $config ]]; then
    serve_args+=(--config "$config")
fi
"$LLMLAB_EXE" "${serve_args[@]}"
