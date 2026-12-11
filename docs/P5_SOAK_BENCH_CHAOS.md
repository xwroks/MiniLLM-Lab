# P5 · 浸泡 / 压测 / 混沌 工具说明

版本：v6.6.1（2026-12-11）
工具目录：`scripts/`（Python 3，仅用标准库；不接管浏览器、不截屏、不写生产库）

## 1. 工具一览

| 工具 | 作用 | 是否改动服务状态 |
|---|---|---|
| `scripts/soak.py` | 长时间稳定性浸泡：周期采样 + 不变量校验 | 否（只读 + 预览） |
| `scripts/bench_orders.py` | 订单链路压测：延迟分位、吞吐、错误率 | 否（只压预览与只读接口） |
| `scripts/chaos.py` | 混沌与安全：鉴权、越权、非法参数、并发、DB 锁、杀进程 | 默认否；破坏性场景需显式开关 |
| `scripts/p5_common.py` | 公共库：HTTP、临时账号、进程内存、统计、报告 | — |
| `scripts/gen_admin_bench.py` | 管理端查询基准库生成（独立 `data/admin_bench.db`） | 否 |

报告输出目录：`reports/`（`soak_*.jsonl/json/md`、`bench_*.json/md`、`chaos_*.json/md`）。

## 2. 浸泡（soak）

```bash
# 24 小时正式浸泡
python scripts/soak.py --minutes 1440 --interval 60 --admin-pass <管理员口令>

# 5 分钟快速验证
python scripts/soak.py --minutes 5 --interval 15 --admin-pass <管理员口令>
```

每次采样：
- `GET /api/health`、`GET /api/data`、`GET /api/risk/portfolio`、`POST /api/orders/preview`、`GET /api/orders`
- 管理端 `GET /api/admin/ops/market`（提供管理员口令时）
- 进程 PID、工作集内存（ctypes 读取，不依赖 psutil）、数据库文件大小

不变量（任一违反即 FAIL）：
1. 现金、持仓股数、持仓市值非负
2. `total_assets == cash + Σ持仓市值`（容差 1 元）
3. 风控快照权益与账户一致、回撤非负
4. **预览不产生订单**（订单数不得增长）
5. 无 5xx、无连接中断、服务进程存在

结论：`PASS` = 错误 0 且不变量违反 0。

## 3. 压测（bench）

```bash
# 1 万请求（对应"1 万订单/日"量级），并发 20
python scripts/bench_orders.py --requests 10000 --concurrency 20

# 自定义阈值
python scripts/bench_orders.py --requests 2000 --concurrency 10 --p99 200 --max-error 0.01
```

- 混合比例：70% 条件单预览、15% 订单列表、15% 组合风控快照
- 每个线程独立会话（独立 Cookie），启动时全部登录同一临时账号
- 验收口径：**P99 ≤ 200ms、错误率 ≤ 1%、新增订单 = 0**

> 注意：未登录会话访问 POST 接口时，服务端在未读 body 的情况下直接返回 401 并断开连接，客户端会看到 `WinError 10053/10054`。压测必须先登录所有会话，否则错误率失真。

## 4. 混沌（chaos）

```bash
# 默认安全子集
python scripts/chaos.py

# 开启破坏性场景
python scripts/chaos.py --allow-place   # 交易时段内真实下单验证幂等
python scripts/chaos.py --allow-dblock  # 持有数据库写锁 3 秒
python scripts/chaos.py --allow-kill    # 杀进程并验证恢复
```

| 场景 | 内容 | 通过标准 |
|---|---|---|
| S1 | 未登录访问受保护接口 | 全部 401/403 |
| S2 | 玩家令牌访问管理端 | 全部 401/403 |
| S3 | 15 组非法参数洪泛 | 全部被结构化拒绝，无 5xx |
| S4 | 越权读取他人订单 | 无订单泄漏 |
| S5 | 幂等/重复请求 | 重复预览无副作用；开启 `--allow-place` 且在交易时段时，相同 `idempotency_key` 返回同一订单 |
| S6 | 无效行情代码 | 无效代码被拒绝；等价写法（裸代码、带空格）正常规范化 |
| S7 | 12 线程并发预览 + 账户读 | 无 5xx、无负现金 |
| S8 | 数据库写锁竞争（`BEGIN IMMEDIATE` 3 秒） | 允许 503 降级，不允许连接中断；释放后完全恢复 |
| S9 | 杀进程与恢复 | 守护进程或 `start.bat` 拉起后 `/api/health` 恢复 200 |

> 说明：服务自身持有 SQLite 长连接，外部**无法**取得 EXCLUSIVE 锁，因此 S8 用 `BEGIN IMMEDIATE`（阻塞其他写入者）模拟写锁竞争。

## 5. 已知观察与建议

1. **DB 忙时资格解析返回 503**：`authGuard` 中 `elig.Resolve` 遇到 `SQLITE_BUSY` 会返回 503（`eligibility_unavailable`）。`busy_timeout=5000` 已设置；建议后续为该路径增加一次重试。
2. **未认证 POST 断连**：401 路径未读请求体，服务端直接关闭连接；功能正确，但客户端会看到连接中止。
3. **S8 无法模拟 EXCLUSIVE 锁**：如需更彻底的锁测试，应在服务内提供故障注入开关（长期项）。
4. **熔断恢复无人工确认锁**：回撤熔断按实时权益自动解除，与 P5 验收口径"恢复需人工确认"仍有差距（见 `docs/RISK_POLICY.md` §6）。

## 6. 常态化建议

- 每次版本发布后跑：`bench_orders.py --requests 2000` + `chaos.py`（安全子集）。
- 每周一次：`soak.py --minutes 1440`（24h），报告归档到 `reports/`。
- 交易时段内可加跑 `chaos.py --allow-place` 验证真实下单幂等。
