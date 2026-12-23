# Windows 启动与训练脚本

> 🌐 语言 / Language: **简体中文** · [English](README.en.md)

> **训练语料下载**：ModelScope [https://www.modelscope.cn/datasets/pengtao188/minillm-lab](https://www.modelscope.cn/datasets/pengtao188/minillm-lab) · Hugging Face [https://huggingface.co/datasets/pengtao188/minillm-lab](https://huggingface.co/datasets/pengtao188/minillm-lab)

所有命令均从项目根目录执行，首次正式训练按编号操作。脚本会自动使用项目的 `.venv`，任何门禁失败都会立即停止。

这些是原生 `.bat` 批处理脚本，直接在 `cmd` 中运行。项目不依赖 PowerShell，也不需要修改脚本执行策略；输出统一使用英文（cmd.exe 按 OEM 代码页解析脚本，中文文本不可跨区域移植）。

## 1. 启动前检查

```bat
scripts\windows\01_preflight.bat
```

## 2. 启动 Web 控制台

```bat
scripts\windows\02_start_console.bat
```

可选参数：`-Port 8765` 指定端口（默认自动选择空闲端口），`-NoOpen` 不自动打开浏览器。

仅使用命令行训练时，第 2 步可以跳过。控制台只监听 `127.0.0.1`。
该脚本会持续占用当前终端；保留它运行，并在新的命令提示符窗口执行第 3–5 步。

## 3. 正式预训练

首次运行默认从零开始：

```bat
scripts\windows\03_start_pretrain.bat
```

中断后恢复：

```bat
scripts\windows\03_start_pretrain.bat -Resume
```

恢复要求 `checkpoints/pretrain_state/index.json` 与其指向的 checkpoint 都存在。

## 4. SFT

预训练完成并生成 `checkpoints/pretrain_best.pth` 后执行：

```bat
scripts\windows\04_start_sft.bat
```

## 5. DPO

SFT 完成并生成 `checkpoints/sft_best.pth` 后执行：

```bat
scripts\windows\05_start_dpo.bat
```

## 6. 推理服务

脚本依次选择 DPO、SFT、预训练的最佳检查点，并仅监听本机：

```bat
scripts\windows\06_start_service.bat
```

可选参数：`-Checkpoint <path>` 指定权重，`-Port 8998` 指定端口，`-MaxConcurrency 1` 指定并发槽位。

## 通用参数

训练脚本支持 `-Profile auto|minimal|balanced|throughput`、`-Config <path>` 和 `-OutputDir <path>`；默认 `auto` 按显卡自动选档。首次阶段训练不要使用 `-Resume`；只有从该阶段恢复点继续时才使用。

`_common.bat` 提供三个脚本共用的项目定位、可执行文件解析和阶段门禁逻辑，不需要直接运行。
