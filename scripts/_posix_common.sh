#!/usr/bin/env bash
# MiniLLM-Lab Linux/macOS 脚本共享实现。
#
# 这个文件只被 Linux/macOS 的平台脚本 source，不直接执行：
#   setup-linux.sh / setup-macos.sh
#   scripts/linux/*.sh / scripts/macos/*.sh
# 平台校验、参数解析和实际执行分开，避免 Linux 与 macOS 的实现漂移。

# ------------------------------------------------------------
# 基础工具
# ------------------------------------------------------------
posix_require_platform() {
    local expected=$1 actual
    actual=$(uname -s 2>/dev/null || echo unknown)
    case $expected in
        linux)
            if [[ $actual != Linux ]]; then
                echo "错误：此脚本仅用于 Linux（当前系统：$actual）。" >&2
                echo "macOS 请使用 setup-macos.sh 或 scripts/macos/ 下的脚本。" >&2
                exit 1
            fi
            ;;
        macos)
            if [[ $actual != Darwin ]]; then
                echo "错误：此脚本仅用于 macOS（当前系统：$actual）。" >&2
                echo "Linux 请使用 setup-linux.sh 或 scripts/linux/ 下的脚本。" >&2
                exit 1
            fi
            ;;
        *)
            echo "内部错误：未知平台 $expected" >&2
            exit 1
            ;;
    esac
}

posix_require_apple_silicon() {
    if [[ $(uname -m 2>/dev/null) != arm64 ]]; then
        if [[ $(sysctl -in sysctl.proc_translated 2>/dev/null || echo 0) == 1 ]]; then
            echo "错误：当前终端运行在 Rosetta (x86_64) 下，无法安装 Apple Silicon 原生轮子。" >&2
            echo "请改用原生 arm64 shell 运行，例如：arch -arm64 /bin/bash setup-macos.sh" >&2
        else
            echo "错误：当前 PyTorch 只提供 Apple Silicon (arm64) 的 macOS 轮子；Intel Mac 不在支持范围。" >&2
        fi
        exit 1
    fi
    local macos_major
    macos_major=$(sw_vers -productVersion 2>/dev/null | cut -d. -f1)
    if [[ ${macos_major:-0} -lt 11 ]]; then
        echo "错误：当前 PyTorch 的 macOS 轮子要求 macOS 11+；检测到 $(sw_vers -productVersion 2>/dev/null || echo unknown)。" >&2
        exit 1
    fi
}

posix_resolve_uv() {
    if [[ -n ${LLM_LAB_UV:-} && -x ${LLM_LAB_UV} ]]; then
        printf '%s\n' "$LLM_LAB_UV"
        return 0
    fi
    local found
    found=$(command -v uv || true)
    if [[ -n $found ]]; then
        printf '%s\n' "$found"
        return 0
    fi
    local candidate
    for candidate in "${UV_INSTALL_DIR:-}" "${XDG_BIN_HOME:-}" "${HOME:-}/.local/bin"; do
        if [[ -n $candidate && -x $candidate/uv ]]; then
            printf '%s\n' "$candidate/uv"
            return 0
        fi
    done
    return 1
}

