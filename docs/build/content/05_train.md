---
id: "05"
order: 5
title: 训练内核：一次参数更新的七步
subtitle: 把假损失换成真正的梯度计算
duration: 50
level: 基础
objectives:
- 能写出一次完整的参数更新（清零 → 前向 → Loss → 反向 → 裁剪 → 更新）
- 能证明Gradient累积与一次大 batch 等价，并说清 loss 为什么要除以累积步数
- 能实现 warmup + cosine Learning Rate，并解释两段各自解决什么问题
example: examples/step05_train.py
commands:
- uv run python docs/build/examples/step05_train.py
---

## 这一步要解决什么

第 3 步的 loss 是常量函数，第 4 步有了真实数据。现在把两者接起来：**真正的Gradient**。

这一步结束时，你应该有一个可以训练的最小内核：给定 batch，能算出 loss、
更新参数，并让 loss 稳定下降。

## 设计：一次更新由七件小事组成

```text
zero_grad → forward → loss → backward → clip → step → zero_grad
```

漏掉任何一件都会出问题：

| 漏掉 | 症状 |
|---|---|
| `zero_grad` | Gradient跨步累加，等效Learning Rate越来越大，loss 会突然爆掉 |
| `backward` | 参数永远不动，loss 一条直线 |
| Gradient裁剪 | 偶发的大Gradient把参数打飞，恢复不了 |
| `scheduler.step()` | Learning Rate不衰减，后期一直在最优点附近震荡 |

<figure class="figure">
  <img src="../../diagrams/gradient-descent.svg" alt="Gradient下降沿Loss曲面走向最低点，步长不同收敛轨迹也不同">
  <figcaption>Gradient下降：沿Loss曲面走向最低点。步长过大会在底部来回震荡，过小则收敛缓慢——正好对应上表最后一行。</figcaption>
</figure>

## 梯度累积（Gradient Accumulation）：等价性可以证明

显存不够时，把一个大 batch 拆成几个 micro batch，Gradient累加后一次更新。关键在于
**loss 必须除以累积步数**，否则Gradient会被放大 N 倍。

数学上很简单：设每个 micro batch 的Loss是 `L_i`，则

```text
(Σ L_i) / N  ==  大 batch 的平均损失
```

所以"每个 micro 的 loss 除以 N 再反传"与"大 batch 直接反传"得到**相同Gradient**。
Lab 里会用 `torch.allclose` 直接比较两组Gradient，差值小于 1e-6。

两个容易写错的边界：

1. **最后一个不完整的累积组也要更新**，否则尾部 micro batch 的Gradient被丢掉；
2. **裁剪要在 unscale 之后**（fp16 场景），否则裁的是被放大过的Gradient。

## 学习率（Learning Rate）：预热 + 余弦退火

```text
前 W 步：lr 从 0 线性升到 base_lr     —— 避免初期梯度方向不稳时迈大步
之后    ：lr 从 base_lr 余弦降到 0.1×  —— 后期小步收敛
```

<figure class="figure">
  <img src="../../diagrams/design-lr-warmup.svg" alt="Learning Rate曲线：先线性升到峰值，再按余弦缓慢衰减，第一步Learning Rate为 0">
  <figcaption>Learning Rate曲线：前若干步线性升到 base_lr，随后按 cosine 衰减。图中标出了 step=0 时 lr=0 的坑——调用方要传 step+1，第一次更新才有步长。</figcaption>
</figure>

注意一个实现细节：`step` 从 0 开始时 `lr` 也是 0，**第一次更新会白跑**。
调用方要传 1 起步号（`step + 1`），或者把公式改成 `(step + 1) / warmup`。
这个坑在本仓库里真实出现过，修完后第一次更新才有实际步长。

## 实现

```text
uv run python docs/build/examples/step05_train.py
```

示例做四件事：

1. 用 128 条合成数据训练一个小 MLP，打印 loss 曲线；
2. 分别用"累积 2 次"与"一次大 batch"算Gradient，比较差值；
3. 打印 warmup + cosine 的Learning Rate曲线（首个值、峰值、末尾值）；
4. 验证最终 loss 明显低于初始 loss。

## 验收标准

- [ ] 训练 200 步后，最终 loss 低于初始值的一半；
- [ ] 累积 2 次得到的Gradient与一次性大 batch 的Gradient差值小于 1e-6；
- [ ] Learning Rate曲线在 warmup 结束处达到 `base_lr`，末尾约为 `0.1 × base_lr`；
- [ ] 第一次参数更新的Learning Rate不为 0。

## 常见错误

- **忘记 `zero_grad`**。Gradient会跨步累加，表现为 loss 先降后突然爆炸。
- **累积时忘记除以步数**。等效于把Learning Rate放大了 N 倍，稍微一调参就发散。
- **只更新完整的累积组**。最后几个 micro batch 的Gradient被静默丢弃，数据尾部学不到。
- **warmup 传 0 起步号**。第一次更新步长为 0，等于空转一步。

## 自检

- [ ] 我能默写一次参数更新的七个步骤，并说出每步漏掉的症状；
- [ ] 我能手算"micro 2 × 累积 4"的等效 batch；
- [ ] 我知道 warmup 与 cosine 各自解决什么问题，也能画出曲线形状。

## 练习

1. 如果 loss 没有除以累积步数，等效Learning Rate会变成多少？为什么不一定立刻报错，而是"训练一阵后突然发散"？
2. 为什么Gradient裁剪要在 `unscale` 之后做？如果不 unscale 会裁成什么？
3. 运行 `uv run python docs/build/examples/step05_train.py`，把 `ACCUM` 从 `2` 改成 `4`，观察Gradient等价性检查与 loss 曲线是否仍然成立，并解释为什么 micro batch 变小后要相应增加步数。

<details>
<summary>参考答案</summary>

1. Gradient被放大 N 倍（N 为累积步数），等效于Learning Rate乘以 N。它不会立刻报错，因为单步更新仍在数值范围内；但参数会以 N 倍速度移动，几步之后越过最优点，loss 开始震荡乃至发散，表现为"前几十步正常、然后突然变坏"。
2. fp16 训练时 GradScaler 会把 loss 放大再反传，Gradient也带着放大系数。先 `unscale_` 还原真实Gradient，裁剪阈值才有意义；不 unscale 会把放大后的Gradient当成真实Gradient裁掉，等于裁得过狠，模型学不动。
3. 累积改成 4 后，每个 micro batch 只有原来的 1/2 或 1/4，单步Gradient噪声更大；只要 loss 仍按组数平均、且最后一个不完整组也更新，等价性依然成立。但同样的数据被切成更多块，要跑更多步才能覆盖一个 epoch，所以训练总步数需要相应增加，否则会"看起来收敛更慢"。

</details>
