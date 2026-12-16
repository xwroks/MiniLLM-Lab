# Windows、Linux 与 macOS 部署及正式训练准备

> 🌐 语言 / Language: **简体中文** · [English](deployment.en.md)

支持 Windows 10/11（原生 cmd 批处理脚本，无需 PowerShell）、使用 Bash 3.2+ 的主流 Linux，以及 Apple Silicon（arm64）macOS 11+。项目支持 Python 3.10–3.14，一键脚本默认由 uv 管理 Python 3.12。正式训练推荐 NVIDIA GPU；cu128 wheel 无需单独安装 CUDA Toolkit，但要求兼容驱动。

> **脚本按系统独立：** Windows 用 `.bat`，Linux 用 `setup-linux.sh` + `scripts/linux/`，macOS 用 `setup-macos.sh` + `scripts/macos/`；跨平台核心统一为 `uv run MiniLLM-Lab ...`。旧的 `setup.sh`、`scripts/*.sh` 保留为按 `uname` 分发的兼容入口。PowerShell 不是运行依赖。

脚本不会安装或升级 NVIDIA 驱动，不会覆盖配置、数据或 checkpoint，也不会自动启动训练。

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

- PyTorch 的 Linux 轮子按 manylinux_2_28 构建，要求 glibc ≥ 2.28（Ubuntu 20.04+、Debian 10+、CentOS/RHEL 8+ 等）；更旧的发行版请先升级系统。
- 没有 NVIDIA GPU 时 `setup-linux.sh` 会自动启用 `--allow-cpu`，训练回退 CPU（cu128 wheel 仍会安装，但不会使用 GPU）。
- 脚本缺少 `curl`/`wget` 时只给出修复建议，不会自动调用 `sudo`。
- 训练序列见 [scripts/linux/README.md](../scripts/linux/README.md)。

## macOS（Apple Silicon，macOS 11+）

```bash
chmod +x setup-macos.sh scripts/macos/*.sh
./setup-macos.sh --with-data
./scripts/macos/prepare_full_run.sh
```

- 仅支持 Apple Silicon（`arm64`）+ macOS 11 或更新版本；PyTorch 不再提供 Intel macOS 轮子。
- 没有 NVIDIA CUDA：`setup-macos.sh` 与 `scripts/macos/prepare_full_run.sh` 会自动添加 `--allow-cpu`，并跳过 `--cuda-only` 基准。
- 训练内核未接入 MPS，macOS 实际以 CPU 运行；只适合概念实验/小模型，完整三阶段训练会非常慢。
- `--with-monitoring` 的 NVML 监控在 macOS 上不可用，安装也不会获得 GPU 遥测。
- 训练序列见 [scripts/macos/README.md](../scripts/macos/README.md)。

## 独立检查

```bash
uv run MiniLLM-Lab doctor
uv run MiniLLM-Lab doctor --format json --output runs/readiness/doctor.json
uv run MiniLLM-Lab ready --stage pretrain
uv run MiniLLM-Lab ready --stage sft
uv run MiniLLM-Lab ready --stage dpo
```

`doctor` 描述环境；`ready` 是严格门禁。CPU 教学验证必须显式添加 `--allow-cpu`；macOS 的 `setup-macos.sh` / `scripts/macos/prepare_full_run.sh` 会自动添加。

## 准备脚本参数

Windows 批处理使用单横线，Linux/macOS 脚本使用双横线：

- `-DryRun` / `--dry-run`：不下载数据、不跑基准。
- `-Offline` / `--offline`：禁止联网。
- `-WithMonitoring` / `--with-monitoring`：安装 NVML 可选依赖。
- `-AllowCpu` / `--allow-cpu`：允许 CPU 验证并跳过 CUDA 基准。没有 `nvidia-smi` 时脚本会自动启用该选项（macOS 始终启用）。
- `-Config <path>` / `--config <path>`：选择配置文件。
- `-ReportDir <dir>` / `--report-dir <dir>`：报告输出目录（默认 `runs/readiness`）。

成功报告位于 `runs/readiness/`，只表示允许创建 Pretrain 任务。

## 故障恢复

- `uv sync --frozen` 失败：检查代理、磁盘和 uv 缓存权限。
- CUDA 不可用：先检查 `nvidia-smi`，再确认 doctor 中 PyTorch 为 cu128 构建。
- 数据失败：重新运行 `MiniLLM-Lab prepare`；有效文件会被复用。
- SFT/DPO 被拦截：先完成上游阶段并检查 `pretrain_best.pth` 或 `sft_best.pth`。
- 磁盘不足：移动项目或释放空间；检查器不会自动删除文件。

## 已知依赖公告（暂时保留，已评估风险）

`uv audit` 仍有三条公告无法在当前依赖树里消除，都由上游约束决定：

| 包 | 现状 | 为什么不动 | 实际暴露面 |
|---|---|---|---|
| `setuptools` 81.0.0 | 3 条公告 | `torch 2.11` 硬性要求 `setuptools<82`，单独升级会把 torch 降到 2.10 | 公告针对 sdist/wheel 安装期行为，训练与推理都不调用它 |
| `torch` 2.11.0+cu128 | 1 条公告 | 修复版本是 2.13，升级会动到 Blackwell(sm_120) 的 cu128 轮子 | 公告在 `torch.jit`，本项目完全不使用 TorchScript |
| `filelock` 4.1.0 | 仅 Python 3.10 分支 | `filelock 4.2+` 要求 Python ≥ 3.11；本项目支持 3.10–3.14 | 3.11 及以上实际装的是 4.2.9（无公告）；3.10 分支只在解析旧环境时命中 |

前两条要等升级上游依赖才会消失；第三条要等放弃 Python 3.10 支持。
