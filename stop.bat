@echo off
setlocal EnableExtensions EnableDelayedExpansion
set "SYS=%SystemRoot%\System32"
"%SYS%\chcp.com" 65001 >nul 2>nul
title AI股灵 - 停止
cd /d "%~dp0"

set "FOUND=0"

rem 切到 System32，避免受限 PATH 下管道命令找不到 netstat / findstr
pushd "%SYS%"

rem 1) 按可执行文件名结束所有历史版本（web2_v*.exe）
for /f "delims=" %%F in ('dir /b "%~dp0bin\web2_v*.exe" 2^>nul') do (
  tasklist.exe /FI "IMAGENAME eq %%F" /NH 2>nul | findstr.exe /i /c:"%%F" >nul && (
    echo [信息] 结束进程 %%F
    taskkill.exe /F /IM "%%F" >nul 2>&1
    set "FOUND=1"
  )
)

rem 2) 兜底：结束仍占用 8800 / 8900 的监听进程
for %%P in (8800 8900) do (
  for /f "tokens=5" %%I in ('netstat.exe -ano ^| findstr.exe /r /c:":%%P .*LISTENING"') do (
    echo [信息] 结束占用端口 %%P 的进程 PID=%%I
    taskkill.exe /F /PID %%I >nul 2>&1
    set "FOUND=1"
  )
)

if "%FOUND%"=="0" (
  echo [提示] 没有发现运行中的服务
  popd
  echo.
  endlocal & exit /b 0
)

rem 等待端口释放，最多约 10 秒
set /a TRY=0
:wait
ping.exe -n 2 127.0.0.1 >nul
set "BUSY=0"
for %%P in (8800 8900) do (
  netstat.exe -ano | findstr.exe /r /c:":%%P .*LISTENING" >nul && set "BUSY=1"
)
if "%BUSY%"=="0" goto :done
set /a TRY+=1
if %TRY% lss 5 goto :wait
popd
echo [警告] 端口仍被占用，可能有更高权限的进程，请用管理员身份重试
echo.
endlocal & exit /b 1

:done
popd
echo.
echo [完成] 玩家端 8800 与管理端 8900 已停止
echo.
endlocal & exit /b 0
