@echo off
setlocal EnableExtensions
set "HERE=%~dp0"
call "%HERE%_common.bat" init
if errorlevel 1 exit /b 1

if not exist "runs\readiness" mkdir "runs\readiness"
call "%LLMLAB_EXE%" doctor --format json --output "runs/readiness/doctor-startup.json"
if errorlevel 1 exit /b 1
call "%LLMLAB_EXE%" ready --stage pretrain --format json --output "runs/readiness/pretrain-startup.json"
if errorlevel 1 exit /b 1

echo Preflight passed. Continue with 02_start_console.bat or 03_start_pretrain.bat.
exit /b 0
