# Windows 启动与训练脚本

所有命令均从项目根目录执行，首次正式训练按编号操作。脚本会自动使用项目的 `.venv`，任何门禁失败都会立即停止。

## 1. 启动前检查

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\windows\01_preflight.ps1
```

## 2. 启动 Web 控制台

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\windows\02_start_console.ps1
```

仅使用命令行训练时，第 2 步可以跳过。控制台只监听 `127.0.0.1`。
该脚本会持续占用当前终端；保留它运行，并在新的 PowerShell 窗口执行第 3–5 步。

## 3. 正式预训练

首次运行默认从零开始：

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\windows\03_start_pretrain.ps1
```

中断后恢复：

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\windows\03_start_pretrain.ps1 -Resume
```

## 4. SFT

预训练完成并生成 `checkpoints/pretrain_best.pth` 后执行：

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\windows\04_start_sft.ps1
```

## 5. DPO

SFT 完成并生成 `checkpoints/sft_best.pth` 后执行：

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\windows\05_start_dpo.ps1
```

## 6. 推理服务

脚本依次选择 DPO、SFT、预训练的最佳检查点，并仅监听本机：

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\windows\06_start_service.ps1
```

训练脚本支持 `-Profile minimal|balanced|throughput`、`-Config <path>` 和 `-OutputDir <path>`。首次阶段训练不要使用 `-Resume`；只有从该阶段恢复点继续时才使用。
