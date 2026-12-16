# 回测基线索引（Sprint 0 / G0）

本目录存放修复回测时钟与参数覆盖后的真实基线报告。两份报告使用同一份数据缓存（`cache/backtest_dataset.json`，SHA-256 `6b7888cfb7e569b023a3851b83d2d3d6e36006ef54967d70194d1963941c3423`）、同一修复版 `pkg/backtest` + `cmd/backtest`、同一 `swing_v1` 默认参数（无覆盖），仅回测期并行合入的风控语义修正不同。

| 报告 | 口径 | 定位 | 区间收益 | 基准 | 最大回撤 | 夏普 | 交易/平仓 | 拒绝 |
|---|---|---|---:|---:|---:|---:|---:|---:|
| `2026-12-16_swing_v1_baseline.{md,json}` | **当前工作区**（含 P0-04a：`pkg/risk/gate.go` 动能衰竭退出豁免） | **主基线 · 当前规则基线** | **+10.30%** | +14.52% | 7.87% | 0.55 | 522 / 306 | 125 |
| `2026-12-16_swing_v1_gate_head_reference.{md,json}` | 固定 HEAD `pkg/risk/gate.go`（P0 前，不含 P0-04a） | **参考锚点 · 回归锚点** | **+9.72%** | +14.52% | 8.06% | 0.51 | 499 / 299 | 275 |

## 两份报告的唯一差异来源

P0-04a 让持仓 ≤ `min_positions=5` 时的「动能衰竭」整仓退出不再被「持仓不得低于下限5只」拦截：

- 主基线动能衰竭退出 **58 笔 / -164,846.14 元 / 胜率 6.9%**；参考锚点仅 **3 笔 / -5,775.68 元 / 胜率 0%**。
- 首处分歧 `2024-12-24`（`sz300750` 动能衰竭整仓退出在参考口径被拒、当前口径成交），此后持仓/现金/候选路径级联分叉；不是单笔盈亏差异。
- 这是 P2-02 退出规则重审的直接证据（该规则在样本内是主要亏损来源，且旧门禁行为随持仓数不一致）；本次只修正门禁语义，**未改策略退出规则本身**。

## 复现

主基线（当前工作区）：

```bash
go run ./cmd/backtest -config config.json -cache cache/backtest_dataset.json -reuse=true \
  -bars 600 -warmup 120 -cash 1000000 -strategy swing_v1 \
  -label 2026-12-16_swing_v1_baseline -out docs/backtests
```

参考锚点需先将 `pkg/risk/gate.go` 固定为 HEAD 版本（`git show HEAD:pkg/risk/gate.go`，SHA-256 `d76a9b4e...`），再运行报告内「复现命令」；完整 `-title/-note/-observation/-reference/-snapshot` 参数与代码快照见
`reports/sprint0/backtest/SUMMARY.md`、`reports/sprint0/backtest/code_snapshot.json` 与 `reports/sprint0/backtest/logs/`。

## 必读限制

- 样本仅 15 只核心蓝筹、480 个交易日（2024-12-18 ~ 2026-12-10）、样本内回测，无 walk-forward/锁箱；基准为股票池等权买入持有，不是沪深300。
- 日线级近似撮合（T 日收盘信号、T+1 开盘成交、5bp 滑点、1% 参与率上限、涨跌停/停牌/成交量拒单），无分钟/竞价/盘口；成本为按换手与名义费率的一阶粗估。
- 当前策略在样本内仍跑输等权基准（超额 -4.22pp / -4.80pp）；本报告不构成投资建议或收益承诺。
- 旧 `docs/V5.1.0_BACKTEST*` 生成于坏时钟与参数覆盖失效版本，且使用旧策略参数/旧退出引擎，**不可与本目录报告混用**；本工具不覆盖旧文件。
- 代码快照：Wave 2 复核后 Git HEAD `837afee90c3d71da412449544c9cb719dc333b0f`，diff SHA-256 `c2a061c4028d7f8242f414d3425c731c0abe24c8b67736129df5dead69819332`（24 个回测相关文件；详见两份报告「代码快照指纹」与 `reports/sprint0/backtest/wave2_rerun.md`）。
- Wave 2 复核：A5（withQuote 日期守卫/统一 basis）、A8（T+1 时区）等改动后重跑，主基线/参考锚点/RoundTrips/equity_curve 与 Wave 1 **逐项一致**（+10.30% / +9.72% 不变）；仅 `generated_at` 与代码快照元数据刷新。Wave 1 归档在 `reports/sprint0/backtest/wave1_archive/`。
