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
MiniLLM-Lab Linux/macOS setup

  ./setup.sh --with-data        # local data/raw or LLM_LAB_DATASET_ID
  ./setup.sh --with-data --stages pretrain,sft
  ./setup.sh --with-monitoring
  ./setup.sh --offline
  ./setup.sh --allow-cpu
  ./setup.sh --python-version 3.12
  ./setup.sh --skip-python-install

macOS: Apple Silicon + macOS 11 or newer, CPU-only (CUDA is unavailable).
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

host_os=$(uname -s 2>/dev/null || echo unknown)
if [[ $host_os == Darwin ]]; then
  if [[ $(uname -m 2>/dev/null) != arm64 ]]; then
    if [[ $(sysctl -in sysctl.proc_translated 2>/dev/null || echo 0) == 1 ]]; then
      echo "错误：当前终端运行在 Rosetta (x86_64) 下，无法安装 Apple Silicon 原生轮子。" >&2
      echo "请改用原生 arm64 shell 运行，例如：arch -arm64 /bin/bash setup.sh" >&2
    else
      echo "错误：当前 PyTorch 只提供 Apple Silicon (arm64) 的 macOS 轮子；Intel Mac 不在支持范围。" >&2
    fi
    exit 1
  fi
  macos_major=$(sw_vers -productVersion 2>/dev/null | cut -d. -f1)
  if [[ ${macos_major:-0} -lt 11 ]]; then
    echo "错误：当前 PyTorch 的 macOS 轮子要求 macOS 11+；检测到 $(sw_vers -productVersion 2>/dev/null || echo unknown)。" >&2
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
  if command -v uv >/dev/null 2>&1; then
    uv_bin=$(command -v uv)
  elif [[ -n ${UV_INSTALL_DIR:-} && -x ${UV_INSTALL_DIR}/uv ]]; then
    uv_bin=${UV_INSTALL_DIR}/uv
  elif [[ -n ${XDG_BIN_HOME:-} && -x ${XDG_BIN_HOME}/uv ]]; then
    uv_bin=${XDG_BIN_HOME}/uv
  else
    uv_bin=${HOME}/.local/bin/uv
  fi
  [[ -x $uv_bin ]] || { echo "uv installation completed but uv was not found" >&2; exit 1; }
fi

if [[ $skip_python_install == 0 ]]; then
  if [[ $offline == 1 ]]; then "$uv_bin" python find "$python_version"
  else "$uv_bin" python install "$python_version"; fi
fi

sync_args=(sync --frozen --python "$python_version")
[[ $offline == 1 ]] && sync_args+=(--offline)
[[ $skip_python_install == 1 ]] && sync_args+=(--no-python-downloads)
[[ $with_monitoring == 1 ]] && sync_args+=(--extra monitoring)
"$uv_bin" "${sync_args[@]}"
"$uv_bin" run --no-sync MiniLLM-Lab doctor
ready_checked=0
if [[ $with_data == 1 ]]; then
  prepare_args=(run --no-sync MiniLLM-Lab prepare)
  [[ $offline == 1 ]] && prepare_args+=(--offline)
  [[ -n $stages ]] && prepare_args+=(--stages "$stages")
  "$uv_bin" "${prepare_args[@]}"
  ready_checked=1
elif [[ -f data/processed/pretrain_meta.json ]]; then
  ready_checked=1
fi
if [[ $ready_checked == 1 ]]; then
  ready_args=(run --no-sync MiniLLM-Lab ready --stage pretrain)
  [[ $allow_cpu == 1 ]] && ready_args+=(--allow-cpu)
  "$uv_bin" "${ready_args[@]}"
  echo "MiniLLM-Lab environment and pretrain readiness checks passed."
else
  allow_flag=""
  [[ $allow_cpu == 1 ]] && allow_flag=" --allow-cpu"
  echo "Environment checks passed. Data is not prepared yet; skipped strict pretrain readiness."
  echo "Run: $uv_bin run --no-sync MiniLLM-Lab prepare   then: $uv_bin run --no-sync MiniLLM-Lab ready --stage pretrain$allow_flag"
fi
