@echo off
setlocal EnableExtensions
set "HERE=%~dp0"
set "SCRIPT_NAME=%~nx0"

set "PORT=0"
set "NOOPEN=0"

:parse
if "%~1"=="" goto :run
if /i "%~1"=="-Port" set "PORT=%~2" & shift & shift & goto :parse
if /i "%~1"=="-NoOpen" set "NOOPEN=1" & shift & goto :parse
echo Unknown argument: %~1 1>&2
echo Usage: %SCRIPT_NAME% [-Port 8765] [-NoOpen] 1>&2
exit /b 2

:run
call "%HERE%_common.bat" init
if errorlevel 1 exit /b 1

call "%LLMLAB_EXE%" doctor
if errorlevel 1 exit /b 1

set "CONSOLE_ARGS=--host 127.0.0.1 --port %PORT%"
if "%NOOPEN%"=="1" set "CONSOLE_ARGS=%CONSOLE_ARGS% --no-open"
call "%LLMLAB_EXE%" console %CONSOLE_ARGS%
exit /b %ERRORLEVEL%