posix_prepend_uv_path() {
    local uv_bin=$1 uv_dir
    uv_dir=${uv_bin%/*}
    [[ $uv_dir == "$uv_bin" ]] && uv_dir=.
    export PATH="$uv_dir:$PATH"
}

posix_install_uv() {
    if command -v curl >/dev/null 2>&1; then
        curl -LsSf https://astral.sh/uv/install.sh | sh
    elif command -v wget >/dev/null 2>&1; then
        wget -qO- https://astral.sh/uv/install.sh | sh
    else
        echo "curl 或 wget 是安装 uv 的必需工具；请先用发行版包管理器安装。" >&2
        return 1
    fi
}

posix_find_cli() {
    local root=$1
    if [[ -x $root/.venv/bin/MiniLLM-Lab ]]; then
        printf '%s\n' "$root/.venv/bin/MiniLLM-Lab"
        return 0
    fi
    if [[ -x $root/.venv/bin/LLM-Lab ]]; then
        printf '%s\n' "$root/.venv/bin/LLM-Lab"
        return 0
    fi
    return 1
}

posix_init() {
    local root=$1
    if [[ ${POSIX_PLATFORM:-} == macos ]]; then
        posix_require_apple_silicon
    fi
    cd -- "$root"
    export PYTHONIOENCODING=utf-8
    LLMLAB_EXE=$(posix_find_cli "$root" || true)
    if [[ -z $LLMLAB_EXE ]]; then
        echo "MiniLLM-Lab executable not found. Run setup-linux.sh / setup-macos.sh first." >&2
        exit 1
    fi
}

# ------------------------------------------------------------
# setup：参数解析与执行
# ------------------------------------------------------------
setup_with_data=0
setup_with_monitoring=0
setup_offline=0
setup_allow_cpu=0
setup_stages=""
setup_python_version=3.12
setup_skip_python_install=0

posix_setup_usage() {
    local name=$1 platform=$2
    cat <<EOF
MiniLLM-Lab $platform setup

  ./$name --with-data        # local data/raw or LLM_LAB_DATASET_ID
  ./$name --with-data --stages pretrain,sft
  ./$name --with-monitoring
  ./$name --offline
  ./$name --allow-cpu
  ./$name --python-version 3.12
  ./$name --skip-python-install
EOF
}

posix_parse_setup_args() {
    local name=$1 platform=$2
    shift 2
    setup_with_data=0
    setup_with_monitoring=0
    setup_offline=0
    setup_allow_cpu=0
    setup_stages=""
    setup_python_version=3.12
    setup_skip_python_install=0
    while (($#)); do
        case "$1" in
            --with-data) setup_with_data=1 ;;
            --with-monitoring) setup_with_monitoring=1 ;;
            --offline) setup_offline=1 ;;
            --allow-cpu) setup_allow_cpu=1 ;;
            --stages)
                shift
                [[ $# -gt 0 ]] || { echo "missing stage list" >&2; exit 2; }
                setup_stages=$1
                ;;
            --skip-python-install) setup_skip_python_install=1 ;;
            --python-version)
                shift
                [[ $# -gt 0 ]] || { echo "missing Python version" >&2; exit 2; }
                setup_python_version=$1
                ;;
            -h | --help)
                posix_setup_usage "$name" "$platform"
                exit 0
                ;;
            *)
                echo "unknown option: $1" >&2
                posix_setup_usage "$name" "$platform" >&2
                exit 2
                ;;
        esac
        shift
    done
}

posix_run_setup() {
    local root=$1 uv_bin
    [[ -f $root/pyproject.toml ]] || { echo "pyproject.toml not found" >&2; exit 2; }
    cd -- "$root"
    export PYTHONIOENCODING=utf-8

    uv_bin=$(posix_resolve_uv || true)
    if [[ -z $uv_bin ]]; then
        if [[ $setup_offline == 1 ]]; then
            echo "uv is missing and --offline forbids installation" >&2
            exit 1
        fi
        posix_install_uv || exit 1
        uv_bin=$(posix_resolve_uv || true)
        [[ -n $uv_bin ]] || { echo "uv installation completed but uv was not found" >&2; exit 1; }
    fi

    if [[ $setup_skip_python_install == 0 ]]; then
        if [[ $setup_offline == 1 ]]; then
            "$uv_bin" python find "$setup_python_version"
        else
            "$uv_bin" python install "$setup_python_version"
        fi
    fi

    local -a sync_args
    sync_args=(sync --frozen --python "$setup_python_version")
    [[ $setup_offline == 1 ]] && sync_args+=(--offline)
    [[ $setup_skip_python_install == 1 ]] && sync_args+=(--no-python-downloads)
    [[ $setup_with_monitoring == 1 ]] && sync_args+=(--extra monitoring)
    "$uv_bin" "${sync_args[@]}"
    "$uv_bin" run --no-sync MiniLLM-Lab doctor

    local ready_checked=0
    if [[ $setup_with_data == 1 ]]; then
        local -a prepare_args
        prepare_args=(run --no-sync MiniLLM-Lab prepare)
        [[ $setup_offline == 1 ]] && prepare_args+=(--offline)
        [[ -n $setup_stages ]] && prepare_args+=(--stages "$setup_stages")
        "$uv_bin" "${prepare_args[@]}"
        ready_checked=1
    elif [[ -f data/processed/pretrain_meta.json ]]; then
        ready_checked=1
    fi

    if [[ $ready_checked == 1 ]]; then
        local -a ready_args
        ready_args=(run --no-sync MiniLLM-Lab ready --stage pretrain)
        [[ $setup_allow_cpu == 1 ]] && ready_args+=(--allow-cpu)
        "$uv_bin" "${ready_args[@]}"
        echo "MiniLLM-Lab environment and pretrain readiness checks passed."
    else
        local allow_flag=""
        [[ $setup_allow_cpu == 1 ]] && allow_flag=" --allow-cpu"
        echo "Environment checks passed. Data is not prepared yet; skipped strict pretrain readiness."
        echo "Run: $uv_bin run --no-sync MiniLLM-Lab prepare   then: $uv_bin run --no-sync MiniLLM-Lab ready --stage pretrain$allow_flag"
    fi
}

# ------------------------------------------------------------
# prepare_full_run：参数解析与执行
# ------------------------------------------------------------
prepare_dry_run=0
prepare_offline=0
prepare_with_monitoring=0
prepare_allow_cpu=0
prepare_config=""
prepare_report_dir="runs/readiness"

posix_parse_prepare_args() {
    local name=$1
    shift
    prepare_dry_run=0
    prepare_offline=0
    prepare_with_monitoring=0
    prepare_allow_cpu=0
    prepare_config=""
    prepare_report_dir="runs/readiness"
    while (($#)); do
        case "$1" in
            --dry-run) prepare_dry_run=1 ;;
            --offline) prepare_offline=1 ;;
            --with-monitoring) prepare_with_monitoring=1 ;;
            --allow-cpu) prepare_allow_cpu=1 ;;
            --config)
                shift
                prepare_config=${1:?missing config path}
                ;;
            --report-dir)
                shift
                prepare_report_dir=${1:?missing report directory}
                ;;
            -h | --help)
                echo "usage: $name [--dry-run] [--offline] [--with-monitoring] [--allow-cpu] [--config PATH] [--report-dir DIR]"
                exit 0
                ;;
            *)
                echo "unknown option: $1" >&2
                exit 2
                ;;
        esac
        shift
    done
}

posix_run_prepare() {
    local root=$1 platform=$2 uv_bin
    cd -- "$root"

    if [[ $platform == macos ]]; then
        posix_require_apple_silicon
        if [[ $prepare_allow_cpu == 0 ]]; then
            prepare_allow_cpu=1
            echo "macOS detected: CUDA is unavailable; enabling CPU fallback (--allow-cpu)."
        fi
    elif [[ $prepare_allow_cpu == 0 ]] && ! command -v nvidia-smi >/dev/null 2>&1; then
        prepare_allow_cpu=1
        echo "No NVIDIA GPU detected; enabling CPU fallback (--allow-cpu)."
    fi

    uv_bin=$(posix_resolve_uv || true)
    [[ -n $uv_bin ]] || { echo "uv not found; run the platform setup script first" >&2; exit 1; }

    if [[ $prepare_with_monitoring == 1 ]]; then
        local -a sync_args
        sync_args=(sync --frozen --extra monitoring)
        [[ $prepare_offline == 1 ]] && sync_args+=(--offline)
        "$uv_bin" "${sync_args[@]}"
    fi

    mkdir -p "$prepare_report_dir"
    local stamp doctor_report ready_report
    stamp=$(date +%Y%m%d-%H%M%S)
    doctor_report="$prepare_report_dir/doctor-$stamp.json"
    ready_report="$prepare_report_dir/pretrain-$stamp.json"

    "$uv_bin" run --no-sync MiniLLM-Lab doctor --format json --output "$doctor_report"
    if [[ $prepare_dry_run == 0 ]]; then
        local -a prepare_args
        prepare_args=(run --no-sync MiniLLM-Lab prepare)
        [[ -n $prepare_config ]] && prepare_args+=(--config "$prepare_config")
        [[ $prepare_offline == 1 ]] && prepare_args+=(--offline)
        "$uv_bin" "${prepare_args[@]}"
        if [[ $prepare_allow_cpu == 0 ]]; then
            local -a benchmark_args
            benchmark_args=(run --no-sync MiniLLM-Lab benchmark --profile minimal --steps 1 --warmup 1 --cuda-only --output "$prepare_report_dir/gpu-smoke-$stamp.json")
            [[ -n $prepare_config ]] && benchmark_args+=(--config "$prepare_config")
            "$uv_bin" "${benchmark_args[@]}"
        fi
    fi

    local -a ready_args
    ready_args=(run --no-sync MiniLLM-Lab ready --stage pretrain --format json --output "$ready_report")
    [[ -n $prepare_config ]] && ready_args+=(--config "$prepare_config")
    [[ $prepare_allow_cpu == 1 ]] && ready_args+=(--allow-cpu)
    "$uv_bin" "${ready_args[@]}"
    cp "$ready_report" "$prepare_report_dir/latest.json"
    echo "Pretrain prerequisites are ready. Report: $ready_report"
}

# ------------------------------------------------------------
# check：16 步本地门禁
# ------------------------------------------------------------
posix_run_gate() {
    local root=$1 platform=$2 uv_bin snapshot
    cd -- "$root"

    uv_bin=$(posix_resolve_uv || true)
    [[ -n $uv_bin ]] || { echo "[FAIL] uv not found. Install it from https://astral.sh/uv" >&2; exit 1; }
    posix_prepend_uv_path "$uv_bin"
    if [[ ! -x .venv/bin/python ]]; then
        echo "[FAIL] virtualenv missing. Run: uv sync" >&2
        exit 1
    fi

    snapshot=$(mktemp "${TMPDIR:-/tmp}/minillm-lab-worktree.XXXXXX")
    SNAPSHOT=$snapshot
    trap 'rm -f "$SNAPSHOT"' EXIT

    echo "[1/16] snapshot worktree state"
    "$uv_bin" run python scripts/worktree_snapshot.py snapshot "$snapshot"

    echo "[2/16] ruff check"
    "$uv_bin" run ruff check .

    echo "[3/16] ruff format check"
    "$uv_bin" run ruff format --check .

    echo "[4/16] pytest"
    local pytest_parallel
    pytest_parallel=$("$uv_bin" run python scripts/pytest_workers.py)
    local -a pytest_args
    pytest_args=(-q)
    if [[ $platform == macos ]]; then
        # arm64/Accelerate 的 float32 结果可能与 x86 相差最后几个 ULP；
        # 快照字节一致性由 Linux/Windows 门禁负责。
        pytest_args+=(--deselect tests/test_charts.py::test_chart_data_snapshots_are_fresh)
    fi
    "$uv_bin" run pytest "${pytest_args[@]}" $pytest_parallel ${LLM_LAB_PYTEST_ARGS:-}

    echo "[5/16] chart runtime JS tests"
    if command -v node >/dev/null 2>&1; then
        local node_major
        node_major=$(node -p 'process.versions.node.split(".")[0]' 2>/dev/null || echo 0)
        if [[ ${node_major:-0} -lt 22 ]]; then
            echo "[SKIP] Node ${node_major} < 22 - install Node 22+ to run chart runtime tests"
        else
node --test "docs/v2/charts/tests/*.test.mjs"
node --test "docs/v2/en/charts/tests/*.test.mjs"
        fi
    else
        echo "[SKIP] node not found - chart runtime unit tests not run"
    fi

    echo "[6/16] docs link and anchor audit"
    "$uv_bin" run python scripts/audit/check_links.py

    echo "[7/16] docs command audit"
    "$uv_bin" run python scripts/audit/check_commands.py

    echo "[8/16] docs name and figure audit"
    "$uv_bin" run python scripts/audit/check_names.py
    "$uv_bin" run python scripts/audit/check_figures.py

    echo "[9/16] readability, diagram font and visual coverage audits"
    "$uv_bin" run python scripts/audit/check_readability.py --check
    "$uv_bin" run python scripts/audit/check_visual_coverage.py --check
    "$uv_bin" run python scripts/audit/check_diagram_fonts.py --check

    echo "[10/16] formula, learning-card and terminology audits"
    "$uv_bin" run python scripts/audit/check_formula_scaffolding.py
    "$uv_bin" run python scripts/audit/check_learning_cards.py
    "$uv_bin" run python scripts/audit/check_terminology.py

    echo "[11/16] verify HISTORY anchors from git tags"
    "$uv_bin" run python docs/v2/sync_history.py --check

    echo "[12/16] regenerate exercise table and module map"
    "$uv_bin" run python scripts/generate_exercises.py
    "$uv_bin" run python scripts/generate_module_map.py

    echo "[13/16] export chart data"
    if [[ $platform != macos ]]; then
        "$uv_bin" run python scripts/export_chart_data.py
    fi

    echo "[14/16] rebuild tutorial site"
    "$uv_bin" run python docs/v2/build.py

    echo "[15/16] rebuild build tutorial site"
    "$uv_bin" run python docs/build/build.py

    echo "[16/16] verify committed site matches sources and worktree is unchanged"
    "$uv_bin" run pytest -q tests/test_v2_tutorial.py
    "$uv_bin" run python scripts/worktree_snapshot.py verify "$snapshot"

    echo
    echo "[PASS] all checks passed"
}

# ------------------------------------------------------------
# build_console / release
# ------------------------------------------------------------
posix_build_console() {
    local root=$1 uv_bin stamp wheel_root
    cd -- "$root"
    uv_bin=$(posix_resolve_uv || true)
    [[ -n $uv_bin ]] || { echo "uv not found. Install it from https://astral.sh/uv" >&2; exit 1; }
    posix_prepend_uv_path "$uv_bin"

    local console_root="$root/console"
    stamp=$(date +%Y%m%d-%H%M%S)
    wheel_root="$root/dist/console-$stamp"

    echo "[1/5] frontend tests, typecheck and production build"
    cd -- "$console_root"
    npm run test:run
    npm run typecheck
    npm run build
    cd -- "$root"

    echo "[2/5] sync packaged static assets"
    "$uv_bin" run python scripts/sync_console_static.py

    echo "[3/5] build wheel"
    mkdir -p "$wheel_root"
    "$uv_bin" build --wheel --out-dir "$wheel_root"

    echo "[4/5] distribution and idle-resource checks"
    "$uv_bin" run pytest -q tests/console/test_distribution.py tests/console/test_idle_resources.py

    echo "[5/5] clean generated build artifacts"
    rm -rf "$root/build" "$root/MiniLLM_Lab.egg-info"

    echo "Console build completed. Wheel: $wheel_root"
}

posix_release() {
    local root=$1 uv_bin
    shift
    uv_bin=$(posix_resolve_uv || true)
    [[ -n $uv_bin ]] || { echo "uv not found. Install it from https://astral.sh/uv" >&2; exit 1; }
    cd -- "$root"
    # release.py 内部仍以裸 `uv` 调子进程；把解析到的目录放进 PATH，
    # 这样 uv 不在 PATH、只通过 LLM_LAB_UV/安装目录回退找到时也能工作。
    posix_prepend_uv_path "$uv_bin"
    exec "$uv_bin" run python "$root/scripts/release.py" "$@"
}

# ------------------------------------------------------------
# 01–06 训练序列共用逻辑
# ------------------------------------------------------------
POSIX_ALLOW_CPU=0

posix_start_stage() {
    local stage=$1 profile=$2 resume=$3 config=$4 output_dir=$5
    local state_dir index latest python_bin

    if [[ $resume == 1 ]]; then
        state_dir="checkpoints/${stage}_state"
        index="$state_dir/index.json"
        if [[ ! -f $index ]]; then
            echo "Cannot resume $stage: recovery index not found at $index" >&2
            exit 1
        fi
        python_bin=".venv/bin/python"
        [[ -x $python_bin ]] || python_bin=python3
        latest=$("$python_bin" -c 'import json,sys; print(json.load(open(sys.argv[1], encoding="utf-8"))["latest"])' "$index" 2>/dev/null || true)
        if [[ -z $latest ]]; then
            echo "Cannot resume $stage: recovery index has no usable checkpoint name" >&2
            exit 1
        fi
        case $latest in
            */* | *\\* | ..*)
                echo "Cannot resume $stage: recovery index contains an invalid checkpoint name" >&2
                exit 1
                ;;
        esac
        if [[ ! -f "$state_dir/$latest" ]]; then
            echo "Cannot resume $stage: recovery checkpoint not found at $state_dir/$latest" >&2
            exit 1
        fi
    fi

    local -a ready_args train_args
    ready_args=(ready --stage "$stage")
    [[ -n $config ]] && ready_args+=(--config "$config")
    if [[ $POSIX_ALLOW_CPU == 1 ]]; then
        ready_args+=(--allow-cpu)
    fi

    train_args=(train "$stage" --profile "$profile")
    if [[ $resume == 1 ]]; then
        train_args+=(--resume)
    else
        train_args+=(--no-resume)
    fi
    [[ -n $config ]] && train_args+=(--config "$config")
    [[ -n $output_dir ]] && train_args+=(--output-dir "$output_dir")

    "$LLMLAB_EXE" "${ready_args[@]}" || { echo "Readiness check failed for $stage." >&2; exit 1; }
    "$LLMLAB_EXE" "${train_args[@]}" || { echo "Training command failed for $stage." >&2; exit 1; }
}
