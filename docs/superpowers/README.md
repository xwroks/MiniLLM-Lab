# 图表系统设计档案

本目录保存教程图表 Three.js 化（2026-11-18）的设计文档与实施计划。它与
[`docs/dev/`](../dev/README.md) 的历史开发记录不同：这里的规则仍是现行图表系统的
设计与验收依据，`tests/test_charts.py`、`scripts/audit/check_figures.py` 与
[`docs/v1/QUALITY.md`](../v1/QUALITY.md) 都引用它。

| 文件 | 内容 |
|---|---|
| [`specs/2026-11-18-threejs-charts-design.md`](specs/2026-11-18-threejs-charts-design.md) | 坐标/数据图的运行时、spec、降级与门禁设计（单一真源） |
| [`plans/2026-11-18-threejs-charts-p0.md`](plans/2026-11-18-threejs-charts-p0.md) | P0–P3 实施计划、偏差记录与完成情况 |

## 现在去哪里看

- 图表源码：`docs/v1/charts/`（运行时、图表模块、数据快照与 Node 单测）
- 数据导出：`scripts/export_chart_data.py`（从 lab 真实输出复算快照）
- 图表门禁：`scripts/audit/check_figures.py`（模块/数据/图注/副本一致性）
- 内容标准：`docs/v1/QUALITY.md`
- 静态回退图：`docs/diagrams/`（被替换的 SVG 冻结保留，不再修改）

设计文档中的数量口径是 2026-11-18 的基线；当前规模以仓库实际文件为准。
