#!/usr/bin/env bash
# 正式预训练。
set -Eeuo pipefail

source "$(dirname -- "${BASH_SOURCE[0]}")/_common.sh"

profile=auto
resume=0
config=""
output_dir=""

while (($#)); do
    case "$1" in
        --profile)
            shift
            profile=${1:?missing profile}
            ;;
        --resume) resume=1 ;;
        --config)
            shift
            config=${1:?missing config path}
            ;;
        --output-dir)
            shift
            output_dir=${1:?missing output directory}
            ;;
        -h | --help)
            echo "usage: $0 [--profile auto|minimal|balanced|throughput] [--resume] [--config PATH] [--output-dir PATH]"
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
posix_start_stage pretrain "$profile" "$resume" "$config" "$output_dir"
