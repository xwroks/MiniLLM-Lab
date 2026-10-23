$ErrorActionPreference = "Stop"
$env:PYTHONIOENCODING = "utf-8"

$script:ProjectRoot = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
Set-Location -LiteralPath $script:ProjectRoot

function Resolve-LlmLabExecutable {
    if ($env:LLM_LAB_EXE -and (Test-Path -LiteralPath $env:LLM_LAB_EXE -PathType Leaf)) {
        return (Resolve-Path -LiteralPath $env:LLM_LAB_EXE).Path
    }
    $candidate = Join-Path $script:ProjectRoot ".venv\Scripts\LLM-Lab.exe"
    if (Test-Path -LiteralPath $candidate -PathType Leaf) {
        return $candidate
    }
    throw "LLM-Lab executable not found. Run .\setup.ps1 -WithData first."
}

$script:LlmLabExecutable = Resolve-LlmLabExecutable

function Invoke-LlmLab {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Arguments)
    & $script:LlmLabExecutable @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "LLM-Lab $($Arguments -join ' ') failed with exit code $LASTEXITCODE"
    }
}

function Start-TrainingStage {
    param(
        [Parameter(Mandatory = $true)][ValidateSet("pretrain", "sft", "dpo")][string]$Stage,
        [Parameter(Mandatory = $true)][ValidateSet("minimal", "balanced", "throughput")][string]$Profile,
        [switch]$Resume,
        [string]$Config,
        [string]$OutputDir
    )
    if ($Resume) {
        $stateDir = Join-Path $script:ProjectRoot "checkpoints\${Stage}_state"
        $indexPath = Join-Path $stateDir "index.json"
        if (-not (Test-Path -LiteralPath $indexPath -PathType Leaf)) {
            throw "Cannot resume ${Stage}: recovery index not found at $indexPath"
        }
        $index = Get-Content -LiteralPath $indexPath -Raw | ConvertFrom-Json
        $latest = [string]$index.latest
        if (-not $latest -or (Split-Path -Leaf $latest) -ne $latest) {
            throw "Cannot resume ${Stage}: recovery index contains an invalid checkpoint name"
        }
        $checkpointPath = Join-Path $stateDir $latest
        if (-not (Test-Path -LiteralPath $checkpointPath -PathType Leaf)) {
            throw "Cannot resume ${Stage}: recovery checkpoint not found at $checkpointPath"
        }
    }
    $readyArguments = @("ready", "--stage", $Stage)
    if ($Config) { $readyArguments += @("--config", $Config) }
    Invoke-LlmLab @readyArguments

    $trainArguments = @("train", $Stage, "--profile", $Profile)
    $trainArguments += if ($Resume) { "--resume" } else { "--no-resume" }
    if ($Config) { $trainArguments += @("--config", $Config) }
    if ($OutputDir) { $trainArguments += @("--output-dir", $OutputDir) }
    Invoke-LlmLab @trainArguments
}
