# AI股灵部署文档（入口）

当前版本 **v4.5.0**。本文件为历史入口，完整、最新的部署说明见：

- [docs/DEPLOY.md](docs/DEPLOY.md)
- [docs/V4.4.0_ADMIN_USER_MANAGEMENT_REPORT.md](docs/V4.4.0_ADMIN_USER_MANAGEMENT_REPORT.md)
- [docs/V4.4.1_ADMIN_REFRESH_STATE_REPORT.md](docs/V4.4.1_ADMIN_REFRESH_STATE_REPORT.md)
- [docs/V4.4.2_ADMIN_MEMBER_ISOLATION_REPORT.md](docs/V4.4.2_ADMIN_MEMBER_ISOLATION_REPORT.md)
- [docs/V4.4.3_PLAYER_PORT_8800_REPORT.md](docs/V4.4.3_PLAYER_PORT_8800_REPORT.md)
- [docs/V4.5.0_ADMIN_OPS_PLAN.md](docs/V4.5.0_ADMIN_OPS_PLAN.md)
- [docs/V4.5.0_ADMIN_OPS_REPORT.md](docs/V4.5.0_ADMIN_OPS_REPORT.md)

要点：

- 运行：`scripts\start.bat`
- 玩家端：`http://127.0.0.1:8800`
- 管理端：`http://127.0.0.1:8900/admin`
- 主程序：`bin\web2_v4.5.0.exe`
- 端口：`AIGULING_PORT`（玩家，默认 8800）、`AIGULING_ADMIN_PORT`（管理，默认 8900）
- HTTPS：设置 `AIGULING_TLS_CERT` 与 `AIGULING_TLS_KEY` 后启动
- 管理员初始口令：首次启动写入 `data\INITIAL_ADMIN_PASSWORD.txt`，不再使用 `admin123`
- 登录保护：同一账号失败 5 次后锁定 15 分钟，不区分来源 IP
- 停止：`scripts\stop.bat`；重启：`scripts\restart.bat`
