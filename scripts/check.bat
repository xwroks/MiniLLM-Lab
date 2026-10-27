@echo off
setlocal EnableExtensions

rem Full local quality gate: lint, tests, doc audits and site build.
rem Mirrors .github/workflows/ci.yml so the same checks run before pushing.

for %%I in ("%~dp0..") do set "PROJECT_ROOT=%%~fI"
cd /d "%PROJECT_ROOT%"

if not exist "%PROJECT_ROOT%\.venv\Scripts\python.exe" (
    echo [FAIL] virtualenv missing. Run: uv sync
    exit /b 1
)

set "STEP=1"

echo [STEP %STEP%/8] ruff check
uv run ruff check .
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/8] ruff format check
uv run ruff format --check .
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/8] pytest
uv run pytest -q
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/8] docs link and anchor audit
uv run python scripts\audit\check_links.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/8] docs command audit
uv run python scripts\audit\check_commands.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/8] regenerate exercise table from labs
uv run python scripts\generate_exercises.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/8] rebuild tutorial site
uv run python docs\v1\build.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/8] verify committed site matches sources
uv run pytest -q tests\test_v1_tutorial.py
if errorlevel 1 exit /b 1

echo.
echo [PASS] all checks passed
exit /b 0
