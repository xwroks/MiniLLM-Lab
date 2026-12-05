$ErrorActionPreference = "SilentlyContinue"
Write-Host "正在停止 AI股灵 服务..." -ForegroundColor Yellow
Stop-Process -Name web -Force
Start-Sleep -Seconds 1
if (Get-Process web -ErrorAction SilentlyContinue) {
    Write-Host "[失败] 停止失败" -ForegroundColor Red
} else {
    Write-Host "[成功] 服务已停止" -ForegroundColor Green
}
