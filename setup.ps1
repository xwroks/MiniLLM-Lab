# LLM-Lab Windows idempotent environment bootstrap.
param(
    [switch]$WithData,
    [switch]$WithMonitoring,
    [switch]$Offline,
    [switch]$AllowCpu,
    [string]$PythonVersion = "3.12",
    [switch]$SkipPythonInstall,
    [switch]$Help
)

$ErrorActionPreference = "Stop"
try { [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false) } catch {}
$env:PYTHONIOENCODING = "utf-8"
$ProjectRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location -LiteralPath $ProjectRoot

if ($Help) {
    Write-Output @"
LLM-Lab Windows setup

  .\setup.ps1 -WithData            Download and validate training data
  .\setup.ps1 -WithMonitoring      Install optional NVML monitoring
  .\setup.ps1 -Offline             Forbid network access
  .\setup.ps1 -AllowCpu            Allow CPU-only readiness
  .\setup.ps1 -PythonVersion 3.12  Select uv-managed Python
  .\setup.ps1 -SkipPythonInstall   Reuse an existing compatible Python
"@
    exit 0
}

if (-not (Test-Path -LiteralPath (Join-Path $ProjectRoot "pyproject.toml"))) {
    Write-Error "pyproject.toml not found"
    exit 2
}

function Resolve-Uv {
    if ($env:LLM_LAB_UV -and (Test-Path -LiteralPath $env:LLM_LAB_UV)) {
        return $env:LLM_LAB_UV
    }
    $command = Get-Command uv -ErrorAction SilentlyContinue
    if ($command) { return $command.Source }
    $local = Join-Path $env:USERPROFILE ".local\bin\uv.exe"
    if (Test-Path -LiteralPath $local) { return $local }
    if ($Offline) { throw "uv is missing and -Offline forbids installation" }
    Write-Output "Installing uv from the official installer..."
    $installer = (Invoke-WebRequest -UseBasicParsing -Uri "https://astral.sh/uv/install.ps1").Content
    Invoke-Expression $installer
    if (Test-Path -LiteralPath $local) { return $local }
    throw "uv installation completed but uv.exe was not found"
}

function Invoke-Uv {
    param([Parameter(ValueFromRemainingArguments=$true)][string[]]$Arguments)
    & $script:UvExe @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "uv $($Arguments -join ' ') failed with exit code $LASTEXITCODE"
    }
}

try {
    $script:UvExe = Resolve-Uv
    Write-Output "Using uv: $script:UvExe"
    if (-not $SkipPythonInstall) {
        if ($Offline) {
            Invoke-Uv python find $PythonVersion
        } else {
            Invoke-Uv python install $PythonVersion
        }
    }
    $sync = @("sync", "--frozen", "--python", $PythonVersion)
    if ($Offline) { $sync += "--offline" }
    # -SkipPythonInstall 的语义是"复用已安装的解释器"：不加这个开关时
    # uv sync --python 3.12 在缺 3.12 时仍会自动下载，等于没跳过。
    if ($SkipPythonInstall) { $sync += "--no-python-downloads" }
    if ($WithMonitoring) { $sync += @("--extra", "monitoring") }
    Invoke-Uv @sync
    Invoke-Uv run --no-sync LLM-Lab doctor
    if ($WithData) {
        $prepare = @("run", "--no-sync", "LLM-Lab", "prepare")
        if ($Offline) { $prepare += "--offline" }
        Invoke-Uv @prepare
    }
    $ready = @("run", "--no-sync", "LLM-Lab", "ready", "--stage", "pretrain")
    if ($AllowCpu) { $ready += "--allow-cpu" }
    Invoke-Uv @ready
    Write-Output "LLM-Lab environment and pretrain readiness checks passed."
    exit 0
} catch {
    Write-Error $_
    exit 1
}
