@echo off
setlocal
cd /d "%~dp0.."
if not exist data mkdir data
powershell -NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -Command "$a=Get-NetTCPConnection -LocalPort 8800 -State Listen -ErrorAction SilentlyContinue; $b=Get-NetTCPConnection -LocalPort 8900 -State Listen -ErrorAction SilentlyContinue; if ($a -and $b) { exit 0 }; if ($a -or $b) { Write-Host 'port 8800 or 8900 is occupied; run stop.bat first'; exit 2 }; Start-Process -FilePath 'bin\web2_v4.12.7.exe' -WorkingDirectory '%~dp0..' -WindowStyle Hidden -RedirectStandardOutput 'data\web.out.log' -RedirectStandardError 'data\web.err.log'"
if errorlevel 2 (
  echo start failed: port occupied, run scripts\stop.bat first
  endlocal
  exit /b 1
)
powershell -NoProfile -Command "try { $p=Invoke-RestMethod 'http://127.0.0.1:8800/api/health' -TimeoutSec 5; $a=Invoke-RestMethod 'http://127.0.0.1:8900/api/health' -TimeoutSec 5; Write-Host ('started v'+$p.version+' player=8800 admin=8900') } catch { Write-Host 'start failed, see data\web.err.log' }"
endlocal




