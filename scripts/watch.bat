@echo off
rem 后台守护：隐藏窗口运行 scripts\watch_web.ps1（探活 + 异常自动拉起）
setlocal EnableExtensions
set "SYS=%SystemRoot%\System32"
set "PS=%SYS%\WindowsPowerShell\v1.0\powershell.exe"
cd /d "%~dp0.."
if not exist "logs" mkdir "logs"

"%PS%" -NoProfile -ExecutionPolicy Bypass -Command "Start-Process -FilePath '%PS%' -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-WindowStyle','Hidden','-File','%~dp0watch_web.ps1' -WorkingDirectory '%~dp0..' -WindowStyle Hidden -RedirectStandardOutput '%~dp0..\logs\watch.log' -RedirectStandardError '%~dp0..\logs\watch.err.log'"
if errorlevel 1 (
  echo [错误] 守护进程后台启动失败
  endlocal & exit /b 1
)
echo [完成] 守护进程已在后台运行（日志 logs\watch.log）
endlocal & exit /b 0
