param(
    [string]$Checkpoint,
    [string]$Config,
    [ValidateRange(1, 65535)][int]$Port = 8998,
    [ValidateRange(1, 16)][int]$MaxConcurrency = 1
)

. (Join-Path $PSScriptRoot "_common.ps1")

if (-not $Checkpoint) {
    foreach ($name in @("dpo_best.pth", "sft_best.pth", "pretrain_best.pth")) {
        $candidate = Join-Path $script:ProjectRoot "checkpoints\$name"
        if (Test-Path -LiteralPath $candidate -PathType Leaf) {
            $Checkpoint = $candidate
            break
        }
    }
}
if (-not $Checkpoint -or -not (Test-Path -LiteralPath $Checkpoint -PathType Leaf)) {
    throw "No trained checkpoint found. Complete at least pretraining or pass -Checkpoint."
}
$resolvedCheckpoint = (Resolve-Path -LiteralPath $Checkpoint).Path
$arguments = @(
    "serve", "--checkpoint", $resolvedCheckpoint,
    "--host", "127.0.0.1", "--port", [string]$Port,
    "--max-concurrency", [string]$MaxConcurrency
)
if ($Config) { $arguments += @("--config", $Config) }
Invoke-LlmLab @arguments
