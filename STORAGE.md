# AI股灵 存储架构与数据迁移方案（STORAGE.md）

版本：v1.3.0 ｜ 更新日期：2026-10-15
适用范围：web（操作面板）/ play（终端）/ evolve（进化闭环）三个入口共享同一套数据。

---

## 1. 当前架构：SQLite 统一存储

### 1.1 设计目标

- **单一数据源**：账户、持仓、交易历史、账本快照全部落在 SQLite，替代早期分散的 3 个 JSON 文件。
- **可替换接口**：上层只依赖 `pkg/store.Store` 接口，不依赖任何文件或驱动细节；日后换 MySQL / PostgreSQL 只替换实现，不改调用方。
- **保留迁移路径**：旧 JSON 数据在首次启动时自动导入 SQLite，原文件自动备份，不丢历史。

### 1.2 分层

```
cmd/web / cmd/play / cmd/evolve      （入口，只做装配）
        │
        ▼
pkg/loop.Loop                        （业务逻辑：决策→撮合→复盘→简报）
        │ 调用 Store 接口
        ▼
pkg/store.Store 接口                  （10 个方法，见 §1.3）
        │
        ├── SQLiteStore（当前实现，modernc.org/sqlite 纯 Go 驱动，无 CGO）
        └── （预留）MySQLStore / PGStore（后续重构）
```

### 1.3 Store 接口

| 方法 | 职责 | 对应表 |
|---|---|---|
| `LoadAccount() (*model.Account, error)` | 加载账户（含持仓），无记录时初始化空账户 | accounts + positions |
| `SaveAccount(acct) error` | 全量保存账户与持仓（事务：账户 upsert + 持仓全量重插） | accounts + positions |
| `RecordDay(acct, trades) error` | 记录/覆盖当日资产快照，自动算日盈亏 | ledger |
| `RecentDays(n) []model.LedgerDay` | 最近 n 天账本（时间正序） | ledger |
| `AppendTrades(trades) error` | 追加交易历史 | trades |
| `LoadTrades() ([]model.Trade, error)` | 加载全部交易（上限 5000 条，正序） | trades |
| `ClearTrades() error` | 清空交易历史 | trades |
| `Reset() error` | 清空账户/持仓/交易/账本四表 | 全部 |
| `Close() error` | 关闭连接 | — |

### 1.4 表结构（schema v1）

```sql
-- 账户（单行，id 恒为 1）
CREATE TABLE accounts (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    cash REAL NOT NULL DEFAULT 0,            -- 现金
    total_cost REAL NOT NULL DEFAULT 0,      -- 持仓总成本
    invested_capital REAL NOT NULL DEFAULT 0,-- 累计注资（上限 100 万）
    created_at TEXT NOT NULL,                -- RFC3339
    updated_at TEXT NOT NULL
);

-- 持仓（code 唯一，全量重插策略）
CREATE TABLE positions (
    code TEXT PRIMARY KEY,                   -- 带前缀：sh600519
    name TEXT NOT NULL,
    shares INTEGER NOT NULL,
    avg_cost REAL NOT NULL,
    buy_date TEXT NOT NULL
);

-- 交易历史（自增）
CREATE TABLE trades (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL, name TEXT NOT NULL,
    side TEXT NOT NULL,                      -- buy / sell
    shares INTEGER NOT NULL, price REAL NOT NULL,
    amount REAL NOT NULL,                    -- 成交金额
    commission REAL NOT NULL,                -- 佣金
    stamp_tax REAL NOT NULL,                 -- 印花税
    reason TEXT NOT NULL,                    -- 决策理由
    time TEXT NOT NULL                       -- RFC3339
);

-- 账本（date 唯一，当日覆盖）
CREATE TABLE ledger (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date TEXT NOT NULL UNIQUE,               -- YYYY-MM-DD
    total_assets REAL NOT NULL,              -- 总资产
    cash REAL NOT NULL,
    positions INTEGER NOT NULL,              -- 持仓只数
    day_profit REAL NOT NULL,                -- 日盈亏（对上一日）
    day_profit_pct REAL NOT NULL,            -- 日盈亏率
    trades_json TEXT NOT NULL DEFAULT '[]'   -- 当日成交明细（JSON 数组）
);
```

### 1.5 运行参数

- 数据库文件：`data/aiguling.db`（相对各入口的工作目录）。
- 驱动：`modernc.org/sqlite`（纯 Go，Windows 无需 CGO，已内置在三个 exe 中，体积约 +6MB）。
- PRAGMA：`journal_mode=WAL`、`synchronous=NORMAL`、`busy_timeout=5000`，读多写少下吞吐与稳定性兼顾。
- 并发：`SQLiteStore` 内部互斥串行化写；上层 `Loop` / `app` 另有互斥，双保险。
- 金额精度：Go `float64` ↔ SQLite `REAL`（与 JSON 时代口径一致；如需账务级精度，见 §3.3）。

---

## 2. JSON → SQLite 一次性迁移

### 2.1 触发与幂等

三个入口启动时都会调用：

```go
st, _ := store.OpenSQLite("data/aiguling.db")
store.MigrateJSONToSQLite(st, "data")   // 幂等，可重复调用
acct, _ := st.LoadAccount()
```

