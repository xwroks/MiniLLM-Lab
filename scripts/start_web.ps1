param(
  [string]$Exe = "",
  [int]$Port = 8800,
  [int]$HealthTimeoutSec = 20
)

$ErrorActionPreference = "SilentlyContinue"
$Root = Split-Path -Parent $PSScriptRoot
if (-not $Exe) {
  $Exe = Get-ChildItem -LiteralPath (Join-Path $Root "bin") -Filter "web2_v*.exe" |
    Sort-Object LastWriteTime -Descending | Select-Object -First 1 -ExpandProperty FullName
}
if (-not (Test-Path -LiteralPath $Exe)) { exit 2 }

$base = "http://127.0.0.1:$Port"
try {
  $r = Invoke-WebRequest -Uri "$base/api/health" -UseBasicParsing -TimeoutSec 3
  if ($r.StatusCode -eq 200 -and $r.Content -match '"status"\s*:\s*"ok"') { exit 0 }
} catch {}

$listener = Get-NetTCPConnection -LocalPort $Port -State Listen
if (-not $listener) {
  Start-Process -FilePath $Exe -WorkingDirectory $Root -WindowStyle Hidden
}

for ($i = 0; $i -lt ($HealthTimeoutSec * 2); $i++) {
  Start-Sleep -Milliseconds 500
  try {
    $r = Invoke-WebRequest -Uri "$base/api/health" -UseBasicParsing -TimeoutSec 3
    if ($r.StatusCode -eq 200 -and $r.Content -match '"status"\s*:\s*"ok"') { exit 0 }
  } catch {}
}
exit 1
