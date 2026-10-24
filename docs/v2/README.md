# LLM-Lab 教程 v2（迁移中）

v2 是教程的重构版本：**单一内容源生成 HTML、Markdown 和练习索引**，解决 v1 中
HTML 26 章与 Markdown 11 章并行维护、章号错位的问题。

> v1 稳定版仍在 [`../tutorial/index.html`](../tutorial/index.html)，
> 本目录的生成物是 v2 预览，不影响 v1 的链接和测试。

## 当前状态

| 项目 | 状态 |
|---|---|
| 内容源 | `content/`，28 个章节源（00–25、12B、基础卷） |
| HTML 生成 | `site/`，含首页、章节页、练习索引 |
| Markdown 生成 | `book.md` |
| 章节正文 | 已从 v1 无损迁移；保留 HTML 图表/代码块/折叠答案 |
| 章节元数据 | 28 章均有 level/duration/prereq；试点章有 objectives/commands |
| 案例代码 | 沿用仓库 `labs/`、`experiments/`，章节 front matter 记录引用 |
| 练习 | 每章源文件内保留「练习 + 折叠答案」；试点章 3 题 |
| 搜索 | `site/search.html` + 生成式索引 |
| 阅读进度 | 浏览器 localStorage；侧栏显示已读 ✓ |
| v1 兼容 | v1 未改动；v2 是独立入口 |

## 生成

```bat
uv run python docs\v2\build.py
```

生成：

```text
docs/v2/site/index.html        教程首页
docs/v2/site/ch00.html ...     分章 HTML（00–25 + 12B）
docs/v2/site/basics.html       基础卷
docs/v2/site/exercises.html    章节练习索引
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
主标题控制在 12 个字符以内，不使用 `——` 或问号；副标题控制在 28 个字符以内，作为章节页的一句话说明。
正文中的 `id="exercises-*"` 会被自动收进练习索引；`labs` / `experiments`
列出本章引用的可运行案例，构建测试会检查文件是否存在。

## 迁移路线

1. **当前批次（已完成）**：建立单一内容源、生成器、28 章的 v1→v2 无损迁移；
   完成 3 个试点章（02/14/18）的目标、元数据、3 题练习；加入搜索、进度和
   章节元数据展示。
2. **下一批**：逐章把正文中的 HTML 片段规范化为 Markdown，优先迁移纯文本/公式段落；
   把元数据、目标和练习深度推广到全部 28 章。
3. **内容扩展**：按路线增加评估、LoRA、RAG、Agent、安全 5 个实战章及其 lab。
4. **切换**：v2 通过链接/内容/命令测试后，再把默认入口从 v1 切到 v2，并保留 v1 归档重定向。

## 生成物与源的一致性

`tests/test_v2_tutorial.py` 会：

- 构建到临时目录，检查 28 个章节页、首页、练习索引、整书 Markdown；
- 检查每个源文件 front matter 的 id/order/number 唯一且有序；
- 检查所有 `labs` 路径存在；
- 检查生成页面链接、锚点、内联 SVG 和重复 id；
- 检查重复构建结果一致。
