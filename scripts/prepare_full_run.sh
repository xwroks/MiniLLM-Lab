#!/usr/bin/env bash
set -Eeuo pipefail
dry_run=0; offline=0; with_monitoring=0; allow_cpu=0
config=""; report_dir="runs/readiness"
while (($#)); do
  case "$1" in
    --dry-run) dry_run=1 ;;
    --offline) offline=1 ;;
    --with-monitoring) with_monitoring=1 ;;
    --allow-cpu) allow_cpu=1 ;;
    --config) shift; config=${1:?missing config path} ;;
    --report-dir) shift; report_dir=${1:?missing report directory} ;;
    -h|--help) echo "usage: $0 [--dry-run] [--offline] [--with-monitoring] [--allow-cpu] [--config PATH]"; exit 0 ;;
    *) echo "unknown option: $1" >&2; exit 2 ;;
  esac
  shift
done
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
cd "$root"

if [[ $(uname -s 2>/dev/null || echo unknown) == Darwin ]]; then
  if [[ $(uname -m 2>/dev/null) != arm64 ]]; then
    if [[ $(sysctl -in sysctl.proc_translated 2>/dev/null || echo 0) == 1 ]]; then
      echo "错误：当前终端运行在 Rosetta (x86_64) 下，请改用原生 arm64 shell，例如：arch -arm64 /bin/bash scripts/prepare_full_run.sh" >&2
    else
      echo "错误：当前 PyTorch 只提供 Apple Silicon (arm64) 的 macOS 轮子；Intel Mac 不在支持范围。" >&2
    fi
    exit 1
  fi
  macos_major=$(sw_vers -productVersion 2>/dev/null | cut -d. -f1)
  if [[ ${macos_major:-0} -lt 11 ]]; then
    echo "错误：当前 PyTorch 的 macOS 轮子要求 macOS 11+。" >&2
    exit 1
  fi
  if [[ $allow_cpu == 0 ]]; then
    allow_cpu=1
    echo "macOS detected: CUDA is unavailable; enabling CPU fallback (--allow-cpu)."
  fi
elif [[ $allow_cpu == 0 ]] && ! command -v nvidia-smi >/dev/null 2>&1; then
  allow_cpu=1
  echo "No NVIDIA GPU detected; enabling CPU fallback (--allow-cpu)."
fi
uv_bin=${LLM_LAB_UV:-$(command -v uv || true)}
if [[ -z $uv_bin ]]; then
    for candidate in "${UV_INSTALL_DIR:-}" "${XDG_BIN_HOME:-}" "$HOME/.local/bin"; do
        if [[ -n $candidate && -x $candidate/uv ]]; then
            uv_bin=$candidate/uv
            break
        fi
    done
fi
[[ -n $uv_bin ]] || { echo "uv not found; run setup.sh first" >&2; exit 1; }
if [[ $with_monitoring == 1 ]]; then
  sync=(sync --frozen --extra monitoring); [[ $offline == 1 ]] && sync+=(--offline)
  "$uv_bin" "${sync[@]}"
fi
mkdir -p "$report_dir"
stamp=$(date +%Y%m%d-%H%M%S)
doctor_report="$report_dir/doctor-$stamp.json"
ready_report="$report_dir/pretrain-$stamp.json"
"$uv_bin" run --no-sync MiniLLM-Lab doctor --format json --output "$doctor_report"
if [[ $dry_run == 0 ]]; then
  prepare=(run --no-sync MiniLLM-Lab prepare); [[ -n $config ]] && prepare+=(--config "$config"); [[ $offline == 1 ]] && prepare+=(--offline)
  "$uv_bin" "${prepare[@]}"
  if [[ $allow_cpu == 0 ]]; then
    benchmark=(run --no-sync MiniLLM-Lab benchmark --profile minimal --steps 1 --warmup 1 --cuda-only --output "$report_dir/gpu-smoke-$stamp.json")
    [[ -n $config ]] && benchmark+=(--config "$config")
    "$uv_bin" "${benchmark[@]}"
  fi
fi
ready=(run --no-sync MiniLLM-Lab ready --stage pretrain --format json --output "$ready_report")
[[ -n $config ]] && ready+=(--config "$config"); [[ $allow_cpu == 1 ]] && ready+=(--allow-cpu)
"$uv_bin" "${ready[@]}"
cp "$ready_report" "$report_dir/latest.json"
echo "Pretrain prerequisites are ready. Report: $ready_report"
