> 🌐 语言 / Language: **简体中文** · [English](reference.en.md)

> 速查不等于替代章节。这里只帮你定位；每个结论都要回到对应章节和 lab 验证。

## 1. 术语表

| 术语 | 英文 | 一句话解释 | 章节 |
|---|---|---|---|
| Token | token | 模型读写的最小单位；可能是一个字、词或子词 | [第 19 章](site/ch16.html#ch16) |
| Tokenizer | tokenizer | 把文本切成 token，并把 token 映射成整数 id | [第 19 章](site/ch16.html#ch16) |
| Embedding | embedding | 用 token id 查表得到的向量表示 | [第 14 章](site/ch12.html#ch12) |
| Logits | logits | 模型最后一层输出的未归一化分数 | [第 22 章](site/ch18.html#ch18) |
| Softmax | softmax | 把 logits 变成总和为 1 的概率分布 | [第 6 章](site/ch5.html#ch5) |
| 交叉熵 | cross-entropy | 目标 token 的负对数概率；语言模型的主损失 | [第 6 章](site/ch5.html#ch5) |
| 困惑度 | perplexity | exp(平均交叉熵)；依赖词表，不能跨词表比较 | [第 13 章](site/ch11.html#ch11) |
| 注意力 | attention | 用 Q/K/V 对所有位置加权汇总上下文 | [第 17 章](site/ch14.html#ch14) |
| 因果掩码 | causal mask | 生成时禁止位置 i 看到未来位置 j>i | [第 17 章](site/ch14.html#ch14) |
| KV Cache | KV cache | 缓存历史 K/V，生成新 token 时不再重算前缀 | [第 26 章](site/ch21.html#ch21) |
| 预训练 | pretrain | 在海量文本上做下一个 token 预测 | [第 22 章](site/ch18.html#ch18) |
| 监督微调 | SFT | 用指令-回答对训练，只对 assistant 段算 loss | [第 24 章](site/ch19.html#ch19) |
| 偏好对 | preference pair | 同一个 prompt 下 chosen / rejected 两个回答 | [第 25 章](site/ch20.html#ch20) |
| DPO | direct preference optimization | 直接用偏好对构造 margin 与 loss，不需要奖励模型 | [第 25 章](site/ch20.html#ch20) |
| RLHF | RLHF | 奖励模型 + PPO 的偏好对齐路线 | [第 25 章](site/ch20.html#ch20) |
| LoRA | low-rank adaptation | 冻结 W，只训练低秩矩阵 A、B | [第 32 章](site/ch27.html#ch27) |
| 量化 | quantization | 用低比特表示权重或激活，换显存与带宽 | [第 36 章](site/ch31.html#ch31) |
| MoE | mixture of experts | 每个 token 只激活部分专家，总参数大但激活参数少 | [第 28 章](site/ch23.html#ch23) |
| 蒸馏 | distillation | 用大模型的软标签或输出教小模型 | [第 28 章](site/ch23.html#ch23) |
| RAG | retrieval-augmented generation | 先检索证据，再让模型带着证据生成 | [第 33 章](site/ch28.html#ch28) |
| 切块 | chunking | 把文档切成可检索的最小片段 | [第 33 章](site/ch28.html#ch28) |
| 重排 | rerank | 在召回候选里用更贵的模型再排一次 | [第 33 章](site/ch28.html#ch28) |
| Agent | agent | 观察 → 决策 → 工具 → 再观察的受控循环 | [第 34 章](site/ch29.html#ch29) |
| 工具 schema | tool schema | 工具参数的类型、枚举、必填项约定 | [第 34 章](site/ch29.html#ch29) |
| 护栏 | guardrail | 输入、执行、输出三层安全防线 | [第 35 章](site/ch30.html#ch30) |
| 检查点 | checkpoint | 参数 + 优化器状态 + RNG + 数据位置 | [第 44 章](site/ch39.html#ch39) |
| memmap | memory-mapped file | 二进制 token 文件 + 索引，按需读取样本 | [第 42 章](site/ch37.html#ch37) |
| Benchmark | benchmark | 公开榜单；适合粗筛，不等于可用性 | [第 31 章](site/ch26.html#ch26) |
| 数据污染 | contamination | 测试题或答案出现在训练语料里，分数虚高 | [第 31 章](site/ch26.html#ch26) |
| 数据去重 | deduplication | 删除完全或近似重复的样本，避免分布偏移与验证泄漏 | [第 21 章](site/ch17b.html#ch17b) |
| 数据配比 | mixture | 各来源的采样权重，决定模型能力偏向 | [第 21 章](site/ch17b.html#ch17b) |
| 规模定律 | scaling law | 固定算力下参数量与 token 数的经验配比 | [第 23 章](site/ch18b.html#ch18b) |

## 2. 公式速查

| 主题 | 公式 | 说明 | 章节 |
|---|---|---|---|
| 线性层 | y = Wx + b | 参数数量 d_in × d_out + d_out | [第 4 章](site/ch3.html#ch3) |
| 余弦相似度 | cos(a,b) = a·b / (‖a‖‖b‖) | 只看方向，不看模长 | [第 3 章](site/ch2.html#ch2) |
| Softmax | softmax(z_i) = e^{z_i} / Σ_j e^{z_j} | 数值实现先减最大值，防溢出 | [第 6 章](site/ch5.html#ch5) |
| 交叉熵 | L = −Σ_i y_i log p_i | one-hot 时退化为 −log p_target | [第 6 章](site/ch5.html#ch5) |
| 困惑度 | PPL = exp(L) | L 是平均交叉熵；比较时词表必须一致 | [第 13 章](site/ch11.html#ch11) |
| 缩放点积注意力 | softmax(QKᵀ / √d_k) V | 点积过大时 softmax 会饱和 | [第 17 章](site/ch14.html#ch14) |
| 多头注意力 | Concat(head_1…head_h) W_O | 每个头独立投影 Q/K/V，再拼接 | [第 18 章](site/ch15.html#ch15) |
| LoRA 参数量 | r(d_in + d_out) | d_in = d_out = d 时就是 2rd；缩放 α/r | [第 32 章](site/ch27.html#ch27) |
| DPO margin | β[(log π_c − log π_r) − (log π_ref,c − log π_ref,r)] | chosen 减 rejected，再与参考模型对齐 | [第 25 章](site/ch20.html#ch20) |
| DPO loss | −log σ(margin) | margin 越大，loss 越小 | [第 25 章](site/ch20.html#ch20) |
| KV Cache 大小 | 2 × L × H_kv × d_head × T × B × bytes | K 和 V 各一份；GQA 用 H_kv 而不是总头数 | [第 26 章](site/ch21.html#ch21) |
| 7B 全量 SFT 显存 | 权重 14 + 梯度 14 + Adam m/v 28+28 = 84GB | BF16 权重/梯度、FP32 优化器状态；未计激活 | [第 32 章](site/ch27.html#ch27) |
| 训练算力粗算 | C ≈ 6ND；D ≈ 20N ⇒ N ≈ sqrt(C/120) | 稠密 Transformer 的数量级估算，不替代消融实验 | [第 23 章](site/ch18b.html#ch18b) |

## 3. 命令速查

| 目的 | 命令 | 说明 |
|---|---|---|
| 跑通最小流程 | `uv run python quickstart.py` | 不接真实数据，先完成一次训练 + 生成 |
| 环境体检 | `uv run MiniLLM-Lab doctor` | Python、PyTorch、GPU、显存预算 |
| 数据就绪 | `uv run MiniLLM-Lab ready --stage pretrain` | 检查预训练数据与 tokenizer |
| 准备数据 | `uv run MiniLLM-Lab prepare` | 规范化、切分、落盘、划分 |
| 预训练 | `uv run MiniLLM-Lab train pretrain` | 下一个 token 预测 |
| 监督微调 | `uv run MiniLLM-Lab train sft` | 只对 assistant 段算 loss |
| 偏好对齐 | `uv run MiniLLM-Lab train dpo` | 用偏好对构造 margin |
| 评估 | `uv run MiniLLM-Lab evaluate sft --output-dir runs/evaluation` | loss、perplexity、偏好准确率 |
| 生成 | `uv run MiniLLM-Lab generate --prompt "你好" --max-tokens 64` | 命令行采样 |
| 起服务 | `uv run MiniLLM-Lab serve` | HTTP / Chat Completions |
| 资源基准 | `uv run MiniLLM-Lab benchmark --profile minimal --steps 5` | 可重复的显存/速度基线 |
| 规模粗算 | `uv run python experiments/04_scaling_laws.py` | 按算力估算参数量与 token 预算 |
| 控制台 | `uv run MiniLLM-Lab console` | 本地训练管理界面 |
| 单个 lab | `uv run python labs/14_transformer.py` | 把编号换成对应 lab；全部命令见练习索引 |
| 全量门禁 | `scripts\check.bat`（Windows）、`scripts/linux/check.sh`（Linux）或 `scripts/macos/check.sh`（macOS） | 链接、命令、图表、测试、构建 |

## 4. 排错索引

| 症状 | 先查 | 动作 | 章节 |
|---|---|---|---|
| loss 是 NaN / Inf | 数值稳定性 | 降学习率、检查混合精度与梯度裁剪，先定位第一个坏 batch | [第 22 章](site/ch18.html#ch18) |
| loss 完全不降 | 数据与标签 | 检查 tokens[:-1] / tokens[1:] 错位、labels 是否全为 -100、学习率是否合理 | [第 22 章](site/ch18.html#ch18) |
| 显存 OOM | 容量与生命周期 | 先降 micro-batch / seq_len，再考虑梯度累积、检查点、激活重算 | [第 27 章](site/ch22.html#ch22) |
| 生成很慢 | KV Cache 与批处理 | 是否每步重算前缀、是否启用 KV Cache、batch 是否为空转 | [第 26 章](site/ch21.html#ch21) |
| 训练后回答变差 | 模板一致性 | 训练与推理是否复用同一 chat template、特殊 token 是否一致 | [第 24 章](site/ch19.html#ch19) |
| 恢复后 loss 对不上 | 检查点五件套 | 指纹、RNG、优化器状态、数据位置是否同时恢复 | [第 44 章](site/ch39.html#ch39) |
| RAG 答非所问 | 检索链路 | 按切块 → 召回 → 重排 → 上下文组装逐层看候选和引用 | [第 33 章](site/ch28.html#ch28) |
| Agent 停不下来 | 终止条件 | max_steps、重复检测、超时是否都在每轮检查 | [第 34 章](site/ch29.html#ch29) |
| 输出带 PII / 泄露 | 输出护栏 | 敏感信息扫描、引用校验、拒答是否上线 | [第 35 章](site/ch30.html#ch30) |
| 评估分数不可信 | 口径与污染 | 分母是否有效 token、测试集是否进训练、样本量是否足够 | [第 31 章](site/ch26.html#ch26) |
| 429 / 500 | 准入与契约 | 并发上限、请求校验、健康检查与错误码 | [第 46 章](site/ch41.html#ch41) |
| 换数据后曲线不可比 | 数据指纹 | meta / 划分 / tokenizer 指纹是否变化 | [第 42 章](site/ch37.html#ch37) |
| 数据配比变化后能力偏科 | 数据工程 | 检查各来源 token 数、采样权重与去重率 | [第 21 章](site/ch17b.html#ch17b) |
| 环境跑不起来 | 硬件与档位 | 先跑 doctor，再按显存选 runtime profile | [第 1 章](site/ch0.html#ch0) |
