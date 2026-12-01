# 练习与参考答案

> 主线教程共 49 章（基础卷 + 主教程），每章末尾都内嵌了「练习 + 折叠答案」。
> 按章跳转到练习与答案的索引见
> [docs/v2/site/exercises.html](v2/site/exercises.html)；
> 学习路线见 [docs/guide.md](guide.md)，教程首页见
> [docs/v2/site/index.html](v2/site/index.html)。
>
> 本文件只保留两件事：40 个 lab 的「改一改」清单，以及跨章节的综合项目题。
> 章节练习不再在这里重复维护，避免与 `docs/v2/content/` 的内容源不同步。

## 一、40 个 lab 的「改一改」

先跑一遍原版，记下输出；然后只改一处，先预测结果，再运行验证。

<!-- REWRITE-TASKS:BEGIN -->
| Lab | 改一改 | 预期现象 |
|---|---|---|
| 01 向量 | 把金鱼向量的第 1 维从 `0.05` 改成 `0.9` | 猫–金鱼余弦相似度明显上升 |
| 02 矩阵与线性变换 | 把缩放矩阵改成 `[[1,0],[0,1]]` | 图形不再变化（单位矩阵） |
| 03 梯度 | 把第 [4] 段的 `lr = 0.9` 改成 `1.1` | 步长因子 `1-2·lr` 变成 -1.2，x 震荡且幅度越来越大（发散） |
| 04 概率与交叉熵 | 把 `logits` 里「吃」的 `3.0` 改成 `0.0` | 最高分变成「我」，而目标仍是「吃」，交叉熵明显变大 |
| 05 单个神经元 | 把偏置 `b` 从 `0.1` 改成 `0` | 输出整体平移，激活值变化 |
| 06 激活函数 | 把 ReLU 换成 tanh | 负半轴不再为 0，曲线更平滑 |
| 07 损失函数 | 把 MSE 换成交叉熵 | 对「自信的错误」惩罚更重 |
| 08 反向传播 | 换一个 `manual_seed` | 数值变化，但手算梯度仍与 PyTorch 一致 |
| 09 神经网络基础 | 把训练步数从 `100` 改成 `20` | loss 降得不够，预测误差变大 |
| 10 N-gram 语言模型 | 在 `corpus` 末尾追加 `"我", "喜欢", "吃", "梨"` 四个词 | Bigram/Trigram 概率表变化，稀疏性仍在 |
| 11 词向量 | 把 `hidden_size` 从 `64` 改成 `8` | 参数量从 64,000 降到 8,000，每个 token 能表达的信息变少 |
| 12 RNN 与 LSTM | 把衰减系数 `w` 从 `0.9` 改成 `0.99` | 200 步后剩余梯度从约 1e-9 变成约 0.13，梯度消失被显著缓解 |
| 13 注意力机制（Self-Attention） | 去掉 `√d` 缩放 | 权重更尖，softmax 更饱和 |
| 14 Transformer 拆解 | 把 `n_heads` 从 `4` 改成 `8` | head_dim 8→4，Q/K/V/Wo 投影总参数不变 |
| 15 Tokenizer | 往 `test_sentences` 里加一句中英混合文本 | 同一句话的 token 数随切分方式变化 |
| 16 编码器与解码器 | 把 `seq_len` 从 `6` 改成 `10` | 双向/因果两种掩码都变宽，因果掩码的三角形更明显 |
| 17 前馈神经网络语言模型 | 把 `context_len` 从 `3` 改成 `2` / `1` | 输入维度变小、参数量下降；`[2,3]` 的冲突让 loss 降不下去 |
| 18 Softmax 与概率 | 把温度列表改成 `(0.05, 1.0, 5.0)` | 低温度接近 one-hot，高温度接近均匀 |
| 19 多头注意力 | 把 `num_heads` 从 `2` 改成 `4` | 每个头维度变小，模式更分散 |
| 20 残差连接与 LayerNorm | 把 `use_norm` 改成 `False` | 激活尺度不稳定，深层梯度更抖 |
| 21 稀疏注意力与 FlashAttention | 把窗口从 `3` 改成 `6` | 带状区域变宽，显存/计算增加 |
| 22 梯度下降与优化器 | 把 SGD 的 `lr` 从 `0.04` 改成 `0.15`（和 Adam 对齐） | y 方向曲率是 20，步长因子 `1-0.15×20<0` 且绝对值大于 1，loss 直接发散 |
| 23  | 把默认阈值 `0.5` 改成 `0.8` | precision 上升，recall 下降 |
| 24 LoRA | 把 `rank` 从 `4` 改成 `2` / `8` / `16` / `64` | 参数按 2·r·d 线性增长；玩具底座上 rank=64 的 adapter 反而更大 |
| 25 RAG | 把 `top_k` 从 `3` 改成 `1` / `5`，或把 `threshold` 从 `0.25` 改成 `0.1` / `0.3` | 候选范围与证据集合变化：top_k 只改候选，阈值决定哪些块能进入回答 |
| 26 Agent 与工具调用 | 把 `max_steps` 从 `4` 改成 `1`，或把 `order_status` 的终态分支改回“永远处理中” | 观察提前停止、schema 拒绝与终态结束的差异 |
| 27 安全与护栏 | 往 `INJECTION_PATTERNS` 加一条新模式，或把路径校验收紧/放宽 | TPR/FPR 与分层拒绝位置变化 |
| 28 量化 | 把 per-channel 那行的 `bits` 从 `8` 改成 `4` | `max_error` 从约 0.08 跳到约 1.45；`mean_error` 反而和 per-tensor 8bit 接近，说明位宽比粒度更致命 |
| 29 长上下文 | 把窗口从 `64` 改成 `512` | 注意力对数上升，覆盖更接近全注意力 |
| 30 Capstone | 更换 `DOCS`、`CASES` 的标签或 `THRESHOLD` | 分层指标的分母与失败归因变化 |
| 31 需求与边界 | 把 `non_goals` 清空 | 需求卡检查失败，提示缺少非目标 |
| 32 架构与分层 | 在 `BROKEN` 里再加一条 `app → entry` 的反向依赖 | 违规数变成 2 条，检查器仍能逐条定位 |
| 33 最小可运行 | 把 `validate` 里的 `lr` 检查删掉 | `train --lr -1` 不再返回 1，非法配置会被放行 |
| 34 数据管线 | 把 `SEQ_BATCH` 从 `8` 改成 `2` | 随机取样与分桶的 padding 差距发生变化 |
| 35 训练内核 | 把 `ACCUM` 从 `2` 改成 `4` | 梯度等价性仍成立，但每个 micro batch 更小 |
| 36 可恢复性 | 把 `RNG_RESTORE_IN_EXPERIMENT` 从 `False` 改成 `True` | 跳过 RNG restore 的分叉消失，[5] 的差值回到 0 附近 |
| 37 评估 | 把 `TOKENS` 改成 `[10, 100]` | 加权结果不变，说明交换顺序不影响加权平均 |
| 38 服务化 | 把 `MAX_INFLIGHT` 从 `2` 改成 `1` | 并发上限收紧，槽位检查仍能稳定复现 |
| 39 控制面 | 把 `MAX_ACTIVE` 从 `2` 改成 `1` | 只有第一个任务运行，后两个都停在 queued |
| 40 测试、门禁与发布 | 把 `EXPECTED_NEXT` 改成 `9.9.9` | 发布断言失败，门禁能发现约定被改坏 |
<!-- REWRITE-TASKS:END -->

