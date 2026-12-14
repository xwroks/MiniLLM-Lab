# 交互页（v7.3.0）

左侧「交互」排在「AI」之后，用来回答两件事：**现在盘面怎么样**、**系统为什么这样操作**。

## 页面结构

| 区块 | 数据来源 | 说明 |
| --- | --- | --- |
| 市场脉搏 · 情绪与信心 | `marketboard.Snapshot` 的 Breadth / Liquidity / Flow | 涨跌家数、涨停跌停、成交额与量比、主力（超大单+大单）与小单净额；情绪分 0–100 = 涨跌家数 60% + 主力方向 25% + 量能 15% |
| 操作复盘 | `loop.LastDecisions/LastRejects/LastHoldings` + 账户持仓 | 每条持仓/买入/卖出/观察都给出真实原因、信号、评分、止损与目标位，以及下一步触发条件 |
| 条件预测 | `pkg/insight.ForecastFor` | 输入代码，输出上涨/震荡/下跌条件概率、支撑/压力/参考止损与逐条依据 |
| 候选观察 | `loop.LastCandidates` | 解释“看得见但没买”卡在评分线、仓位/行业集中度还是资格规则 |
| 问答 | `POST /api/interact/ask` | 优先用户自己的大模型；未配置或失败时用 `insight.AnswerRule` 规则引擎，返回始终标注 `source=llm/rule` |

## 口径与边界

- **概率不是保证**：预测由 MA5/MA20/MA60 结构、RSI14、ATR14、主力资金占成交额比按固定权重折算，纯函数、无随机项；行情状态为 bear 时整体下调。触发条件失效即应放弃判断。
- **资金流缺失不当 0**：数据源未返回分档资金时，页面显示“暂不可用”，不会把 0 当成“主力没动”。
- **止损/目标位来自策略**：`strategy.Plan.Holdings` 的 `Stop/Target`；策略尚未计算时明确显示“尚未给出”，不用估算值冒充系统指令。
- **不构成投资建议**：所有回答末尾固定声明。

## 接口

- `GET /api/interact[?code=sh600036]` → `insight.Report`（pulse / ops / watch / rejects / idle / forecast）。
- `POST /api/interact/ask` `{question, code}` → `{answer, source, generated_at, forecast}`；问题上限 500 字，请求体上限 8 KB。

两个接口都在玩家 API 白名单内，未登录返回 401。