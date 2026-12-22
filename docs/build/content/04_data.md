---
id: "04"
order: 4
title: 数据管线：从原始文本到训练批次
subtitle: 从原始 JSONL 到可复现的批次
duration: 50
level: 基础
objectives:
- 能把杂乱的原始记录规范化、Deduplication、按种子打散，并说明每一步失败的后果
- 能设计"memmap + 索引 + manifest 指纹"的落盘方案，并算出文件大小
- 能用长度分桶回答"padding 浪费了多少算力"
example: examples/step04_data.py
commands:
- uv run python docs/build/examples/step04_data.py
---

## 这一步要解决什么

骨架跑通后，第一个真实组件是**数据**。它看起来最简单（读文件、切 token），
实际上是最容易埋雷的地方：格式不统一、重复样本、打散不可复现、换了数据没人知道。

这一步结束时，你应该有一条可复现的管线：**原始文件进，可训练 batch 出，且带指纹**。

## 设计：五段流水线

```text
读取 → 规范化 → 去重 → 打散(seed) → 落盘(memmap+index) → 分桶 → 指纹
```

| 环节 | 如果不做 | 判据 |
|---|---|---|
| 规范化 | 三种 schema 混在一起，训练脚本要写分支 | 每条记录形状一致 |
| Deduplication | 重复样本被反复学习，分布被悄悄改变 | Deduplication后条数 = 唯一内容数 |
| 带 seed 打散 | 两次 prepare 顺序不同，"同一个实验"不成立 | 同 seed 两次结果一致 |
| memmap 落盘 | 每次训练重新 tokenize，慢且吃内存 | 文件大小 = 4 字节 × token 数 |
| 分桶 | padding 占掉大量算力 | padding 比例显著下降 |
| 指纹 | 换数据后复用旧 checkpoint，曲线无法归因 | 改一个字节指纹就变 |

## 落盘格式：为什么是二进制 + 索引

一个常见做法是把所有样本存成一个巨大的 JSON 数组。问题是**读取一条要解析整个文件**。
更差的是内存：几 GB 的 JSON 会被完整读进内存。

改用二进制 + 索引：

```text
tokens.bin     连续存放所有 token（int32）
index.json     [offset, length] 列表，第 i 条记录的 token 从哪开始、有多长
manifest.json  版本、条数、seq_len、tokenizer 指纹、文件清单
```

读第 i 条只需 `seek` 到 `offset`，读 `length` 个 int32。内存占用与数据总量解耦，
这也是真实训练框架普遍采用的方式。

**一个必须记住的数字**：`int32` 每个 token 占 4 字节。文件大小可以直接当校验：
`size == 4 × token 总数`，对不上就说明写坏了。

## 分桶：不是算法更快，而是浪费更少

变长序列拼 batch 时要补齐到 batch 内最长。随机分组时，一条长样本会拖着十几条短样本一起补零：

```text
随机取样：  padding 约 44%
长度分桶：  padding 约 3%
```

分桶不改变模型，也不改变数据，只是**把长度相近的样本放进同一个 batch**。
同样的算力里，有效 token 更多。

## 清单（manifest）与指纹

manifest 记录的是"这份数据是什么"：条数、`seq_len`、文件清单、`tokenizer` 指纹。
训练开始前把它写进 checkpoint 的兼容性信息里，就能做到：

- 换显卡、换精度：允许续训（运行时差异）；
- 换 tokenizer、换数据：拒绝加载（语义差异）。

## 实现

```text
uv run python docs/build/examples/step04_data.py
```

示例会在临时目录里完整跑一遍五段流水线，并验证四个判据：Deduplication条数、同 seed 一致、
文件大小、分桶后的 padding 比例。跑完自动清理，不会在仓库里留下数据。

## 验收标准

- [ ] 三种 schema 的输入能被规范化成同一形状；
- [ ] 同 seed 两次打散，前 5 条完全一致；
- [ ] `tokens.bin` 大小 = 4 × token 数；
- [ ] 分桶后的 padding 比例低于随机取样的一半。


<figure class="figure">
  <img src="../../diagrams/train-dataflow.svg" alt="训练数据流：JSONL → tokenize 打包 → memmap + offsets → 分桶 batch">
  <figcaption>训练数据流：三个工具各管一段，训练循环只读 manifest；文件大小 = 4 × 有效 token 总数。</figcaption>
</figure>

## 常见错误

- **不打散就Deduplication**。先Deduplication再打散，顺序更稳定；反过来会让"保留哪一条"随 seed 变化。
- **把 shuffle 写成无种子**。同一次 prepare 都可能得到两个顺序。
- **直接读整个 JSON**。数据一大就吃满内存，且每次都要重新解析。
- **不写 manifest**。换了 tokenizer 没人知道，checkpoint 复用时 loss 会莫名其妙地偏。
- **把 padding 当"无所谓"**。它直接吃算力，随机分组时可能浪费近一半。

## 自检

- [ ] 我能说出五段流水线各自的失败后果；
- [ ] 我能解释 memmap + 索引相比"一个大 JSON"省在哪；
- [ ] 我能用文件大小验证落盘是否正确。

## 练习

1. 为什么"先规范化再Deduplication"比"先Deduplication再规范化"更可靠？举一个会漏掉重复的例子。
2. 一个数据集有 12,000 条序列、平均 40 token，用 int32 落盘大约多大？如果改成 int16 会有什么风险？
3. 运行 `uv run python docs/build/examples/step04_data.py`，把 `SEQ_BATCH` 从 `8` 改成 `2`，记录随机与分桶的 padding 比例，并解释为什么两者的差距会变化。

<details>
<summary>参考答案</summary>

1. Deduplication依赖"什么算同一条"，而这由规范化定义。如果先Deduplication，`{"text": "a b"}` 与 `{"text": "a  b"}`（两个空格）会被当成两条；规范化统一空白与字段后再Deduplication，才能识别它们是同一条。先规范化也让"保留哪一条"的规则更稳定。
2. 12,000 × 40 × 4 字节 ≈ 1.92 MB。改成 int16 会把文件减半，但 int16 只能表示 65,536 个不同值；Vocabulary大于这个数就会溢出（不同 token 映射到同一个值），必须在Vocabulary规模与精度之间权衡，并做越界检查。
3. batch 变小后，随机分组更容易出现"一条长样本带一条短样本"，padding 比例通常会上升；分桶仍然把长度相近的放在一起，比例变化不大。两者差距因此可能扩大。这说明分桶的收益与 batch 大小、长度分布都相关。

</details>
