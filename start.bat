@echo off
setlocal EnableExtensions EnableDelayedExpansion
set "SYS=%SystemRoot%\System32"
"%SYS%\chcp.com" 65001 >nul 2>nul
title AI股灵 - 启动
cd /d "%~dp0"

if not exist "data" mkdir "data"
if not exist "logs" mkdir "logs"
if not exist "bin" (
  echo [错误] 未找到 bin 目录，请在项目根目录运行本脚本
  goto :fail
)

rem 自动选择 bin 下最新构建的 web2_v*.exe（按修改时间）
set "EXE="
for /f "delims=" %%F in ('dir /b /a-d /o-d "bin\web2_v*.exe" 2^>nul') do (
  if not defined EXE set "EXE=bin\%%F"
)
if not defined EXE (
  echo [错误] bin 目录下没有 web2_v*.exe，请先运行 scripts\build.bat
  goto :fail
)
for %%A in ("%EXE%") do set "NAME=%%~nxA"
set "VER=%NAME:web2_v=%"
set "VER=%VER:.exe=%"
set "HEALTH=http://127.0.0.1:8800/api/health"

rem 已在运行则直接报告
"%SYS%\curl.exe" -s -o nul -m 2 "%HEALTH%" 2>nul
if not errorlevel 1 (
  echo [提示] 服务已在运行，无需重复启动
  goto :report
)

rem 端口被其它程序占用时先拦下，避免半启动
pushd "%SYS%"
for %%P in (8800 8900) do (
  netstat.exe -ano | findstr.exe /r /c:":%%P .*LISTENING" >nul && (
    echo [错误] 端口 %%P 已被其它进程占用，请先运行 stop.bat
    popd
    goto :fail
  )
)
popd

echo [信息] 启动 %NAME%
start "AI股灵 %VER%" /min cmd /c ""%EXE%" 1>>"logs\web_%VER%.log" 2>>"logs\web_%VER%.err.log""

set /a TRY=0
:wait
"%SYS%\ping.exe" -n 2 127.0.0.1 >nul
"%SYS%\curl.exe" -s -o nul -m 2 "%HEALTH%" 2>nul
if not errorlevel 1 goto :report
set /a TRY+=1
if %TRY% lss 25 goto :wait
echo [错误] 启动超时（约 50 秒），请查看 logs\web_%VER%.err.log
goto :fail

:report
echo.
echo   玩家端  http://127.0.0.1:8800/
echo   管理端  http://127.0.0.1:8900/admin
echo   版本    v%VER%（同一进程同时提供两端）
echo   日志    logs\web_%VER%.err.log
echo.
endlocal & exit /b 0

:fail
echo.
endlocal & exit /b 1
