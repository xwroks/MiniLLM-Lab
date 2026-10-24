# LLM-Lab 教程 v2（默认版）

v2 是教程的重构版本：**单一内容源生成 HTML、Markdown 和练习索引**，解决 v1 中
HTML 26 章与 Markdown 11 章并行维护、章号错位的问题。

> v2 已切换为教程默认入口；v1 稳定版保留在
> [`../tutorial/index.html`](../tutorial/index.html)，便于对照和回滚。

## 当前状态

| 项目 | 状态 |
|---|---|
| 内容源 | `content/`，36 个章节源（00–33、12B、基础卷） |
| HTML 生成 | `site/`，含首页、章节页、练习索引、搜索 |
| Markdown 生成 | `book.md` |
| 章节正文 | 全部 Markdown；复杂图表/代码/练习保留受控 HTML 片段 |
| 章节元数据 | 36 章均有 level/duration/prereq/objectives/commands |
| 案例代码 | 沿用仓库 `labs/`、`experiments/`，章节 front matter 记录引用 |
| 练习 | 每章源文件内保留「练习 + 折叠答案」；非基础卷均为 3 题 |
| 搜索 | `site/search.html` + 生成式索引 |
| 阅读进度 | 浏览器 localStorage；侧栏显示已读 ✓ |
| v1 兼容 | v1 保留为归档/对照；默认入口已切到 v2 |

## 生成

```bat
uv run python docs\v2\build.py
```

生成：

```text
docs/v2/site/index.html        教程首页
docs/v2/site/ch00.html ...     分章 HTML（00–33 + 12B）
docs/v2/site/basics.html       基础卷
docs/v2/site/exercises.html    章节练习索引
docs/v2/site/search.html       搜索
docs/v2/book.md                整书 Markdown
```

## 内容源格式

```markdown
---
id: ch02
order: 2
number: "02"
section: 数学基础
title: 向量
subtitle: 计算机怎么表示「相似」
labs:
  - labs/01_vector.py
experiments: []
---

正文（允许 HTML 片段，迁移期用于图表、代码块和折叠答案）
```

`id / order / number / section / title / subtitle` 必须存在；`order` 决定侧栏和前后章顺序。
主标题控制在 16 个字符以内，采用 V1 风格的完整命名，不使用 `——` 或问号；副标题控制在 28 个字符以内，作为章节页的一句话说明。
正文中的 `id="exercises-*"` 会被自动收进练习索引；`labs` / `experiments`
列出本章引用的可运行案例，构建测试会检查文件是否存在。

## 内容质量

质量标准与当前状态见 [`QUALITY.md`](QUALITY.md)。全 34 章已通过自动化门槛：
Markdown 正文、净字符 ≥ 1,200、3 条目标、可运行命令、3 题不重复练习，
且每章都有专属的常见错误、自检与总结。门槛由 `tests/test_v2_quality.py`
执行，包含跨章重复题目检测。

## 迁移路线

1. **当前批次（已完成）**：建立单一内容源、生成器、28 个原有章节的 v1→v2
   无损迁移，并新增 8 个实战章节（26–33）；加入搜索、进度和章节元数据。
2. **下一批**：逐章把原有章节正文中的 HTML 片段规范化为 Markdown，
   把元数据、目标和练习深度推广到全部章节。
3. **切换（已完成）**：默认入口已从 v1 切到 v2；v1 保留为归档/对照。

## 生成物与源的一致性

`tests/test_v2_tutorial.py` 会：

- 构建到临时目录，检查 36 个章节页、首页、练习索引、搜索和整书 Markdown；
- 检查每个源文件 front matter 的 id/order/number 唯一且有序；
- 检查所有 `labs` 路径存在；
- 检查生成页面链接、锚点、内联 SVG 和重复 id；
- 检查重复构建结果一致。
