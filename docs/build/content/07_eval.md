---
id: "07"
order: 7
title: 模型评估：先统一指标口径再看结论
subtitle: 指标口径比模型更影响结论
duration: 45
level: 基础
objectives:
- 能说清"按 batch 平均"与"按有效 token 加权"的差异，并手算一个例子
- 能正确计算 perplexity，并知道为什么要给指数设上限
- 能算偏好准确率，并把一组指标写成可复现的报告
example: examples/step07_eval.py
commands:
- uv run python docs/build/examples/step07_eval.py
---

## 这一步要解决什么

训练跑起来了，接下来要回答"模型好不好"。这里最容易出错的地方不是模型，而是**口径**：
同一个模型，换个平均方式，loss 能差出 0.8，足以让两条实验曲线看起来完全不同。

这一步结束时，你应该有一套**别人能复现**的指标计算与报告。

## 设计：三个指标，两个陷阱

| 指标 | 定义 | 陷阱 |
|---|---|---|
| loss | 平均Cross-Entropy | 按 batch 平均 vs 按 token 加权 |
| perplexity | `exp(loss)` | 直接 `exp` 一个异常大的 loss 会溢出 |
| 偏好准确率 | chosen 分数严格高于 rejected 的占比 | 用不同参考模型算两侧分数 |

### 陷阱一：分母是谁

假设两个 batch：一个 100 个有效 token、loss 1.0；另一个 10 个 token、loss 3.0。

```text
按 batch 平均： (1.0 + 3.0) / 2            = 2.00
按 token 加权： (1.0×100 + 3.0×10) / 110   = 1.18
```

后者才是"模型在每个 token 上的平均表现"。按 batch 平均会让只有 10 个 token 的 batch
拿到一半权重——它明明只占 8% 的数据。

**有效 token** 指 `labels != -100` 的位置。SFT 里只有 assistant 回复参与计算，
padding 和问句都被置成 -100，所以不能用 `batch_size × seq_len` 当分母。

### 陷阱二：困惑度（Perplexity）的指数

```python
perplexity = exp(loss)
```

loss 是平均值，理论上不会太大；但如果模型坏掉、数据错位，loss 可能到几十，
`exp(30)` 已经超过 1e13，再大就溢出成 `inf`，报告直接坏掉。做法是给指数设上限
（例如 20），并在报告里注明"已截断"。

## 偏好准确率：只比大小，不算差值

DPO 场景下每个样本有 chosen 与 rejected 两条序列，模型给它们打分。
准确率的定义是 **chosen 严格高于 rejected 的样本占比**：

```text
accuracy = count(chosen > rejected) / N
```

注意"严格"：相等算没学会，不计入。也不要用平均分差——差值的量纲会随 beta 变化，
而准确率是稳定的。

## 报告：让指标可复现

一份最小报告至少包含：阶段、样本数、有效 token 数、各项指标、生成时间、schema 版本。
它是**产物**，不是日志：同样的输入应该得到同样的数字，而不是"大概这个范围"。

## 实现

```text
uv run python docs/build/examples/step07_eval.py
```

示例会：用两组不同大小的 batch 对照两种平均方式；算 perplexity（含截断）；
算一组偏好准确率；把结果写成 JSON 并读回校验。

## 验收标准

- [ ] 手算"100 token / 10 token"两组 batch 的两种平均结果；
- [ ] loss 与 perplexity 的关系正确（`ppl == exp(loss)`）；
- [ ] 偏好准确率用严格大于，且分母是样本对数；
- [ ] 报告 JSON 可被读回，且字段齐全。

## 常见错误

- **用 `batch_size × seq_len` 当分母**。padding 与问句被算进去，loss 会系统性偏低。
- **perplexity 直接 `exp`**。loss 异常时溢出，报告变成 `inf`。
- **偏好准确率用 `>=`**。相等被当成"学会"，指标虚高。
- **报告只写日志不写文件**。回头无法复现"当时到底是哪个数"。

## 自检

- [ ] 我能解释为什么按 token 加权更接近"每个 token 的平均表现"；
- [ ] 我知道 SFT 的有效 token 是哪些位置；
- [ ] 我能说出报告里至少四个必备字段。

## 练习

1. 一个 batch 有 8 条样本、每条 128 token，其中一半是 padding。按 `batch×seq` 当分母会把 loss 高估还是低估？
2. 模型 loss 从 2.0 降到 1.0，perplexity 从多少降到多少？这个变化说明什么？
3. 运行 `uv run python docs/build/examples/step07_eval.py`，把 `TOKENS` 从 `[100, 10]` 改成 `[10, 100]`（loss 不变），观察加权结果是否变化，并解释为什么。

<details>
<summary>参考答案</summary>

1. 会低估。padding 位置的 loss 通常是 0（被 ignore），把它们算进分母等于用一堆"免费的正确"去稀释错误，loss 看起来更小。正确做法是只统计 `labels != -100` 的位置。
2. `exp(2.0) ≈ 7.39`，`exp(1.0) ≈ 2.72`。perplexity 可以理解为"模型在每一步平均要在多少个候选里犹豫"，从 7.4 降到 2.7 说明预测的不确定性显著下降。
3. 结果不变。加权平均是 `(l1×t1 + l2×t2)/(t1+t2)`，交换两组数据只是交换了加法顺序，总和与分母都不变。真正会变的是"按 batch 平均"——但那本来就不是正确的口径。

</details>
