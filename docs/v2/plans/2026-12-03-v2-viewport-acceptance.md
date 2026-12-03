# 三视角与 reduced-motion 验收记录

- 日期：2026-12-03
- 站点：`docs/v2/site`（教程版 `2.0.19`，代码版 `1.26.128`）
- 视口：360 / 768 / 1280
- 范围：56 个顶层页面 × 3 档 = 168 次检查
- 结论：**横向溢出 0 处；reduced-motion 媒体查询生效，代表页运行中动画 0。**

## 1. 结果

| 项目 | 结果 |
|---|---|
| 页面数 | 56（49 章 + 首页 + 6 个工具页） |
| 视口档位 | 360、768、1280 |
| 横向溢出 | 0 |
| reduced-motion 代表页 | `ch2.html`、`ch3.html` |
| reduced-motion 媒体查询 | 两页均为 `true` |
| 运行中动画 | 两页均为 0 |

完整机器可读结果见 [`2026-12-03-v2-viewport-report.json`](2026-12-03-v2-viewport-report.json)。

## 2. 本次修复

1. 第 1 章 8 行报错表在 360px 下溢出：章节表格改为块级横向滚动。
2. `ch15` / `ch22` 长代码行把文档撑宽：代码块 `contain: inline-size`，章节主体 `overflow-x: clip`。
3. `checkpoints.html` 六关分数输入框固定三列：改为 `auto-fit + minmax(150px, 1fr)`，窄屏自动换行。
4. `ch19` 长行内代码不换行：行内代码允许 `overflow-wrap: anywhere`。

## 3. 复现

```text
node scripts/audit/check_viewports.mjs --widths 360,768,1280 --reduced ch2,ch3 --shots
```

截图保存在 `docs/v2/plans/screenshots/`：`360-ch2.png`、`768-ch2.png`、`1280-ch2.png`、`reduced-1280-ch2.png` 等。

## 4. 说明

该脚本依赖本机 Edge/Chrome，不放进 `check.bat` 的 16 步强制门禁；发布前单独运行并保留报告。其他环境可用 `EDGE_PATH` 指定浏览器。
