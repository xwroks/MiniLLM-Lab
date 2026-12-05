@echo off
chcp 65001 >nul
cd /d "%~dp0"
echo 正在重启 AI股灵...
taskkill /f /im web.exe 2>nul
timeout /t 1 >nul
start "" /min bin\web.exe
timeout /t 2 >nul
echo 服务已重启: http://localhost:8899
pause
