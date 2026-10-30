@echo off
setlocal
uv run python "%~dp0release.py" %*
exit /b %errorlevel%
