@echo off
setlocal EnableExtensions
set "SYS=%SystemRoot%\System32"
"%SYS%\chcp.com" 65001 >nul 2>nul
title AI股灵 - 重启
cd /d "%~dp0"

echo [信息] 正在停止服务...
call "%~dp0stop.bat"
if errorlevel 1 (
  echo [错误] 停止失败，重启中止
  endlocal & exit /b 1
)

"%SYS%\ping.exe" -n 2 127.0.0.1 >nul

echo [信息] 正在重新启动服务...
call "%~dp0start.bat"
set "CODE=%errorlevel%"
if "%CODE%"=="0" (
  echo [提示] 若启用了 AI 自主交易，重启后需在管理端手动恢复运行
  echo.
)
endlocal & exit /b %CODE%
