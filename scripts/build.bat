@echo off
rem Build v4.3.7 (strip symbols)
setlocal
cd /d "%~dp0.."
set GOPROXY=https://goproxy.cn,direct
set GOTOOLCHAIN=local
go build -ldflags "-s -w" -o bin\web2_v4.3.7.exe .\cmd\web
if %errorlevel%==0 (
  echo Build OK: bin\web2_v4.3.7.exe
) else (
  echo Build FAILED
)
endlocal


