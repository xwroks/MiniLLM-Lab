@echo off
setlocal EnableExtensions
set "HERE=%~dp0"
set "SCRIPT_NAME=%~nx0"

set "CHECKPOINT="
set "CONFIG="
set "PORT=8998"
set "MAXCONCURRENCY=1"

:parse
if "%~1"=="" goto :run
if /i "%~1"=="-Checkpoint" set "CHECKPOINT=%~2" & shift & shift & goto :parse
if /i "%~1"=="-Config" set "CONFIG=%~2" & shift & shift & goto :parse
if /i "%~1"=="-Port" set "PORT=%~2" & shift & shift & goto :parse
if /i "%~1"=="-MaxConcurrency" set "MAXCONCURRENCY=%~2" & shift & shift & goto :parse
echo Unknown argument: %~1 1>&2
echo Usage: %SCRIPT_NAME% [-Checkpoint path] [-Config path] [-Port 8998] [-MaxConcurrency 1] 1>&2
exit /b 2

:run
call "%HERE%_common.bat" init
if errorlevel 1 exit /b 1

if not "%CHECKPOINT%"=="" goto :check_checkpoint
for %%N in (dpo_best.pth sft_best.pth pretrain_best.pth) do (
    if not defined CHECKPOINT if exist "checkpoints\%%N" set "CHECKPOINT=checkpoints\%%N"
)

:check_checkpoint
if "%CHECKPOINT%"=="" goto :no_checkpoint
if not exist "%CHECKPOINT%" goto :no_checkpoint
for %%I in ("%CHECKPOINT%") do set "CHECKPOINT=%%~fI"

set "SERVE_ARGS=--checkpoint "%CHECKPOINT%" --host 127.0.0.1 --port %PORT% --max-concurrency %MAXCONCURRENCY%"
if not "%CONFIG%"=="" set "SERVE_ARGS=%SERVE_ARGS% --config "%CONFIG%""
call "%LLMLAB_EXE%" serve %SERVE_ARGS%
exit /b %ERRORLEVEL%

:no_checkpoint
echo No trained checkpoint found. Complete at least pretraining or pass -Checkpoint. 1>&2
exit /b 1
