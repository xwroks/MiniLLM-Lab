# Linux 启动与训练脚本

> 🌐 语言 / Language: **简体中文** · [English](README.en.md)

> **训练语料下载**：ModelScope [https://www.modelscope.cn/datasets/pengtao188/minillm-lab](https://www.modelscope.cn/datasets/pengtao188/minillm-lab) · Hugging Face [https://huggingface.co/datasets/pengtao188/minillm-lab](https://huggingface.co/datasets/pengtao188/minillm-lab)

所有命令均从项目根目录执行，首次正式训练按编号操作。脚本会自动使用项目的 `.venv`，任何门禁失败都会立即停止。

这些脚本只用于 Linux；macOS 请使用 [scripts/macos/](../macos/README.md)，Windows 请使用 [scripts/windows/](../windows/README.md)。

## 1. 启动前检查

```bash
./scripts/linux/01_preflight.sh
```

## 2. 启动 Web 控制台

```bash
./scripts/linux/02_start_console.sh
```

可选参数：`--port 8765` 指定端口（默认自动选择空闲端口），`--no-open` 不自动打开浏览器。

仅使用命令行训练时，第 2 步可以跳过。控制台只监听 `127.0.0.1`。
该脚本会持续占用当前终端；保留它运行，并在新的终端执行第 3–5 步。

## 3. 正式预训练

首次运行默认从零开始：

```bash
./scripts/linux/03_start_pretrain.sh
```

中断后恢复：

```bash
./scripts/linux/03_start_pretrain.sh --resume
```

恢复要求 `checkpoints/pretrain_state/index.json` 与其指向的 checkpoint 都存在。

## 4. SFT

```bash
./scripts/linux/04_start_sft.sh
```

恢复：

```bash
./scripts/linux/04_start_sft.sh --resume
```

## 5. DPO

```bash
./scripts/linux/05_start_dpo.sh
```

恢复：

```bash
./scripts/linux/05_start_dpo.sh --resume
```

## 6. 启动推理服务

```bash
./scripts/linux/06_start_service.sh
```

默认按 `dpo_best.pth → sft_best.pth → pretrain_best.pth` 的顺序查找 checkpoint，也可以显式指定：

```bash
./scripts/linux/06_start_service.sh --checkpoint checkpoints/pretrain_best.pth --port 8998
```

## 通用参数

训练脚本（03–05）支持：

- `--profile auto|minimal|balanced|throughput`
- `--resume` / 默认 `--no-resume`
- `--config PATH`
- `--output-dir PATH`

Linux 上没有 NVIDIA GPU 时，脚本会自动加 `--allow-cpu`，并跳过 CUDA 基准。
