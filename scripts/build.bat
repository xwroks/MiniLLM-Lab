@echo off
rem Build v4.10.0 (strip symbols)
setlocal
cd /d "%~dp0.."
set GOPROXY=https://goproxy.cn,direct
set GOTOOLCHAIN=local
go test ./cmd/web -run TestUIPages -count=1 -timeout 60s
if errorlevel 1 (
  echo UI STYLE CHECK FAILED
  endlocal
  exit /b 1
)

go build -p 1 -ldflags "-s -w" -o bin\web2_v4.13.0.exe .\cmd\web
if %errorlevel%==0 (
  echo Build OK: bin\web2_v4.13.0.exe
) else (
  echo Build FAILED
)
endlocal




