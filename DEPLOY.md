# AI股灵部署文档（入口）

当前版本 **v4.3.1**。本文件为历史入口，完整、最新的部署说明见：

- [docs/DEPLOY.md](docs/DEPLOY.md)
- [docs/V4.3.1_FULL_REMEDIATION_REPORT.md](docs/V4.3.1_FULL_REMEDIATION_REPORT.md)

要点：

- 运行：`scripts\start.bat`，默认监听 `http://127.0.0.1:8899`
- 主程序：`bin\web2_v4.3.1.exe`
- HTTPS：设置 `AIGULING_TLS_CERT` 与 `AIGULING_TLS_KEY` 后启动
- 管理员初始口令：首次启动写入 `data\INITIAL_ADMIN_PASSWORD.txt`，不再使用 `admin123`
- 停止：`scripts\stop.bat`；重启：`scripts\restart.bat`
