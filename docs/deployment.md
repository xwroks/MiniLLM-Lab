# Windows 与 Linux 部署及正式训练准备

支持 Windows 10/11（原生 cmd 批处理脚本，无需 PowerShell）以及使用 Bash 4+ 的主流 x86_64 Linux。项目支持 Python 3.10–3.14，一键脚本默认由 uv 管理 Python 3.12。正式训练推荐 NVIDIA GPU；cu128 wheel 无需单独安装 CUDA Toolkit，但要求兼容驱动。

> **为什么不是全 BAT：** `.bat` 只能在 Windows 的 `cmd.exe` 中运行，无法作为 Linux/macOS 的启动脚本；因此 Windows 用 `.bat`，Linux/macOS 用 `.sh`，跨平台核心统一为 `uv run LLM-Lab ...`。PowerShell 不是运行依赖。

脚本不会安装或升级 NVIDIA 驱动，不会覆盖配置、数据或 checkpoint，也不会自动启动训练。

## Windows

```bat
.\setup.bat -WithData -WithMonitoring
scripts\prepare_full_run.bat
```

## Linux

```bash
chmod +x setup.sh scripts/prepare_full_run.sh
./setup.sh --with-data --with-monitoring
./scripts/prepare_full_run.sh
```

脚本缺少 `curl`/`wget` 时只给出修复建议，不会自动调用 `sudo`。

## 独立检查

```bash
uv run LLM-Lab doctor
uv run LLM-Lab doctor --format json --output runs/readiness/doctor.json
uv run LLM-Lab ready --stage pretrain
uv run LLM-Lab ready --stage sft
uv run LLM-Lab ready --stage dpo
```

`doctor` 描述环境；`ready` 是严格门禁。CPU 教学验证必须显式添加 `--allow-cpu`。

## 准备脚本参数

Windows 批处理使用单横线，Linux 脚本使用双横线：

- `-DryRun` / `--dry-run`：不下载数据、不跑基准。
- `-Offline` / `--offline`：禁止联网。
- `-WithMonitoring` / `--with-monitoring`：安装 NVML 可选依赖。
- `-AllowCpu` / `--allow-cpu`：允许 CPU 验证并跳过 CUDA 基准。
- `-Config <path>` / `--config <path>`：选择配置文件。
- `-ReportDir <dir>` / `--report-dir <dir>`：报告输出目录（默认 `runs/readiness`）。

成功报告位于 `runs/readiness/`，只表示允许创建 Pretrain 任务。

## 故障恢复

- `uv sync --frozen` 失败：检查代理、磁盘和 uv 缓存权限。
- CUDA 不可用：先检查 `nvidia-smi`，再确认 doctor 中 PyTorch 为 cu128 构建。
- 数据失败：重新运行 `LLM-Lab prepare`；有效文件会被复用。
- SFT/DPO 被拦截：先完成上游阶段并检查 `pretrain_best.pth` 或 `sft_best.pth`。
- 磁盘不足：移动项目或释放空间；检查器不会自动删除文件。
