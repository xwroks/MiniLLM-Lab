@echo off
rem Build v7.36.3 (strip symbols; min font 11px gate; MySQL storage)
setlocal
cd /d "%~dp0.."
set GOPROXY=https://goproxy.cn,direct
set GOTOOLCHAIN=local
go test ./pkg/charter -p 1 -run TestObjectiveImmutable -count=1
if errorlevel 1 (
  echo CHARTER CHECK FAILED
  endlocal
  exit /b 1
)

go test ./cmd/web -p 1 -run "TestUIPages|TestAllPagesUseReadableFontSize|TestAPIHandlerForCasesAreRegistered|TestAPINoDoubleDispatch|TestParseSinaFlow" -count=1 -timeout 60s
if errorlevel 1 (
  echo UI STYLE CHECK FAILED
  endlocal
  exit /b 1
)

go build -p 1 -ldflags "-s -w" -o bin\web2_v7.36.3.exe .\cmd\web
if %errorlevel%==0 (
  echo Build OK: bin\web2_v7.36.3.exe
) else (
  echo Build FAILED
)
endlocal
