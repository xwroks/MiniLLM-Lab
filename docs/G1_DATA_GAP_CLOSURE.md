# W1-03 数据缺口关闭报告（G1 幸存者偏差 / 前向边界）

> 基准库：`data/research.db`（只读核查，2026-12-16）；对应计划 `docs/AI_AUTONOMOUS_OPTIMIZATION_PLAN_v2.md` W1-03。
> 结论：名称历史与退市清单**已关闭**；行业历史、120 日资金流**标注仅前向/不可得**；北交所**纳入数据层并声明边界**。G1 声明中的幸存者偏差项逐条有落点。

## 1. 逐项结论

| 缺口 | 状态 | 库内证据（2026-12-16 只读查询） | 边界 / 说明 |
|---|---|---|---|
| 名称历史（历史 ST 识别） | ✅ 已关闭 | `mkt_security_name_history` **3,755 行 / 2,966 只**，`start_date` 2024-01-02 ~ `end_date` 2026-12-16，`is_st=1` 368 行；来源 `szse:SSGSGMXX` 3,742 + `fallback:mkt_security.name` 13（深市官方 ST PIT 已应用，沪/北 fallback 近似保留） | 沪市/北交所历史 ST 仍为近似（`approx:st_flag_only` 已在 `mkt_security_status.confidence` 标注）；2024-01-02 前不在回测窗口 |
| 退市清单 | ✅ 已关闭（落 `mkt_security`） | `mkt_security` 中 `status='delisted'` **108 只**，`delist_date` 2024-01-16 ~ 2026-12-14；`mkt_daily_bar` 覆盖其中 105 只 29,500 行（3 只窗口前停牌无 bar）；`mkt_security_status` 退市股 **33,500 行 / 108 只**（覆盖至 `delist_date`，含退市整理期规则） | 原计划新增 `mkt_delisted` 表未单独建：以 `mkt_security`（`status='delisted'`）+ `mkt_security_status` 为退市清单权威来源，避免同源冗余表；`delist_date` 后 0 行状态 |
| 行业历史全量（成分与变更日） | ⚠️ 仅前向 / 不可得 | 当前快照：`mkt_sector_daily` **221 行**（行业 49 + 概念 172），仅 `2026-12-16` 1 个交易日；`mkt_sector_member` 9,864 行 / 3,144 只；`mkt_security.industry` 为空 | 免费源无历史成分变更日；12-16 起前向采集（15:45 板块任务）逐日累积；W2 H3 回测只能用「当前成分 + 前向」并声明前视/幸存者边界 |
| 120 日资金流回补源 | ⚠️ 仅前向 / 不可得 | `mkt_fund_flow_daily` **5,217 行**，仅 `2026-12-16` 1 个交易日（5,217 只），无 120 日历史 | 历史回补源不可得且不可信（G1 已评估）；12-16 起前向采集（16:00 资金流任务）累积；W2 H4 只用前向或 `mkt_market_snapshot_ext` 当日快照，不伪造历史 |
| 北交所 | ✅ 纳入数据层（声明边界） | `mkt_security` 359 只（board=`bse`，含 ST 3 只，`limit_pct=0.30`）；`mkt_daily_bar` 199,580 行 / 359 只（2024-01-02 ~ 2026-12-15）；`instrument.LimitPctFor` 对北交所（含 ST）30%，流动性/涨跌停规则已覆盖 | 数据层与涨跌停规则**纳入**北交所；策略与回测样本池沿用配置池（核心池不含北交所时即实际排除）；G2 报告需按交易所分列覆盖率（DG-01），不将北交所混入沪深指标 |

## 2. 对 G2 / H1–H9 的声明约束

1. 回测区间 2024-01-02 ~ 2026-12-16 内的退市与 ST 历史已可 PIT 识别（深市官方、沪/北近似），不再以「仅存续快照」做全市场回测。
2. 行业/主线（H3）与资金流（H4）历史数据**只在 2026-12-16 及以后前向可得**；H3/H4 的样本内验证不得使用 2026-12-16 之前的行业/资金流数据，前向窗口不足时只能作为观察项，不得进入 G2 改线依据。
3. 北交所与沪深分开报告；BSE 30% 涨跌停、T+1、流动性约束按 `pkg/instrument` 口径执行。

## 3. 可复现查询

```sql
-- 名称历史 / 退市 / 状态覆盖
SELECT COUNT(*), COUNT(DISTINCT code), MIN(start_date), MAX(end_date), SUM(is_st) FROM mkt_security_name_history;
SELECT COUNT(*), MIN(delist_date), MAX(delist_date) FROM mkt_security WHERE status='delisted';
SELECT COUNT(*), COUNT(DISTINCT code) FROM mkt_security_status WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted');
-- 前向表覆盖（当前均仅 12-16 一日）
SELECT sector_kind, COUNT(*), COUNT(DISTINCT date) FROM mkt_sector_daily GROUP BY sector_kind;
SELECT COUNT(*), COUNT(DISTINCT date), COUNT(DISTINCT code) FROM mkt_fund_flow_daily;
-- 北交所
SELECT COUNT(*) FROM mkt_security WHERE board='bse';
SELECT COUNT(*), COUNT(DISTINCT code) FROM mkt_daily_bar WHERE code LIKE 'bj%';
```