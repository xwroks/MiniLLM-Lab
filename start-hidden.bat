@echo off
chcp 65001 >nul
cd /d "%~dp0"
echo 正在后台启动 AI股灵 Web 面板...
start "" /min bin\web.exe
timeout /t 2 >nul
echo 服务已启动，浏览器打开: http://localhost:8800
pause
