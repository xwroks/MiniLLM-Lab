@echo off
rem 兼容入口：统一走 start.bat（服务进程仅隐藏后台运行）
cd /d "%~dp0"
call "%~dp0start.bat" %*
exit /b %errorlevel%
