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
uv_bin=${LLM_LAB_UV:-$(command -v uv || true)}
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
