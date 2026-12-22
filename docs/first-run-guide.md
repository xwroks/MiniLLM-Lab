# MiniLLM-Lab 首次运行与完整训练顺序

> 🌐 语言 / Language: **简体中文** · [English](first-run-guide.en.md)

本文说明从全新环境到 Web 控制台、三阶段训练和推理服务的标准执行顺序。除特别说明外，所有命令均在项目根目录执行。

## 一、Windows 首次运行

### 1. 初始化环境、依赖和训练数据

首次安装或重建环境时执行一次：

```bat
setup.bat -WithData -WithMonitoring
```

该脚本会定位已安装的 `uv`（缺少时给出官方安装地址）、准备 Python、同步锁定依赖、准备训练数据，并执行环境体检和预训练就绪检查。

- `-WithData`：执行数据预处理；优先使用 `data/raw/`，缺失时自动测速并从 ModelScope / Hugging Face 下载内置语料（`LLM_LAB_DATASET_ID` 可覆盖）。格式与转换见 [data-guide.md](data-guide.md)。
- `-Stages pretrain,sft`：配合 `-WithData`，只预处理指定阶段。
- `-WithMonitoring`：安装 NVIDIA NVML 监控支持，使用完整状态监控界面时建议启用。
- `-Offline`：禁止网络访问，仅适用于依赖缓存和原始数据已经存在的环境。
- `-SkipPythonInstall`：不安装 Python，只使用已有兼容版本。

### 2. 执行正式训练前完整准备

```bat
scripts\prepare_full_run.bat
```

该步骤会重新验证环境和数据，执行最小 GPU 冒烟测试，并在 `runs/readiness/` 生成就绪报告。它与初始化脚本存在少量检查重叠，但用途不同：初始化脚本负责建立环境，本脚本负责证明当前环境能够进入正式训练。

### 3. 执行启动前快速门禁

```bat
scripts\windows\01_preflight.bat
```

门禁失败时不要继续启动训练，应先按错误信息修复环境、数据、端口或配置问题。

### 4. 启动 Web 训练控制台

在终端 A 中执行：

```bat
scripts\windows\02_start_console.bat
```

该进程会持续占用终端，并仅监听本机地址。保持终端 A 运行，后续命令在新的命令提示符（cmd）中执行。只需要使用控制台管理系统时，到此即完成系统启动。

### 5. 开始首次预训练

在终端 B 中执行：

```bat
scripts\windows\03_start_pretrain.bat
```

首次训练不要使用 `-Resume`。脚本默认 `-Profile auto`，会按显卡自动选档；也可以显式传 `-Profile minimal|balanced|throughput`。只有 `checkpoints/pretrain_state/index.json` 及其指向的恢复检查点完整存在时，才能执行：

```bat
scripts\windows\03_start_pretrain.bat -Resume
```

### 6. 执行 SFT

预训练完成并生成 `checkpoints/pretrain_best.pth` 后执行：

```bat
scripts\windows\04_start_sft.bat
```

### 7. 执行 DPO

SFT 完成并生成 `checkpoints/sft_best.pth` 后执行：

```bat
scripts\windows\05_start_dpo.bat
```

### 8. 启动推理服务

```bat
scripts\windows\06_start_service.bat
```

服务会按 DPO、SFT、预训练的顺序选择当前可用的最佳检查点，并只监听本机。启动后用浏览器打开 `http://127.0.0.1:8998/`，可直接使用内置轻量聊天窗口。

## 二、Windows 执行顺序摘要

```text
首次执行一次：
setup.bat
  -> scripts/prepare_full_run.bat

每次启动：
scripts/windows/01_preflight.bat
  -> scripts/windows/02_start_console.bat

完整训练：
scripts/windows/03_start_pretrain.bat
  -> scripts/windows/04_start_sft.bat
  -> scripts/windows/05_start_dpo.bat
  -> scripts/windows/06_start_service.bat
```

各训练阶段必须等待前一阶段成功结束。任何脚本返回非零退出码时都应停止流程，不要跳过门禁强行启动下一阶段。

## 三、日常再次启动

环境和数据已经准备完成后，不需要重复运行 `setup.bat` 或 `scripts\prepare_full_run.bat`。正常启动只需：

1. 运行 `scripts/windows/01_preflight.bat`。
2. 运行 `scripts/windows/02_start_console.bat`。
3. 如需继续中断的训练，在对应阶段恢复状态完整时为训练脚本添加 `-Resume`。

依赖、Python 版本、配置或训练数据发生变化后，应重新运行初始化和完整准备步骤。

## 四、Linux 对应顺序

首次初始化和完整准备：

```bash
chmod +x setup-linux.sh scripts/linux/*.sh
./setup-linux.sh --with-data --with-monitoring
./scripts/linux/prepare_full_run.sh
```

启动控制台：

```bash
./scripts/linux/01_preflight.sh
./scripts/linux/02_start_console.sh
```

在另一个终端依次执行训练和服务命令：

```bash
./scripts/linux/03_start_pretrain.sh
./scripts/linux/04_start_sft.sh
./scripts/linux/05_start_dpo.sh
./scripts/linux/06_start_service.sh
```

也可以直接使用统一 CLI：`uv run --no-sync MiniLLM-Lab train ...` / `serve`。
详细参数见 [scripts/linux/README.md](../scripts/linux/README.md)。

## 五、macOS 对应顺序

macOS（Apple Silicon，macOS 11+）为 CPU 运行，脚本会自动加 `--allow-cpu`：

```bash
chmod +x setup-macos.sh scripts/macos/*.sh
./setup-macos.sh --with-data
./scripts/macos/prepare_full_run.sh
./scripts/macos/01_preflight.sh
./scripts/macos/02_start_console.sh
```

在另一个终端依次执行：

```bash
./scripts/macos/03_start_pretrain.sh
./scripts/macos/04_start_sft.sh
./scripts/macos/05_start_dpo.sh
./scripts/macos/06_start_service.sh
```

详细参数见 [scripts/macos/README.md](../scripts/macos/README.md)。

Linux/macOS 同样必须等待前一训练阶段完成并生成所需最佳检查点后，再进入下一阶段。

## 六、相关文档

- [部署说明](deployment.md)
- [Windows 编号脚本说明](../scripts/windows/README.md)
- [训练控制台说明](training-console.md)
- [常见问题](faq.md)
