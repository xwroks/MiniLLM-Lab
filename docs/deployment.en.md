# Deployment on Windows, Linux, and macOS, and Formal Training Preparation

> 🌐 Language / 语言: [简体中文](deployment.md) · **English**

Supports Windows 10/11 (native cmd batch scripts, no PowerShell needed), mainstream Linux with Bash 3.2+, and Apple Silicon (arm64) macOS 11+. The project supports Python 3.10–3.14, and the one-command scripts manage Python 3.12 through uv by default. An NVIDIA GPU is recommended for formal training; cu128 wheels do not require a separate CUDA Toolkit installation, but they do require a compatible driver.

> **Scripts are independent per OS:** Windows uses `.bat`, Linux uses `setup-linux.sh` + `scripts/linux/`, and macOS uses `setup-macos.sh` + `scripts/macos/`; the cross-platform core is unified as `uv run MiniLLM-Lab ...`. Old `setup.sh` and `scripts/*.sh` remain as compatibility dispatchers that dispatch by `uname`. PowerShell is not a runtime dependency.

The scripts do not install or upgrade NVIDIA drivers, do not overwrite config, data, or checkpoints, and do not start training automatically.

## Windows

```bat
.\setup.bat -WithData -WithMonitoring
scripts\prepare_full_run.bat
```

## Linux

```bash
chmod +x setup-linux.sh scripts/linux/*.sh
./setup-linux.sh --with-data --with-monitoring
./scripts/linux/prepare_full_run.sh
```

- PyTorch's Linux wheels are built for manylinux_2_28 and require glibc ≥ 2.28 (Ubuntu 20.04+, Debian 10+, CentOS/RHEL 8+, etc.); on older distributions, upgrade the system first.
- When no NVIDIA GPU is present, `setup-linux.sh` automatically enables `--allow-cpu`, and training falls back to the CPU (cu128 wheels are still installed but the GPU is not used).
- If `curl`/`wget` is missing, the scripts only print repair suggestions and never call `sudo` automatically.
- For the training sequence, see [scripts/linux/README.en.md](../scripts/linux/README.en.md).

## macOS (Apple Silicon, macOS 11+)

```bash
chmod +x setup-macos.sh scripts/macos/*.sh
./setup-macos.sh --with-data
./scripts/macos/prepare_full_run.sh
```

- Apple Silicon (`arm64`) + macOS 11 or later only; PyTorch no longer provides Intel macOS wheels.
- No NVIDIA CUDA: `setup-macos.sh` and `scripts/macos/prepare_full_run.sh` automatically add `--allow-cpu` and skip the `--cuda-only` benchmark.
- The training kernel does not use MPS, so macOS actually runs on the CPU; it is only suitable for concept experiments and small models, and full three-stage training will be very slow.
- The NVML monitoring of `--with-monitoring` is unavailable on macOS; installing it will not provide GPU telemetry.
- For the training sequence, see [scripts/macos/README.en.md](../scripts/macos/README.en.md).

## Independent checks

```bash
uv run MiniLLM-Lab doctor
uv run MiniLLM-Lab doctor --format json --output runs/readiness/doctor.json
uv run MiniLLM-Lab ready --stage pretrain
uv run MiniLLM-Lab ready --stage sft
uv run MiniLLM-Lab ready --stage dpo
```

`doctor` describes the environment; `ready` is the strict gate. CPU teaching validation must explicitly add `--allow-cpu`; the macOS `setup-macos.sh` / `scripts/macos/prepare_full_run.sh` add it automatically.

## Preparation script parameters

Windows batch uses single dashes, while Linux/macOS scripts use double dashes:

- `-DryRun` / `--dry-run`: do not download data or run benchmarks.
- `-Offline` / `--offline`: forbid network access.
- `-WithMonitoring` / `--with-monitoring`: install the optional NVML dependency.
- `-AllowCpu` / `--allow-cpu`: allow CPU validation and skip CUDA benchmarks. The script enables this automatically when `nvidia-smi` is absent (always on macOS).
- `-Config <path>` / `--config <path>`: choose the config file.
- `-ReportDir <dir>` / `--report-dir <dir>`: report output directory (default `runs/readiness`).

A successful report in `runs/readiness/` only means creating a Pretrain task is allowed.

## Troubleshooting

- `uv sync --frozen` fails: check the proxy, disk, and uv cache permissions.
- CUDA unavailable: check `nvidia-smi` first, then confirm in doctor that PyTorch is a cu128 build.
- Data failure: rerun `MiniLLM-Lab prepare`; valid files are reused.
- SFT/DPO blocked: complete the upstream stage first and check `pretrain_best.pth` or `sft_best.pth`.
- Low disk: move the project or free space; the checker never deletes files automatically.

## Known dependency advisories (kept for now, risk assessed)

`uv audit` still reports three advisories that cannot be eliminated in the current dependency tree; all are determined by upstream constraints:

| Package | Current state | Why it is not changed | Actual exposure |
|---|---|---|---|
| `setuptools` 81.0.0 | 3 advisories | `torch 2.11` strictly requires `setuptools<82`; upgrading it alone would downgrade torch to 2.10 | The advisories concern sdist/wheel install-time behavior; neither training nor inference calls it |
| `torch` 2.11.0+cu128 | 1 advisory | The fix is in 2.13, and upgrading would touch the cu128 wheels for Blackwell (sm_120) | The advisory is in `torch.jit`; this project does not use TorchScript at all |
| `filelock` 4.1.0 | Python 3.10 branch only | `filelock 4.2+` requires Python ≥ 3.11; this project supports 3.10–3.14 | On 3.11 and above the actual install is 4.2.9 (no advisory); the 3.10 branch is hit only when resolving older environments |

The first two will disappear only when upstream dependencies are upgraded; the third will disappear only when Python 3.10 support is dropped.
