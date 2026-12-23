# Linux Startup and Training Scripts

> 🌐 Language / 语言: [简体中文](README.md) · **English**

> **Training corpus downloads**: ModelScope [https://www.modelscope.cn/datasets/pengtao188/minillm-lab](https://www.modelscope.cn/datasets/pengtao188/minillm-lab) · Hugging Face [https://huggingface.co/datasets/pengtao188/minillm-lab](https://huggingface.co/datasets/pengtao188/minillm-lab)

Run every command from the project root; for the first formal training, follow the numbered steps in order. The scripts automatically use the project's `.venv`, and any failed gate stops immediately.

These scripts are for Linux only; on macOS use [scripts/macos/](../macos/README.en.md), and on Windows use [scripts/windows/](../windows/README.en.md).

## 1. Preflight check

```bash
./scripts/linux/01_preflight.sh
```

## 2. Start the web console

```bash
./scripts/linux/02_start_console.sh
```

Optional arguments: `--port 8765` sets the port (by default a free port is chosen automatically), and `--no-open` does not open the browser automatically.

You can skip step 2 if you train from the command line only. The console listens only on `127.0.0.1`.
The script keeps using the current terminal; leave it running and run steps 3–5 in a new terminal.

## 3. Formal pretraining

The first run starts from scratch by default:

```bash
./scripts/linux/03_start_pretrain.sh
```

Resume after an interruption:

```bash
./scripts/linux/03_start_pretrain.sh --resume
```

Resuming requires both `checkpoints/pretrain_state/index.json` and the checkpoint it points to.

## 4. SFT

```bash
./scripts/linux/04_start_sft.sh
```

Resume:

```bash
./scripts/linux/04_start_sft.sh --resume
```

## 5. DPO

```bash
./scripts/linux/05_start_dpo.sh
```

Resume:

```bash
./scripts/linux/05_start_dpo.sh --resume
```

## 6. Start the inference service

```bash
./scripts/linux/06_start_service.sh
```

By default the checkpoint is searched in the order `dpo_best.pth → sft_best.pth → pretrain_best.pth`; you can also specify it explicitly:

```bash
./scripts/linux/06_start_service.sh --checkpoint checkpoints/pretrain_best.pth --port 8998
```

## Shared arguments

The training scripts (03–05) support:

- `--profile auto|minimal|balanced|throughput`
- `--resume` / default `--no-resume`
- `--config PATH`
- `--output-dir PATH`

On Linux, when no NVIDIA GPU is available, the scripts add `--allow-cpu` automatically and skip the CUDA benchmark.
