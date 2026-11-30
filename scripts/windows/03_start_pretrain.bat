@echo off
setlocal EnableExtensions
set "HERE=%~dp0"
set "SCRIPT_NAME=%~nx0"

set "PROFILE=auto"
set "RESUME=0"
set "CONFIG="
set "OUTPUTDIR="

:parse
if "%~1"=="" goto :run
if /i "%~1"=="-Profile" set "PROFILE=%~2" & shift & shift & goto :parse
if /i "%~1"=="-Resume" set "RESUME=1" & shift & goto :parse
if /i "%~1"=="-Config" set "CONFIG=%~2" & shift & shift & goto :parse
if /i "%~1"=="-OutputDir" set "OUTPUTDIR=%~2" & shift & shift & goto :parse
echo Unknown argument: %~1 1>&2
echo Usage: %SCRIPT_NAME% [-Profile auto^|minimal^|balanced^|throughput] [-Resume] [-Config path] [-OutputDir path] 1>&2
exit /b 2

:run
call "%HERE%_common.bat" init
if errorlevel 1 exit /b 1
call "%HERE%_common.bat" start-stage pretrain "%PROFILE%" %RESUME% "%CONFIG%" "%OUTPUTDIR%"
exit /b %ERRORLEVEL%
