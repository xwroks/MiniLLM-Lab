@echo off
setlocal EnableExtensions

rem Full local quality gate: lint, Python/chart tests, doc audits and site build.
rem Covers the same Python/docs/chart-runtime checks as CI; the console build is
rem covered by scripts/release.py and CI's separate console job, not here.

for %%I in ("%~dp0..") do set "PROJECT_ROOT=%%~fI"
cd /d "%PROJECT_ROOT%"

if not exist "%PROJECT_ROOT%\.venv\Scripts\python.exe" (
    echo [FAIL] virtualenv missing. Run: uv sync
    exit /b 1
)

set "STEP=1"
set "TOTAL=12"
set "SNAPSHOT=%TEMP%\minillm-lab-worktree-%RANDOM%.txt"

echo [STEP %STEP%/%TOTAL%] snapshot worktree state
uv run python scripts\worktree_snapshot.py snapshot "%SNAPSHOT%"
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] ruff check
uv run ruff check .
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] ruff format check
uv run ruff format --check .
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] pytest and chart runtime tests
set "PYTEST_PARALLEL="
for /f "delims=" %%I in ('uv run python scripts\pytest_workers.py') do set "PYTEST_PARALLEL=%%I"
uv run pytest -q %PYTEST_PARALLEL% %LLM_LAB_PYTEST_ARGS%
if errorlevel 1 exit /b 1
where node >nul 2>&1
if errorlevel 1 (
    echo [SKIP] node not found - chart runtime unit tests not run
) else (
    node --test "docs\v2\charts\tests\*.test.mjs"
    if errorlevel 1 exit /b 1
)
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] docs link and anchor audit
uv run python scripts\audit\check_links.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] docs command audit
uv run python scripts\audit\check_commands.py
if errorlevel 1 exit /b 1
uv run python scripts\audit\check_names.py
if errorlevel 1 exit /b 1
uv run python scripts\audit\check_figures.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] verify HISTORY anchors from git tags
uv run python docs\v2\sync_history.py --check
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] regenerate exercise table and module map
uv run python scripts\generate_exercises.py
if errorlevel 1 exit /b 1
uv run python scripts\generate_module_map.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] rebuild tutorial site (chart data first)
uv run python scripts\export_chart_data.py
if errorlevel 1 exit /b 1
uv run python docs\v2\build.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] rebuild build tutorial site
uv run python docs\build\build.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] verify committed site matches sources
uv run pytest -q tests\test_v2_tutorial.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] verify worktree is unchanged by the checks
uv run python scripts\worktree_snapshot.py verify "%SNAPSHOT%"
if errorlevel 1 exit /b 1
del /q "%SNAPSHOT%" >nul 2>&1

echo.
echo [PASS] all checks passed
exit /b 0
