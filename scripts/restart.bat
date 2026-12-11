@echo off
call "%~dp0..\restart.bat" %*
exit /b %errorlevel%
