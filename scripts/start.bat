@echo off
setlocal
cd /d "%~dp0.."
if not exist data mkdir data
powershell -NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -Command "if (Get-NetTCPConnection -LocalPort 8899 -State Listen -ErrorAction SilentlyContinue) { exit 0 }; Start-Process -FilePath 'bin\web2_v4.3.1.exe' -WorkingDirectory '%~dp0..' -WindowStyle Hidden -RedirectStandardOutput 'data\web.out.log' -RedirectStandardError 'data\web.err.log'"
powershell -NoProfile -Command "try { $r=Invoke-RestMethod 'http://localhost:8899/api/health' -TimeoutSec 5; Write-Host ('started v'+$r.version) } catch { Write-Host 'start failed, see data\web.err.log' }"
endlocal

