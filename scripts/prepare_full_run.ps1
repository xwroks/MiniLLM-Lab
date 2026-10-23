# Prepare every prerequisite for a real training run without starting training.
param(
    [switch]$DryRun,
    [switch]$Offline,
    [switch]$WithMonitoring,
    [switch]$AllowCpu,
    [string]$Config,
    [string]$ReportDir = "runs/readiness"
)
$ErrorActionPreference = "Stop"
$env:PYTHONIOENCODING = "utf-8"
$ProjectRoot = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location -LiteralPath $ProjectRoot

function Resolve-Uv {
    if ($env:LLM_LAB_UV -and (Test-Path -LiteralPath $env:LLM_LAB_UV)) { return $env:LLM_LAB_UV }
    $command = Get-Command uv -ErrorAction SilentlyContinue
    if ($command) { return $command.Source }
    throw "uv not found; run setup.ps1 first"
}
function Invoke-Uv {
    param([Parameter(ValueFromRemainingArguments=$true)][string[]]$Arguments)
    & $script:UvExe @Arguments
    if ($LASTEXITCODE -ne 0) { throw "uv $($Arguments -join ' ') failed ($LASTEXITCODE)" }
}

try {
    $script:UvExe = Resolve-Uv
    if ($WithMonitoring) {
        $sync = @("sync", "--frozen", "--extra", "monitoring")
        if ($Offline) { $sync += "--offline" }
        Invoke-Uv @sync
    }
    $reportCandidate = if ([System.IO.Path]::IsPathRooted($ReportDir)) {
        $ReportDir
    } else {
        Join-Path $ProjectRoot $ReportDir
    }
    $resolvedReportDir = [System.IO.Path]::GetFullPath($reportCandidate)
    New-Item -ItemType Directory -Force -Path $resolvedReportDir | Out-Null
    $stamp = Get-Date -Format "yyyyMMdd-HHmmssfff"
    $doctorReport = Join-Path $resolvedReportDir "doctor-$stamp.json"
    $readyReport = Join-Path $resolvedReportDir "pretrain-$stamp.json"
    Invoke-Uv run --no-sync LLM-Lab doctor --format json --output $doctorReport
    if (-not $DryRun) {
        $prepare = @("run", "--no-sync", "LLM-Lab", "prepare")
        if ($Config) { $prepare += @("--config", $Config) }
        if ($Offline) { $prepare += "--offline" }
        Invoke-Uv @prepare
        if (-not $AllowCpu) {
            $benchmark = @("run", "--no-sync", "LLM-Lab", "benchmark", "--profile", "minimal",
                           "--steps", "1", "--warmup", "1", "--cuda-only",
                           "--output", (Join-Path $resolvedReportDir "gpu-smoke-$stamp.json"))
            if ($Config) { $benchmark += @("--config", $Config) }
            Invoke-Uv @benchmark
        }
    }
    $ready = @("run", "--no-sync", "LLM-Lab", "ready", "--stage", "pretrain", "--format", "json", "--output", $readyReport)
    if ($Config) { $ready += @("--config", $Config) }
    if ($AllowCpu) { $ready += "--allow-cpu" }
    Invoke-Uv @ready
    Copy-Item -LiteralPath $readyReport -Destination (Join-Path $resolvedReportDir "latest.json") -Force
    Write-Output "Pretrain prerequisites are ready. Report: $readyReport"
    exit 0
} catch {
    Write-Error $_
    exit 1
}
