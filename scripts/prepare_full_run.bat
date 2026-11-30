@echo off
setlocal EnableExtensions
set "HERE=%~dp0"
set "SCRIPT_NAME=%~nx0"

rem Prepare every prerequisite for a real training run without starting it.
rem All messages are English: cmd.exe decodes .bat files with the OEM code page.

set "DRYRUN=0"
set "OFFLINE=0"
set "WITH_MONITORING=0"
set "ALLOW_CPU=0"
set "CONFIG="
set "REPORTDIR=runs\readiness"

:parse
if "%~1"=="" goto :parsed
if /i "%~1"=="-DryRun" set "DRYRUN=1" & shift & goto :parse
if /i "%~1"=="-Offline" set "OFFLINE=1" & shift & goto :parse
if /i "%~1"=="-WithMonitoring" set "WITH_MONITORING=1" & shift & goto :parse
if /i "%~1"=="-AllowCpu" set "ALLOW_CPU=1" & shift & goto :parse
if /i "%~1"=="-Config" set "CONFIG=%~2" & shift & shift & goto :parse
if /i "%~1"=="-ReportDir" set "REPORTDIR=%~2" & shift & shift & goto :parse
echo Unknown argument: %~1 1>&2
echo Usage: %SCRIPT_NAME% [-DryRun] [-Offline] [-WithMonitoring] [-AllowCpu] [-Config path] [-ReportDir dir] 1>&2
exit /b 2

:parsed
for %%I in ("%HERE%..") do set "PROJECT_ROOT=%%~fI"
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
if not defined LLM_LAB_SKIP_CHCP chcp 65001 >nul 2>&1

if "%ALLOW_CPU%"=="1" goto :cpu_decided
where nvidia-smi >nul 2>&1
if not errorlevel 1 goto :cpu_decided
set "ALLOW_CPU=1"
echo No NVIDIA GPU detected; enabling CPU fallback.
:cpu_decided

call :resolve_uv
if errorlevel 1 exit /b 1

if not "%WITH_MONITORING%"=="1" goto :reports
set "SYNC_ARGS=sync --frozen --extra monitoring"
if "%OFFLINE%"=="1" set "SYNC_ARGS=%SYNC_ARGS% --offline"
call "%UV%" %SYNC_ARGS%
if errorlevel 1 goto :uv_failed

:reports
for %%I in ("%REPORTDIR%") do set "REPORT_PATH=%%~fI"
if not exist "%REPORT_PATH%" mkdir "%REPORT_PATH%"
if errorlevel 1 goto :report_failed

set "STAMP="
call :make_stamp
set "DOCTOR_REPORT=%REPORT_PATH%\doctor-%STAMP%.json"
set "READY_REPORT=%REPORT_PATH%\pretrain-%STAMP%.json"

call "%UV%" run --no-sync MiniLLM-Lab doctor --format json --output "%DOCTOR_REPORT%"
if errorlevel 1 goto :uv_failed

if "%DRYRUN%"=="1" goto :ready

set "PREPARE_ARGS=run --no-sync MiniLLM-Lab prepare"
if not "%CONFIG%"=="" set "PREPARE_ARGS=%PREPARE_ARGS% --config "%CONFIG%""
if "%OFFLINE%"=="1" set "PREPARE_ARGS=%PREPARE_ARGS% --offline"
call "%UV%" %PREPARE_ARGS%
if errorlevel 1 goto :uv_failed

if "%ALLOW_CPU%"=="1" goto :ready
set "BENCH_ARGS=run --no-sync MiniLLM-Lab benchmark --profile minimal --steps 1 --warmup 1 --cuda-only --output "%REPORT_PATH%\gpu-smoke-%STAMP%.json""
if not "%CONFIG%"=="" set "BENCH_ARGS=%BENCH_ARGS% --config "%CONFIG%""
call "%UV%" %BENCH_ARGS%
if errorlevel 1 goto :uv_failed

:ready
set "READY_ARGS=run --no-sync MiniLLM-Lab ready --stage pretrain --format json --output "%READY_REPORT%""
if not "%CONFIG%"=="" set "READY_ARGS=%READY_ARGS% --config "%CONFIG%""
if "%ALLOW_CPU%"=="1" set "READY_ARGS=%READY_ARGS% --allow-cpu"
call "%UV%" %READY_ARGS%
if errorlevel 1 goto :uv_failed

copy /y "%READY_REPORT%" "%REPORT_PATH%\latest.json" >nul
echo Pretrain prerequisites are ready. Report: %READY_REPORT%
exit /b 0

:resolve_uv
set "UV="
if defined LLM_LAB_UV if exist "%LLM_LAB_UV%" set "UV=%LLM_LAB_UV%"
if defined UV exit /b 0
for /f "delims=" %%I in ('where uv 2^>nul') do if not defined UV set "UV=%%I"
if defined UV exit /b 0
if exist "%USERPROFILE%\.local\bin\uv.exe" set "UV=%USERPROFILE%\.local\bin\uv.exe"
if defined UV exit /b 0
echo uv not found; run setup.bat first. 1>&2
exit /b 1

:make_stamp
rem %DATE%/%TIME% are locale dependent (zh-CN includes a weekday), so prefer
rem the venv interpreter. Run it from its own directory to avoid FOR /F
rem quoting issues, and use isoformat() so the Python snippet needs no quotes.
set "STAMP="
pushd "%PROJECT_ROOT%\.venv\Scripts"
if errorlevel 1 goto :stamp_fallback
for /f "delims=" %%I in ('python.exe -c "import datetime;print(datetime.datetime.now().isoformat())"') do set "STAMP=%%I"
popd
if not defined STAMP goto :stamp_fallback
set "STAMP=%STAMP:T=-%"
set "STAMP=%STAMP::=%"
set "STAMP=%STAMP:.=-%"
exit /b 0

:stamp_fallback
set "STAMP=%DATE%_%TIME%"
set "STAMP=%STAMP:/=-%"
set "STAMP=%STAMP::=-%"
set "STAMP=%STAMP:.=-%"
set "STAMP=%STAMP: =-%"
exit /b 0

:report_failed
echo Failed to create report directory: %REPORT_PATH% 1>&2
exit /b 1

:uv_failed
echo Prerequisite step failed with exit code %ERRORLEVEL%. 1>&2
exit /b 1
