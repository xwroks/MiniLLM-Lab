#!/usr/bin/env bash
# 启动前检查：doctor + pretrain ready。
set -Eeuo pipefail

source "$(dirname -- "${BASH_SOURCE[0]}")/_common.sh"

posix_init "$ROOT"

mkdir -p runs/readiness
"$LLMLAB_EXE" doctor --format json --output runs/readiness/doctor-startup.json

ready_args=(ready --stage pretrain --format json --output runs/readiness/pretrain-startup.json)
if [[ $POSIX_ALLOW_CPU == 1 ]]; then
    ready_args+=(--allow-cpu)
fi
"$LLMLAB_EXE" "${ready_args[@]}"

echo "Preflight passed. Continue with 02_start_console.sh or 03_start_pretrain.sh."
