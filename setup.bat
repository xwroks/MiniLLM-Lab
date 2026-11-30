@echo off
setlocal EnableExtensions
rem shift also moves %0, so freeze the script location before parsing args.
set "HERE=%~dp0"
set "SCRIPT_NAME=%~nx0"

rem MiniLLM-Lab Windows idempotent environment bootstrap (batch version).
rem All messages are English on purpose: cmd.exe decodes batch files with the
rem OEM code page, so non-ASCII literals are not portable across locales.

set "WITH_DATA=0"
set "WITH_MONITORING=0"
set "OFFLINE=0"
set "ALLOW_CPU=0"
set "SKIP_PYTHON=0"
set "PYVER=3.12"
set "STAGES="
set "HELP=0"

:parse
if "%~1"=="" goto :parsed
if /i "%~1"=="-WithData" set "WITH_DATA=1" & shift & goto :parse
if /i "%~1"=="-WithMonitoring" set "WITH_MONITORING=1" & shift & goto :parse
if /i "%~1"=="-Offline" set "OFFLINE=1" & shift & goto :parse
if /i "%~1"=="-AllowCpu" set "ALLOW_CPU=1" & shift & goto :parse
if /i "%~1"=="-SkipPythonInstall" set "SKIP_PYTHON=1" & shift & goto :parse
if /i "%~1"=="-PythonVersion" set "PYVER=%~2" & shift & shift & goto :parse
if /i "%~1"=="-Stages" goto :parse_stages
if /i "%~1"=="-Help" set "HELP=1" & shift & goto :parse
echo Unknown argument: %~1 1>&2
echo Run "%SCRIPT_NAME% -Help" for usage. 1>&2
exit /b 2

:parse_stages
if "%~2"=="" (
  echo Missing stage list after -Stages. Example: -Stages pretrain,sft 1>&2
  exit /b 2
)
set "STAGES=%~2"
shift
shift
goto :parse

:parsed
for %%I in ("%HERE%.") do set "PROJECT_ROOT=%%~fI"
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

if "%HELP%"=="1" goto :help
if not exist "pyproject.toml" goto :missing_pyproject

if "%ALLOW_CPU%"=="1" goto :cpu_decided
where nvidia-smi >nul 2>&1
if not errorlevel 1 goto :cpu_decided
set "ALLOW_CPU=1"
echo No NVIDIA GPU detected; enabling CPU fallback.
:cpu_decided

set "PYTHONIOENCODING=utf-8"
if not defined LLM_LAB_SKIP_CHCP chcp 65001 >nul 2>&1

call :resolve_uv
if errorlevel 1 exit /b 1
echo Using uv: %UV%

if "%SKIP_PYTHON%"=="1" goto :sync
if "%OFFLINE%"=="1" goto :find_python
call "%UV%" python install %PYVER%
if errorlevel 1 goto :uv_failed
goto :sync

:find_python
call "%UV%" python find %PYVER%
if errorlevel 1 goto :uv_failed

:sync
set "SYNC_ARGS=sync --frozen --python %PYVER%"
if "%OFFLINE%"=="1" set "SYNC_ARGS=%SYNC_ARGS% --offline"
rem -SkipPythonInstall means "reuse an existing interpreter"; without this
rem flag uv sync would silently download the requested version.
if "%SKIP_PYTHON%"=="1" set "SYNC_ARGS=%SYNC_ARGS% --no-python-downloads"
if "%WITH_MONITORING%"=="1" set "SYNC_ARGS=%SYNC_ARGS% --extra monitoring"
call "%UV%" %SYNC_ARGS%
if errorlevel 1 goto :uv_failed

call "%UV%" run --no-sync MiniLLM-Lab doctor
if errorlevel 1 goto :uv_failed

if not "%WITH_DATA%"=="1" goto :maybe_ready
set "PREPARE_ARGS=run --no-sync MiniLLM-Lab prepare"
if "%OFFLINE%"=="1" set "PREPARE_ARGS=%PREPARE_ARGS% --offline"
if not "%STAGES%"=="" set PREPARE_ARGS=%PREPARE_ARGS% --stages %STAGES%
call "%UV%" %PREPARE_ARGS%
if errorlevel 1 goto :uv_failed
goto :ready

:maybe_ready
if exist "data\processed\pretrain_meta.json" goto :ready
echo Environment checks passed. Data is not prepared yet; skipped strict pretrain readiness.
if "%ALLOW_CPU%"=="1" (
    echo Run: uv run MiniLLM-Lab prepare   then: uv run MiniLLM-Lab ready --stage pretrain --allow-cpu
) else (
    echo Run: uv run MiniLLM-Lab prepare   then: uv run MiniLLM-Lab ready --stage pretrain
)
exit /b 0

:ready
set "READY_ARGS=run --no-sync MiniLLM-Lab ready --stage pretrain"
if "%ALLOW_CPU%"=="1" set "READY_ARGS=%READY_ARGS% --allow-cpu"
call "%UV%" %READY_ARGS%
if errorlevel 1 goto :uv_failed

echo MiniLLM-Lab environment and pretrain readiness checks passed.
exit /b 0

:help
echo MiniLLM-Lab Windows setup
echo.
echo   setup.bat -WithData            Prepare local data (or LLM_LAB_DATASET_ID)
echo   setup.bat -Stages pretrain,sft Limit -WithData to selected stages
echo   setup.bat -WithMonitoring      Install optional NVML monitoring
echo   setup.bat -Offline             Forbid network access
echo   setup.bat -AllowCpu            Allow CPU-only readiness
echo   setup.bat -PythonVersion 3.12  Select uv-managed Python
echo   setup.bat -SkipPythonInstall   Reuse an existing compatible Python
exit /b 0

:missing_pyproject
echo pyproject.toml not found 1>&2
exit /b 2

:resolve_uv
set "UV="
if defined LLM_LAB_UV if exist "%LLM_LAB_UV%" set "UV=%LLM_LAB_UV%"
if defined UV exit /b 0
for /f "delims=" %%I in ('where uv 2^>nul') do if not defined UV set "UV=%%I"
if defined UV exit /b 0
if exist "%USERPROFILE%\.local\bin\uv.exe" set "UV=%USERPROFILE%\.local\bin\uv.exe"
if defined UV exit /b 0
if "%OFFLINE%"=="1" goto :uv_missing_offline
echo uv is not installed. Install it from https://astral.sh/uv and re-run setup.bat. 1>&2
echo (The batch setup keeps Python bootstrapping explicit; install uv once manually.) 1>&2
exit /b 1

:uv_missing_offline
echo uv is missing and -Offline forbids installation 1>&2
exit /b 1

:uv_failed
echo Setup step failed with exit code %ERRORLEVEL%. 1>&2
exit /b 1
