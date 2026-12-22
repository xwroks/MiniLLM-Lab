---
id: "06"
order: 6
title: 检查点与恢复：断电后接着训练
subtitle: 断电之后还能接着跑
duration: 50
level: 基础
objectives:
- 能列出可恢复训练必须保存的五样东西，并说清各自缺失后的症状
- 能实现Atomic Write与指纹校验，避免半个 checkpoint 与"用错数据续训"
- 能通过"续训 vs 连续训练"逐位对比，证明恢复逻辑是对的
example: examples/step06_resume.py
commands:
- uv run python docs/build/examples/step06_resume.py
---

## 这一步要解决什么

训练可能跑几小时，中间会断电、被 Ctrl+C、被 OOM 打断。如果恢复之后 loss 跳一下，
或者干脆从头开始，前面就白跑了。

这一步的目标很具体：**让"跑 12 步"和"跑 6 步 → 存 → 读 → 再跑 6 步"得到同一条 loss 序列。**

## 设计：五件套，缺一不可

| 保存什么 | 缺失的症状 |
|---|---|
| 模型参数 | 完全从头开始 |
| Optimizer状态 | 动量/二阶矩清零，恢复点方向突变 |
| 调度器状态 | Learning Rate跳回初始值，相当于突然放大 |
| 随机状态（RNG） | Dropout 掩码、数据打散不同，Gradient不同 |
| 数据位置 | 重复读样本、epoch 计数错乱 |

还有一个"半件"：fp16 的 `GradScaler` 状态。用 fp16 时它维护动态缩放因子，
不存它，恢复后前几步的Gradient尺度就变了。

## 原子写（Atomic Write）：先写临时文件，再替换

```python
tmp = path.with_name(path.name + ".tmp")
torch.save(payload, tmp)
tmp.replace(path)  # 同文件系统内是原子操作
```

直接写目标文件的风险是：写到一半断电，得到一个**损坏的 checkpoint**，
而它可能覆盖掉你唯一能用的那个。`replace` 保证读者只会看到旧文件或新文件。

真实项目还会在写完后**回读校验**（格式版本、能否加载），确认文件真的可用。

## 指纹：换机器能续，换实验不能

checkpoint 里再放一份指纹，加载前比较：

- **语义指纹**：模型结构、Learning Rate、`seq_len`、数据规模、seed —— 变了就是另一个实验，必须拒绝；
- **运行时指纹**：设备、精度、显存策略 —— 变了只是换台机器，允许续训。

这一步的示例只做最小版（数据指纹），但你要记住这个区分。

## 实现

```text
uv run python docs/build/examples/step06_resume.py
```

示例会：

1. 连续跑 12 步，记录每一步 loss（基线）；
2. 另一条时间线跑 6 步后保存，再从 checkpoint 恢复跑完；
3. 逐位比较两条 loss 序列（差值应为 0）；
4. 做一次反例：只恢复模型权重，观察恢复点立刻分叉。

## 验收标准

- [ ] 续训与连续训练的 loss 逐步一致（差值小于 1e-8）；
- [ ] 只恢复模型权重时，恢复后第一步就出现明显偏差；
- [ ] checkpoint 写入是"临时文件 + 替换"，中途失败不会破坏旧文件；
- [ ] 加载时能发现指纹不一致并拒绝。


<figure class="figure">
  <img src="../../diagrams/checkpoint-resume.svg" alt="Checkpoint与恢复：五件套、Atomic Write、语义指纹与运行时指纹">
  <figcaption>Checkpoint五件套 + Atomic Write + 双指纹：换机器允许续训，换实验拒绝加载；验收判据是 loss 逐步一致（差值 < 1e-6）。</figcaption>
</figure>

## 常见错误

- **只存 `model.state_dict()`**。权重一样，但动量和Learning Rate不对，曲线仍然分叉。
- **直接覆盖目标文件**。写到一半就是半个文件，下次启动可能读不出来。
- **恢复后重新 `manual_seed`**。那会覆盖 checkpoint 里的随机状态，Dropout 掩码全变。
- **不校验指纹**。换了一份数据还接着训，loss 曲线无法归因，甚至掩盖数据错误。

## 自检

- [ ] 我能说出五件套，并给每样举一个"缺了会怎样"；
- [ ] 我知道为什么必须用临时文件 + `replace`；
- [ ] 我能设计一个"恢复是否等价"的测试，而不是靠肉眼看曲线。

## 练习

1. 为什么恢复之后不能重新调用 `torch.manual_seed(0)`？如果调用了，会破坏哪一项状态？
2. 一个 checkpoint 只有模型权重、没有数据位置时，恢复后会发生什么？请从"样本被重复学习"的角度解释。
3. 运行 `uv run python docs/build/examples/step06_resume.py`，把 `INTERRUPT_AT` 从 `6` 改成 `3`，观察"最大差值"是否仍为 0；再把保存的 `rng` 字段删掉，记录从第几步开始分叉。

<details>
<summary>参考答案</summary>

1. `manual_seed` 会重置全局随机数生成器，覆盖掉从 checkpoint 恢复的 RNG 状态。之后 Dropout 掩码、数据打散顺序都会变，Gradient与"没停过"的那次不同，loss 立刻分叉。正确做法是恢复 RNG 状态，而不是重新播种。
2. 数据加载器会从第 0 条重新开始，模型把已经学过的样本再学一遍，表现为恢复后 loss 先降得很快、随后进入平台；同时 epoch 计数错乱，原本 3 个 epoch 可能实际跑了 4 个。看起来"收敛更快"，实际上分布被重复加权了。
3. 改小中断点时，两条时间线的步数都变短，但"逐步一致"是局部性质，最大差值仍应为 0。删掉 `rng` 后，恢复后的 Dropout 掩码无法复现，通常从恢复后的第一步就开始分叉（差值在 1e-2 量级），之后越来越大。

</details>
