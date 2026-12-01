@echo off
rem Shared helpers for the Windows launcher scripts.
rem
rem Usage:
rem   call "%~dp0_common.bat" init
rem       -> sets PROJECT_ROOT, LLMLAB_EXE; cd to project root
rem   call "%~dp0_common.bat" start-stage <stage> <profile> <resume 0|1> <config> <output-dir>
rem       -> readiness gate + training invocation used by 03/04/05
rem
rem All messages are English on purpose: cmd.exe decodes batch files with the
rem OEM code page, so non-ASCII literals are not portable across locales.

if /i "%~1"=="init" goto :init
if /i "%~1"=="start-stage" goto :start_stage
echo Unknown helper: %~1 1>&2
exit /b 2

:init
for %%I in ("%~dp0..\..") do set "PROJECT_ROOT=%%~fI"
set "LLMLAB_EXE="
if defined LLM_LAB_EXE if exist "%LLM_LAB_EXE%" for %%I in ("%LLM_LAB_EXE%") do set "LLMLAB_EXE=%%~fI"
if not defined LLMLAB_EXE if exist "%PROJECT_ROOT%\.venv\Scripts\MiniLLM-Lab.exe" set "LLMLAB_EXE=%PROJECT_ROOT%\.venv\Scripts\MiniLLM-Lab.exe"
if not defined LLMLAB_EXE if exist "%PROJECT_ROOT%\.venv\Scripts\LLM-Lab.exe" set "LLMLAB_EXE=%PROJECT_ROOT%\.venv\Scripts\LLM-Lab.exe"
if not defined LLMLAB_EXE goto :no_exe
rem cd /d cannot enter a UNC path; pushd maps it to a temporary drive instead.
if "%PROJECT_ROOT:~0,2%"=="\\" (
    pushd "%PROJECT_ROOT%" >nul 2>&1
) else (
    cd /d "%PROJECT_ROOT%"
)
if errorlevel 1 (
    echo Failed to enter "%PROJECT_ROOT%"; map a UNC share to a drive letter. 1>&2
    exit /b 1
)
set "PYTHONIOENCODING=utf-8"
rem Python writes Unicode through the Windows console API, so the code page
rem only matters for redirected output and third-party tools.
if not defined LLM_LAB_SKIP_CHCP chcp 65001 >nul 2>&1
exit /b 0

:no_exe
echo MiniLLM-Lab executable not found. Run setup.bat -WithData first. 1>&2
exit /b 1

:start_stage
rem %2=stage %3=profile %4=resume(1/0) %5=config %6=output-dir
setlocal EnableExtensions
set "STAGE=%~2"
set "PROFILE=%~3"
set "RESUME=%~4"
set "CONFIG=%~5"
set "OUTPUTDIR=%~6"

if not "%RESUME%"=="1" goto :stage_ready
set "STATE_DIR=%PROJECT_ROOT%\checkpoints\%STAGE%_state"
set "INDEX=%STATE_DIR%\index.json"
if exist "%INDEX%" goto :index_found
echo Cannot resume %STAGE%: recovery index not found at "%INDEX%" 1>&2
endlocal & exit /b 1

:index_found
set "LATEST="
rem Parse the small index JSON without external tools: match the exact
rem "latest": key (index.json also contains "name": "latest").
for /f "tokens=2 delims=:" %%A in ('findstr /i /c:"\"latest\":" "%INDEX%" 2^>nul') do set "LATEST=%%A"
if defined LATEST goto :strip_latest
echo Cannot resume %STAGE%: recovery index has no usable checkpoint name 1>&2
endlocal & exit /b 1

:strip_latest
set "LATEST=%LATEST: =%"
set "LATEST=%LATEST:"=%"
set "LATEST=%LATEST:,=%"
if defined LATEST goto :check_separators
echo Cannot resume %STAGE%: recovery index has no usable checkpoint name 1>&2
endlocal & exit /b 1

:check_separators
rem The index must only name a file inside its own state directory.
if not "%LATEST%"=="%LATEST:\=%" goto :bad_name
if not "%LATEST%"=="%LATEST:/=%" goto :bad_name
if not "%LATEST%"=="%LATEST::=%" goto :bad_name
if not "%LATEST%"=="%LATEST:..=%" goto :bad_name
goto :check_checkpoint

:bad_name
echo Cannot resume %STAGE%: recovery index contains an invalid checkpoint name 1>&2
endlocal & exit /b 1

:check_checkpoint
rem `if exist` 对目录同样为真；latest 必须是状态目录里的普通文件。
if exist "%STATE_DIR%\%LATEST%\*" goto :bad_name
if exist "%STATE_DIR%\%LATEST%" goto :stage_ready
echo Cannot resume %STAGE%: recovery checkpoint not found at "%STATE_DIR%\%LATEST%" 1>&2
endlocal & exit /b 1

:stage_ready
rem 不要在括号块里展开含引号的路径：路径里的 ")" 会提前结束块解析。
set "CONFIG_ARG="
if not "%CONFIG%"=="" set CONFIG_ARG=--config "%CONFIG%"
set "OUTPUT_ARG="
if not "%OUTPUTDIR%"=="" set OUTPUT_ARG=--output-dir "%OUTPUTDIR%"
set "READY_ARGS=%CONFIG_ARG%"
rem setup.bat 在无 NVIDIA 时自动启用 CPU；训练门禁必须保持一致，
rem 否则同一台机器 setup 通过、03/04/05 却被 ready 拦下。
where nvidia-smi >nul 2>&1
if errorlevel 1 if defined READY_ARGS set "READY_ARGS=%READY_ARGS% --allow-cpu"
if errorlevel 1 if not defined READY_ARGS set "READY_ARGS=--allow-cpu"
set "TRAIN_ARGS=--no-resume"
if "%RESUME%"=="1" set "TRAIN_ARGS=--resume"
if defined CONFIG_ARG set "TRAIN_ARGS=%TRAIN_ARGS% %CONFIG_ARG%"
if defined OUTPUT_ARG set "TRAIN_ARGS=%TRAIN_ARGS% %OUTPUT_ARG%"

call "%LLMLAB_EXE%" ready --stage %STAGE% %READY_ARGS%
if errorlevel 1 goto :ready_failed
call "%LLMLAB_EXE%" train %STAGE% --profile %PROFILE% %TRAIN_ARGS%
if errorlevel 1 goto :train_failed
endlocal & exit /b 0

:ready_failed
echo Readiness check failed for %STAGE%. 1>&2
endlocal & exit /b 1

:train_failed
echo Training command failed for %STAGE%. 1>&2
endlocal & exit /b 1
