@echo off
setlocal EnableExtensions
set "HERE=%~dp0"

rem Build the console frontend, refresh the packaged static assets, build a
rem wheel and run the release checks. Pure batch: no external shell required.

for %%I in ("%HERE%..") do set "PROJECT_ROOT=%%~fI"
set "CONSOLE_ROOT=%PROJECT_ROOT%\console"
set "DIST_ROOT=%CONSOLE_ROOT%\dist"
set "STATIC_ROOT=%PROJECT_ROOT%\llm_lab\console\static"

if not exist "%PROJECT_ROOT%\pyproject.toml" goto :no_project
cd /d "%PROJECT_ROOT%"
set "PYTHONIOENCODING=utf-8"
if not defined LLM_LAB_SKIP_CHCP chcp 65001 >nul 2>&1

pushd "%CONSOLE_ROOT%"
if errorlevel 1 goto :no_console
call npm run test:run
if errorlevel 1 goto :frontend_failed
call npm run typecheck
if errorlevel 1 goto :frontend_failed
call npm run build
if errorlevel 1 goto :frontend_failed
popd

if not exist "%DIST_ROOT%\index.html" goto :no_index

if exist "%STATIC_ROOT%" rmdir /s /q "%STATIC_ROOT%"
mkdir "%STATIC_ROOT%" 2>nul
xcopy /e /i /y /q "%DIST_ROOT%\*" "%STATIC_ROOT%\" >nul
if errorlevel 1 goto :copy_failed

set "STAMP="
call :make_stamp
set "WHEEL_ROOT=%PROJECT_ROOT%\dist\console-%STAMP%"
if not exist "%WHEEL_ROOT%" mkdir "%WHEEL_ROOT%"
set "UV_CACHE_DIR=%TEMP%\LLM-Lab-uv-build-cache"

call uv build --wheel --out-dir "%WHEEL_ROOT%"
if errorlevel 1 goto :wheel_failed

"%PROJECT_ROOT%\.venv\Scripts\python.exe" -m pytest tests\console\test_distribution.py tests\console\test_idle_resources.py -q
if errorlevel 1 goto :tests_failed

call :clean_generated "%PROJECT_ROOT%\build"
if errorlevel 1 exit /b 1
call :clean_generated "%PROJECT_ROOT%\llm_lab.egg-info"
if errorlevel 1 exit /b 1

echo Console build completed. Wheel: %WHEEL_ROOT%
exit /b 0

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

:clean_generated
rem Only ever delete the two whitelisted generated paths.
if /i "%~1"=="%PROJECT_ROOT%\build" goto :clean_do
if /i "%~1"=="%PROJECT_ROOT%\llm_lab.egg-info" goto :clean_do
echo Refusing to clean a path outside the whitelist: %~1 1>&2
exit /b 1
:clean_do
if exist "%~1" rmdir /s /q "%~1"
exit /b 0

:no_project
echo pyproject.toml not found. 1>&2
exit /b 1

:no_console
echo console directory not found. 1>&2
exit /b 1

:frontend_failed
popd
echo Frontend tests/typecheck/build failed. 1>&2
exit /b 1

:no_index
echo Frontend build is missing index.html. 1>&2
exit /b 1

:copy_failed
echo Failed to refresh llm_lab\console\static. 1>&2
exit /b 1

:wheel_failed
echo Wheel build failed with exit code %ERRORLEVEL%. 1>&2
exit /b 1

:tests_failed
echo Release checks failed with exit code %ERRORLEVEL%. 1>&2
exit /b 1