## 二、综合项目题

1. **端到端跑通**：`setup.bat -WithData`（Linux 用 `setup-linux.sh --with-data`，macOS 用 `setup-macos.sh --with-data`）→ `MiniLLM-Lab prepare` →
   `MiniLLM-Lab train pretrain` → `sft` → `dpo` → `MiniLLM-Lab evaluate dpo`。
   记录每阶段耗时、显存峰值和 loss，比较 `minimal` 与 `balanced` 两档。
2. **公平对比**：用 `MiniLLM-Lab benchmark --profile minimal --steps 20` 和
   `--profile balanced --steps 20` 各跑一次，比较吞吐与峰值显存，解释差异来源。
3. **改一个结构**：把 `user_config.yaml` 的 `model.size_preset` 设为 `custom`，再把
   `model.custom.num_kv_heads` 从 `4` 改成 `8`（GQA → MHA），重新训练一个小模型，
   比较显存、速度和 loss。
4. **改一个实验**：在 `experiments/03_moe_distillation.py` 中把学生 B 的 `ALPHA` 从 `0.5` 改成
   `0.2` / `0.8`，观察蒸馏效果的变化，并解释原因。
5. **加一个功能**：给推理 API 增加 `top_k` 参数（`schemas.py` + 生成引擎 + 采样实现 + 测试），
   并用 `curl` 验证。注意当前 `GenerationRequest` 有 `temperature`/`top_p`/`stop`/`seed`
   但没有 `top_k`，新增参数要一路传到 `_sample_next_token`，不能只改请求模型。
