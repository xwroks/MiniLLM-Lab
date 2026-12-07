@echo off
powershell -NoProfile -Command "$ids=@(); foreach($port in 8899,8900){ $ids += Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue | Select-Object -ExpandProperty OwningProcess }; $ids=$ids | Sort-Object -Unique; foreach($id in $ids){ Stop-Process -Id $id -Force -ErrorAction SilentlyContinue }; Write-Host 'stopped'"
