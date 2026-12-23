# Windows Startup and Training Scripts

> 🌐 Language / 语言: [简体中文](README.md) · **English**

> **Training corpus downloads**: ModelScope [https://www.modelscope.cn/datasets/pengtao188/minillm-lab](https://www.modelscope.cn/datasets/pengtao188/minillm-lab) · Hugging Face [https://huggingface.co/datasets/pengtao188/minillm-lab](https://huggingface.co/datasets/pengtao188/minillm-lab)

Run every command from the project root; for the first formal training, follow the numbered steps in order. The scripts automatically use the project's `.venv`, and any failed gate stops immediately.

These are native `.bat` batch scripts that run directly in `cmd`. The project does not depend on PowerShell and does not require changing the script execution policy; output is in English throughout (cmd.exe decodes batch files with the OEM code page, so Chinese text is not portable across locales).

## 1. Preflight check

```bat
scripts\windows\01_preflight.bat
```

## 2. Start the web console

```bat
scripts\windows\02_start_console.bat
```

Optional arguments: `-Port 8765` sets the port (by default a free port is chosen automatically), and `-NoOpen` does not open the browser automatically.

You can skip step 2 if you train from the command line only. The console listens only on `127.0.0.1`.
The script keeps using the current terminal; leave it running and run steps 3–5 in a new Command Prompt window.

## 3. Formal pretraining

The first run starts from scratch by default:

```bat
scripts\windows\03_start_pretrain.bat
```

Resume after an interruption:

```bat
scripts\windows\03_start_pretrain.bat -Resume
```

Resuming requires both `checkpoints/pretrain_state/index.json` and the checkpoint it points to.

## 4. SFT

Run this after pretraining has finished and produced `checkpoints/pretrain_best.pth`:

```bat
scripts\windows\04_start_sft.bat
```

## 5. DPO

Run this after SFT has finished and produced `checkpoints/sft_best.pth`:

```bat
scripts\windows\05_start_dpo.bat
```

## 6. Inference service

The script looks for the best checkpoint in the order DPO, SFT, pretraining, and listens only on the local machine:

```bat
scripts\windows\06_start_service.bat
```

Optional arguments: `-Checkpoint <path>` sets the weights, `-Port 8998` sets the port, and `-MaxConcurrency 1` sets the number of concurrency slots.

## Shared arguments

The training scripts support `-Profile auto|minimal|balanced|throughput`, `-Config <path>`, and `-OutputDir <path>`; the default `auto` picks a profile automatically from the GPU. Do not use `-Resume` for the first training run of a stage; use it only when continuing from that stage's recovery point.

`_common.bat` holds the project-location, executable-resolution, and stage-gate logic shared by the three scripts; it does not need to be run directly.
