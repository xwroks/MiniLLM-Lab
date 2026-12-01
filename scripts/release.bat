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
rem release.py 内部仍以裸 `uv` 调子进程；让回退解析到的目录也进入 PATH。
for %%I in ("%UV%") do set "UV_DIR=%%~dpI"
set "PATH=%UV_DIR%;%PATH%"
rem 这里不能用 call：call 会对 %* 做第二次百分号展开，把
rem `--note "提升 30%"` 之类的内容改坏。脚本随后立即退出，直接调用即可。
"%UV%" run python "%~dp0release.py" %*
exit /b %errorlevel%
