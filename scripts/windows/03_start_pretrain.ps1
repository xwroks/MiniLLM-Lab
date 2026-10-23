param(
    [ValidateSet("minimal", "balanced", "throughput")][string]$Profile = "minimal",
    [switch]$Resume,
    [string]$Config,
    [string]$OutputDir
)

. (Join-Path $PSScriptRoot "_common.ps1")
Start-TrainingStage -Stage pretrain -Profile $Profile -Resume:$Resume -Config $Config -OutputDir $OutputDir
