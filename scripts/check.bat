@echo off
setlocal EnableExtensions

rem Full local quality gate: lint, Python/chart tests, doc audits and site build.
rem Covers the same Python/docs/chart-runtime checks as CI; the console build is
rem covered by scripts/release.py and CI's separate console job, not here.

for %%I in ("%~dp0..") do set "PROJECT_ROOT=%%~fI"
rem cd /d cannot enter a UNC path; pushd maps it to a temporary drive instead.
if "%PROJECT_ROOT:~0,2%"=="\\" (
    pushd "%PROJECT_ROOT%" >nul 2>&1
) else (
    cd /d "%PROJECT_ROOT%"
)
if errorlevel 1 (
    echo [FAIL] cannot enter "%PROJECT_ROOT%"; map a UNC share to a drive letter 1>&2
    exit /b 1
)
set "PYTHONIOENCODING=utf-8"
if not defined LLM_LAB_SKIP_CHCP chcp 65001 >nul 2>&1

call :resolve_uv
if errorlevel 1 exit /b 1
rem .exe 直接调用，避免 call 对 LLM_LAB_PYTEST_ARGS 做第二次百分号展开；
rem .cmd/.bat 形式的 uv 包装器才需要 call 才能返回。
set "UV_CALL=call"
if /i "%UV:~-4%"==".exe" set "UV_CALL="
rem 子进程（pytest 里的 test_distribution 等）会直接调用裸 `uv`。
for %%I in ("%UV%") do set "UV_DIR=%%~dpI"
set "PATH=%UV_DIR%;%PATH%"

if not exist "%PROJECT_ROOT%\.venv\Scripts\python.exe" (
    echo [FAIL] virtualenv missing. Run: uv sync
    exit /b 1
)

set "STEP=1"
set "TOTAL=16"
set "SNAPSHOT=%TEMP%\minillm-lab-worktree-%RANDOM%.txt"

echo [STEP %STEP%/%TOTAL%] snapshot worktree state
%UV_CALL% "%UV%" run python scripts\worktree_snapshot.py snapshot "%SNAPSHOT%"
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] ruff check
%UV_CALL% "%UV%" run ruff check .
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] ruff format check
%UV_CALL% "%UV%" run ruff format --check .
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] pytest
set "PYTEST_PARALLEL="
rem 不要把这行塞进 FOR /F：uv 路径可能含 ")"（如 Program Files (x86)），
rem cmd 会提前结束 in(...) 子句并报语法错误。先落盘再 set /p 读取。
set "WORKERS_FILE=%TEMP%\minillm-lab-pytest-workers-%RANDOM%.txt"
%UV_CALL% "%UV%" run python scripts\pytest_workers.py > "%WORKERS_FILE%"
if errorlevel 1 (
    del /q "%WORKERS_FILE%" >nul 2>&1
    exit /b 1
)
set /p PYTEST_PARALLEL=<"%WORKERS_FILE%"
del /q "%WORKERS_FILE%" >nul 2>&1
%UV_CALL% "%UV%" run pytest -q %PYTEST_PARALLEL% %LLM_LAB_PYTEST_ARGS%
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] chart runtime JS tests
where node >nul 2>&1
if errorlevel 1 goto :no_node
set "NODE_MAJOR="
for /f "delims=" %%I in ('node -p "process.versions.node.split('.')[0]" 2^>nul') do set "NODE_MAJOR=%%I"
if not defined NODE_MAJOR set "NODE_MAJOR=0"
if %NODE_MAJOR% GEQ 22 goto :run_node_tests
echo [SKIP] Node %NODE_MAJOR% is older than 22 - install Node 22+ to run chart runtime tests
goto :node_done

:no_node
echo [SKIP] node not found - chart runtime unit tests not run
goto :node_done

:run_node_tests
node --test "docs\v2\charts\tests\*.test.mjs"
if errorlevel 1 exit /b 1
node --test "docs\v2\en\charts\tests\*.test.mjs"
if errorlevel 1 exit /b 1

:node_done
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] docs link and anchor audit
%UV_CALL% "%UV%" run python scripts\audit\check_links.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] docs command audit
%UV_CALL% "%UV%" run python scripts\audit\check_commands.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] docs name and figure audit
%UV_CALL% "%UV%" run python scripts\audit\check_names.py
if errorlevel 1 exit /b 1
%UV_CALL% "%UV%" run python scripts\audit\check_figures.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] readability, diagram font and visual coverage audits
%UV_CALL% "%UV%" run python scripts\audit\check_readability.py --check
if errorlevel 1 exit /b 1
%UV_CALL% "%UV%" run python scripts\audit\check_visual_coverage.py --check
if errorlevel 1 exit /b 1
%UV_CALL% "%UV%" run python scripts\audit\check_diagram_fonts.py --check
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] formula, learning-card and terminology audits
%UV_CALL% "%UV%" run python scripts\audit\check_formula_scaffolding.py
if errorlevel 1 exit /b 1
%UV_CALL% "%UV%" run python scripts\audit\check_learning_cards.py
if errorlevel 1 exit /b 1
%UV_CALL% "%UV%" run python scripts\audit\check_terminology.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] verify HISTORY anchors from git tags
%UV_CALL% "%UV%" run python docs\v2\sync_history.py --check
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] regenerate exercise table and module map
%UV_CALL% "%UV%" run python scripts\generate_exercises.py
if errorlevel 1 exit /b 1
%UV_CALL% "%UV%" run python scripts\generate_module_map.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] export chart data
%UV_CALL% "%UV%" run python scripts\export_chart_data.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] rebuild tutorial site
%UV_CALL% "%UV%" run python docs\v2\build.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] rebuild build tutorial site
%UV_CALL% "%UV%" run python docs\build\build.py
if errorlevel 1 exit /b 1
set /a STEP+=1

echo [STEP %STEP%/%TOTAL%] verify committed site matches sources and worktree is unchanged
%UV_CALL% "%UV%" run pytest -q tests\test_v2_tutorial.py
if errorlevel 1 exit /b 1
%UV_CALL% "%UV%" run python scripts\worktree_snapshot.py verify "%SNAPSHOT%"
if errorlevel 1 exit /b 1
del /q "%SNAPSHOT%" >nul 2>&1
if "%PROJECT_ROOT:~0,2%"=="\\" popd >nul 2>&1

echo.
echo [PASS] all checks passed
exit /b 0

:resolve_uv
set "UV="
if defined LLM_LAB_UV if exist "%LLM_LAB_UV%" set "UV=%LLM_LAB_UV%"
if defined UV exit /b 0
for /f "delims=" %%I in ('where uv 2^>nul') do if not defined UV set "UV=%%I"
if defined UV exit /b 0
if exist "%USERPROFILE%\.local\bin\uv.exe" set "UV=%USERPROFILE%\.local\bin\uv.exe"
if defined UV exit /b 0
echo [FAIL] uv not found. Install it from https://astral.sh/uv and re-run. 1>&2
exit /b 1