`MigrateJSONToSQLite` 规则：

| 源文件 | 迁移条件 | 成功后的处理 |
|---|---|---|
| `data/account.json` | SQLite 账户为空 且 JSON 中有资产/持仓 | 写入 accounts + positions，源文件改名 `account.json.migrated.bak` |
| `data/ledger.json` | SQLite 账本为空 且 JSON 有天数 | 逐日写入 ledger，源文件改名 `ledger.json.migrated.bak` |
| `data/trades.json` | SQLite 交易为空 且 JSON 有条目 | 写入 trades，源文件改名 `trades.json.migrated.bak` |

- 只导入"SQLite 侧为空"的数据，避免重复；已导入的文件重命名备份，防止二次消费。
- 新装用户（无 JSON 文件）直接跳过，全程无感。
- 迁移日志输出到各入口 stdout（web 由 `start.bat` 重定向到 `web.log`）。

### 2.2 手工回滚

若迁移后发现数据异常，可用备份文件还原并重建数据库：

```powershell
# 停服
Stop-Process -Name web -Force
# 还原（示例）
Rename-Item data\account.json.migrated.bak data\account.json
Remove-Item data\aiguling.db
# 重启 start.bat，再次触发迁移
```

---

## 3. 后续重构方案（SQLite → 服务器型数据库）

### 3.1 演进目标

SQLite 满足单机单用户场景；当需要多端并发、远程访问、更严格账务精度或对接自有后端时，迁移到 **MySQL 8 / PostgreSQL 15+**。业务代码**零改动**即可换库（仅替换 `OpenSQLite` 为对应实现）。

### 3.2 实施步骤

| 阶段 | 内容 | 验收 |
|---|---|---|
| P0 接口对齐 | `pkg/store` 新增 `OpenMySQL(dsn)` / `OpenPG(dsn)`，实现同一 `Store` 接口；表结构按 §3.3 建表 | `go test` 全部通过；web/play/evolve 三入口可装配新实现 |
| P1 数据迁移 | 提供 `cmd/db-migrate`：`sqlite→mysql` / `sqlite→pg` 全量搬运（含 WAL 检查点：`PRAGMA wal_checkpoint(TRUNCATE)` 后读取） | 迁移后对账：账户现金、持仓数、交易笔数、账本天数与原库一致 |
| P2 切换 | `config.json` 增加 `storage.type=sqlite|mysql|pg` + `storage.dsn`，启动按类型装配；类型缺省保持 sqlite | 老用户无感知升级 |
| P3 运维 | 定时备份、索引优化、慢查询日志；可选迁移为双写过渡（新库为主、旧库兜底） | 备份恢复演练通过 |

### 3.3 表结构调整要点

| SQLite 现状 | 服务器型数据库建议 | 原因 |
|---|---|---|
| `REAL` 存金额 | `DECIMAL(18,4)` | 避免浮点误差，账务可对账 |
| `trades_json` 存成交 | 拆 `ledger_trades` 子表（ledger_id 外键）或保持 JSON（PG 可用 JSONB） | 提高明细查询能力 |
| 无索引 | trades 加 `(code, time)`、`(side)`；ledger 加 `(date)`（唯一已建） | 历史查询提速 |
| `time TEXT` | `DATETIME(3)` / `TIMESTAMPTZ` | 时间比较与时区处理规范 |
| 单进程互斥 | 连接池 + 事务隔离（默认 READ COMMITTED） | 多客户端并发 |

### 3.4 迁移工具设计（P1）

`cmd/db-migrate` 命令：

```powershell
bin\db-migrate.exe -from sqlite -to mysql -dsn "user:pass@tcp(127.0.0.1:3306)/aiguling?charset=utf8mb4"
```

执行顺序：
1. `PRAGMA wal_checkpoint(TRUNCATE)` 落盘 SQLite 未提交 WAL。
2. 按表顺序迁移：accounts → positions → trades → ledger（保留自增 id 与 date 唯一约束）。
3. 迁移后输出三组核对数：`账户(现金/投入)`、`持仓(只数)`、`交易(笔数)+账本(天数)`。
4. 支持 `--dry-run` 只读预检。

### 3.5 长期演进（可选）

- **双写过渡**：切换前一段时间内业务同时写 SQLite 与 MySQL，读 MySQL；观察一致后再切只读 MySQL，最后下线 SQLite。
- **历史归档**：账本/trades 超过 N 年后可归档到冷存储（保留 date 分片）。
- **审计字段**：accounts/positions 增加 `version` 乐观锁，防并发覆盖（多端场景必需）。

---

## 4. 已知限制与约定

- T+1、涨跌停、手续费等撮合规则在业务层（`pkg/matching`），与存储无关，换库不影响。
- `data/config.json` 是**配置文件**而非业务数据，不随本次改造迁移，继续手动编辑或面板修改。
- SQLite 单文件便于备份：停服后直接复制 `aiguling.db` 即可（或在线 `VACUUM INTO`）。
- 三个 exe 内置 SQLite 驱动后约 15MB，无需额外运行库。
