@echo off
setlocal EnableExtensions
set "UV="
if defined LLM_LAB_UV if exist "%LLM_LAB_UV%" set "UV=%LLM_LAB_UV%"
if not defined UV for /f "delims=" %%I in ('where uv 2^>nul') do if not defined UV set "UV=%%I"
if not defined UV if exist "%USERPROFILE%\.local\bin\uv.exe" set "UV=%USERPROFILE%\.local\bin\uv.exe"
if not defined UV (
    echo uv not found. Install it from https://astral.sh/uv and re-run. 1>&2
    exit /b 1
)
call "%UV%" run python "%~dp0release.py" %*
exit /b %errorlevel%
