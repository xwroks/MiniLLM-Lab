# MiniLLM-Lab First Run and Full Training Order

> 🌐 Language / 语言: [简体中文](first-run-guide.md) · **English**

This document explains the standard execution order from a fresh environment to the web console, three-stage training, and the inference service. Unless noted otherwise, all commands run from the project root.

## 1. First run on Windows

### 1. Initialize the environment, dependencies, and training data

Run once on first install or when rebuilding the environment:

```bat
setup.bat -WithData -WithMonitoring
```

The script locates the installed `uv` (or prints the official install URL if it is missing), prepares Python, syncs the locked dependencies, prepares training data, and runs the environment checkup and pretraining-readiness check.

- `-WithData`: run data preprocessing; uses `data/raw/` first and auto-downloads missing built-in corpora from the faster of ModelScope / Hugging Face (`LLM_LAB_DATASET_ID` overrides it). For formats and conversion, see [data-guide.en.md](data-guide.en.md).
- `-Stages pretrain,sft`: with `-WithData`, preprocess only the specified stages.
- `-WithMonitoring`: install NVIDIA NVML monitoring support; recommended when using the full-state monitoring UI.
- `-Offline`: forbid network access; only suitable for environments where dependencies are cached and raw data already exists.
- `-SkipPythonInstall`: do not install Python; use only an existing compatible version.

### 2. Complete preparation before formal training

```bat
scripts\prepare_full_run.bat
```

This step re-validates the environment and data, runs a minimal GPU smoke test, and generates a readiness report in `runs/readiness/`. It overlaps a little with the initialization script, but the purposes differ: the initialization script sets up the environment, while this script proves the current environment can enter formal training.

### 3. Run the pre-launch quick gate

```bat
scripts\windows\01_preflight.bat
```

If the gate fails, do not continue to start training; first fix the environment, data, port, or config problem according to the error message.

### 4. Start the web training console

Run in terminal A:

```bat
scripts\windows\02_start_console.bat
```

The process keeps occupying the terminal and listens only on the local address. Keep terminal A running and execute subsequent commands in a new command prompt (cmd). If you only need the console to manage the system, system startup ends here.

### 5. Start the first pretraining run

Run in terminal B:

```bat
scripts\windows\03_start_pretrain.bat
```

Do not use `-Resume` for the first training run. The script defaults to `-Profile auto`, which selects a profile based on the GPU; you can also pass `-Profile minimal|balanced|throughput` explicitly. Only when `checkpoints/pretrain_state/index.json` and the recovery checkpoint it points to both exist completely can you run:

```bat
scripts\windows\03_start_pretrain.bat -Resume
```

### 6. Run SFT

After pretraining completes and generates `checkpoints/pretrain_best.pth`, run:

```bat
scripts\windows\04_start_sft.bat
```

### 7. Run DPO

After SFT completes and generates `checkpoints/sft_best.pth`, run:

```bat
scripts\windows\05_start_dpo.bat
```

### 8. Start the inference service

```bat
scripts\windows\06_start_service.bat
```

The service selects the best currently available checkpoint in DPO, SFT, and pretraining order and listens only on the local machine. After startup, open `http://127.0.0.1:8998/` in a browser to use the built-in lightweight chat UI.

## 2. Windows execution order summary

```text
First run once:
setup.bat
  -> scripts/prepare_full_run.bat

Every startup:
scripts/windows/01_preflight.bat
  -> scripts/windows/02_start_console.bat

Full training:
scripts/windows/03_start_pretrain.bat
  -> scripts/windows/04_start_sft.bat
  -> scripts/windows/05_start_dpo.bat
  -> scripts/windows/06_start_service.bat
```

Each training stage must wait for the previous stage to finish successfully. Whenever a script returns a non-zero exit code, stop the flow; do not skip the gate and force the next stage.

## 3. Daily restarts

Once the environment and data have been prepared, there is no need to rerun `setup.bat` or `scripts\prepare_full_run.bat`. A normal startup only needs:

1. Run `scripts/windows/01_preflight.bat`.
2. Run `scripts/windows/02_start_console.bat`.
3. To continue an interrupted training run, add `-Resume` to the training script for that stage when the resume state is complete.

Rerun the initialization and full-preparation steps after dependencies, the Python version, the config, or the training data change.

## 4. Linux equivalent order

First-time initialization and full preparation:

```bash
chmod +x setup-linux.sh scripts/linux/*.sh
./setup-linux.sh --with-data --with-monitoring
./scripts/linux/prepare_full_run.sh
```

Start the console:

```bash
./scripts/linux/01_preflight.sh
./scripts/linux/02_start_console.sh
```

In another terminal, run the training and serving commands in order:

```bash
./scripts/linux/03_start_pretrain.sh
./scripts/linux/04_start_sft.sh
./scripts/linux/05_start_dpo.sh
./scripts/linux/06_start_service.sh
```

You can also use the unified CLI directly: `uv run --no-sync MiniLLM-Lab train ...` / `serve`.
For detailed parameters, see [scripts/linux/README.en.md](../scripts/linux/README.en.md).

## 5. macOS equivalent order

macOS (Apple Silicon, macOS 11+) runs on the CPU, and the scripts add `--allow-cpu` automatically:

```bash
chmod +x setup-macos.sh scripts/macos/*.sh
./setup-macos.sh --with-data
./scripts/macos/prepare_full_run.sh
./scripts/macos/01_preflight.sh
./scripts/macos/02_start_console.sh
```

In another terminal, run in order:

```bash
./scripts/macos/03_start_pretrain.sh
./scripts/macos/04_start_sft.sh
./scripts/macos/05_start_dpo.sh
./scripts/macos/06_start_service.sh
```

For detailed parameters, see [scripts/macos/README.en.md](../scripts/macos/README.en.md).

Linux/macOS likewise must wait for the previous training stage to finish and generate the required best checkpoint before moving to the next stage.

## 6. Related documents

- [Deployment guide](deployment.en.md)
- [Windows numbered scripts guide](../scripts/windows/README.en.md)
- [Training console guide](training-console.en.md)
- [FAQ](faq.en.md)
