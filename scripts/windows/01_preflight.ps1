param()

. (Join-Path $PSScriptRoot "_common.ps1")

$reportDir = "runs/readiness"
New-Item -ItemType Directory -Force -Path $reportDir | Out-Null
Invoke-LlmLab doctor --format json --output "$reportDir/doctor-startup.json"
Invoke-LlmLab ready --stage pretrain --format json --output "$reportDir/pretrain-startup.json"
Write-Output "Preflight passed. Continue with 02_start_console.ps1 or 03_start_pretrain.ps1."
