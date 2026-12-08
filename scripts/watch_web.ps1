param(
  [int]$Port = 8800,
  [int]$IntervalSec = 60
)

# 静默守护：每 60 秒探活，异常退出时由 start_web.ps1 重新拉起。
$ErrorActionPreference = "SilentlyContinue"
$start = Join-Path $PSScriptRoot "start_web.ps1"
while ($true) {
  & $start -Port $Port | Out-Null
  Start-Sleep -Seconds ([Math]::Max(10, $IntervalSec))
}
