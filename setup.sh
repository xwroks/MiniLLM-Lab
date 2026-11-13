#!/usr/bin/env bash
set -Eeuo pipefail

with_data=0
with_monitoring=0
offline=0
allow_cpu=0
stages=""
python_version=3.12
skip_python_install=0

usage() {
  cat <<'EOF'
MiniLLM-Lab Linux setup

  ./setup.sh --with-data        # local data/raw or LLM_LAB_DATASET_ID
  ./setup.sh --with-data --stages pretrain,sft
  ./setup.sh --with-monitoring
  ./setup.sh --offline
  ./setup.sh --allow-cpu
  ./setup.sh --python-version 3.12
  ./setup.sh --skip-python-install
EOF
}

while (($#)); do
  case "$1" in
    --with-data) with_data=1 ;;
    --with-monitoring) with_monitoring=1 ;;
    --offline) offline=1 ;;
    --allow-cpu) allow_cpu=1 ;;
    --stages) shift; [[ $# -gt 0 ]] || { echo "missing stage list" >&2; exit 2; }; stages=$1 ;;
    --skip-python-install) skip_python_install=1 ;;
    --python-version) shift; [[ $# -gt 0 ]] || { echo "missing Python version" >&2; exit 2; }; python_version=$1 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
  shift
done

project_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
cd "$project_root"
[[ -f pyproject.toml ]] || { echo "pyproject.toml not found" >&2; exit 2; }
export PYTHONIOENCODING=utf-8

if [[ -x ${LLM_LAB_UV:-} ]]; then
  uv_bin=$LLM_LAB_UV
elif command -v uv >/dev/null 2>&1; then
  uv_bin=$(command -v uv)
elif [[ $offline == 1 ]]; then
  echo "uv is missing and --offline forbids installation" >&2
  exit 1
else
  if command -v curl >/dev/null 2>&1; then
    curl -LsSf https://astral.sh/uv/install.sh | sh
  elif command -v wget >/dev/null 2>&1; then
    wget -qO- https://astral.sh/uv/install.sh | sh
  else
    echo "curl or wget is required; install it with your distribution package manager" >&2
    exit 1
  fi
  uv_bin=${HOME}/.local/bin/uv
  [[ -x $uv_bin ]] || { echo "uv installation completed but uv was not found" >&2; exit 1; }
fi

if [[ $skip_python_install == 0 ]]; then
  if [[ $offline == 1 ]]; then "$uv_bin" python find "$python_version"
  else "$uv_bin" python install "$python_version"; fi
fi

sync_args=(sync --frozen --python "$python_version")
[[ $offline == 1 ]] && sync_args+=(--offline)
[[ $with_monitoring == 1 ]] && sync_args+=(--extra monitoring)
"$uv_bin" "${sync_args[@]}"
"$uv_bin" run --no-sync MiniLLM-Lab doctor
if [[ $with_data == 1 ]]; then
  prepare_args=(run --no-sync MiniLLM-Lab prepare)
  [[ $offline == 1 ]] && prepare_args+=(--offline)
  [[ -n $stages ]] && prepare_args+=(--stages "$stages")
  "$uv_bin" "${prepare_args[@]}"
fi
ready_args=(run --no-sync MiniLLM-Lab ready --stage pretrain)
[[ $allow_cpu == 1 ]] && ready_args+=(--allow-cpu)
"$uv_bin" "${ready_args[@]}"
echo "MiniLLM-Lab environment and pretrain readiness checks passed."
