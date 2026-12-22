# V1 术语词典

> 🌐 语言 / Language: **简体中文** · [English](GLOSSARY.en.md)

> 本文件由 `docs/v1/data/glossary.json` 生成，与站点词典页（`site/glossary.html`）同源。共 151 个术语、8 个分组。

## 基础与神经网络

| 术语 | 级别 | 定义 | 作用 | 常见误解 | 章节 |
|---|---|---|---|---|---|
| **Vector** (向量) | 入门 | 按顺序排列的一串数字，可以表示方向、位置或特征。 | 把对象变成可计算、可比较的坐标。 | - | [49](site/basics.html#basic0), [03](site/ch2.html#ch2) |
| **Matrix** (矩阵) | 入门 | 按行列排布的数字表，也可以看作一次线性变换。 | 批量完成投影、缩放、旋转和特征混合。 | - | [49](site/basics.html#basic0), [04](site/ch3.html#ch3) |
| **Cosine Similarity** (余弦相似度 / 相似度) | 入门 | 两个向量夹角的余弦值，只看方向是否接近，不看长度。 | 比较文本、Embedding 或检索片段之间的语义接近程度。 | - | [49](site/basics.html#basic0), [03](site/ch2.html#ch2) |
| **Linear Transformation** (线性变换) | 入门 | 保持加法与数乘运算的坐标变换，可用矩阵表示。 | 为旋转、缩放、投影和线性层提供统一语言。 | - | [49](site/basics.html#basic0), [04](site/ch3.html#ch3) |
| **Gradient** (梯度) | 核心 | 函数对所有参数偏导数组成的向量，指向上升最快的方向。 | 告诉训练过程每个参数应该往哪个方向调、调多少。 | - | [49](site/basics.html#basic0), [05](site/ch4.html#ch4), [10](site/ch9.html#ch9) |
| **Learning Rate** (学习率) | 核心 | 每次沿梯度反方向更新参数时迈出的步长。 | 控制训练速度和稳定性，过大震荡、过小收敛慢。 | - | [49](site/basics.html#basic0), [05](site/ch4.html#ch4), [22](site/ch18.html#ch18) |
| **Backpropagation** (反向传播) | 核心 | 利用链式法则从 Loss 反向计算每个参数梯度的过程。 | 让包含大量参数的网络都能得到更新方向。 | - | [49](site/basics.html#basic0), [10](site/ch9.html#ch9) |
| **Neuron** (神经元) | 入门 | 先做加权求和、加偏置，再通过 Activation Function 的计算单元。 | 构成神经网络的基本计算节点。 | - | [49](site/basics.html#basic0), [07](site/ch6.html#ch6) |
| **Activation Function** (激活函数) | 核心 | 作用在线性输出上的非线性函数，如 ReLU、GELU、SwiGLU。 | 让多层网络具备拟合非线性关系的能力。 | - | [49](site/basics.html#basic0), [08](site/ch7.html#ch7) |
| **ReLU** | 入门 | 把负数变成 0、正数保持不变的激活函数，即 max(0, x)。 | 计算简单，能缓解梯度消失，常用于早期 Transformer。 | - | [49](site/basics.html#basic0), [08](site/ch7.html#ch7) |
| **Logits** | 核心 | 模型最后一层输出的未归一化分数，通常每个词表位置一个值。 | 下一步经 Softmax 变成可比较的概率分布。 | - | [06](site/ch5.html#ch5), [18](site/ch15.html#ch15), [22](site/ch18.html#ch18) |
| **Softmax** | 核心 | 把一组实数分数转成总和为 1 的概率分布的函数。 | 让 Logits 或 Attention 分数可以被解释为概率或权重。 | - | [49](site/basics.html#basic0), [06](site/ch5.html#ch5), [17](site/ch14.html#ch14), [22](site/ch18.html#ch18) |
| **Cross-Entropy** (交叉熵 / 交叉熵损失) | 核心 | 衡量预测概率分布与真实目标分布差距的 Loss。 | 分类与语言模型下一个 Token 预测的标准优化目标。 | - | [49](site/basics.html#basic0), [06](site/ch5.html#ch5), [09](site/ch8.html#ch8), [22](site/ch18.html#ch18) |
| **MSE** (均方误差) | 核心 | 预测值与目标值之差的平方取平均，即均方误差。 | 回归任务最常用的可导 Loss。 | - | [49](site/basics.html#basic0), [09](site/ch8.html#ch8), [11](site/ch10.html#ch10) |
| **Loss** (损失 / 损失函数 / 损失值) | 核心 | 衡量模型预测与目标之间差距的数值。 | 给训练提供可优化、可下降的方向。 | Loss 是优化目标，不一定等于最终业务指标。 | [01](site/ch0.html#ch0), [09](site/ch8.html#ch8), [11](site/ch10.html#ch10), [22](site/ch18.html#ch18), [43](site/ch38.html#ch38), [45](site/ch40.html#ch40) |
| **Perplexity** (困惑度 / PPL) | 核心 | 平均 Cross-Entropy 取指数得到 exp(L)，可理解为模型平均在多少个候选间犹豫。 | 用统一尺度观察语言模型预测质量。 | - | [13](site/ch11.html#ch11), [27](site/ch22.html#ch22), [36](site/ch31.html#ch31), [37](site/ch32.html#ch32) |
| **Overfitting** (过拟合) | 核心 | 模型在训练集上表现很好，但在新数据或验证集上变差的现象。 | 提醒学习者始终用独立验证集判断泛化能力。 | - | [11](site/ch10.html#ch10) |
| **Computation Graph** (计算图) | 核心 | 把一次前向计算记录成节点与边的有向图。 | 为自动求导和反向传播提供结构依据。 | - | [49](site/basics.html#basic0), [10](site/ch9.html#ch9) |
| **LLM** (大语言模型 / 大模型 / Large Language Model) | 入门 | 在海量文本上训练、以 Token 预测为核心任务的大规模语言模型。 | 把语言理解、生成和工具调用统一到一个模型接口中。 | - | [01](site/ch0.html#ch0), [29](site/ch24.html#ch24), [30](site/ch25.html#ch25) |
| **Fully Connected Layer** (全连接层 / Linear Layer / 线性层) | 入门 | 每个输入特征都与每个输出特征相连的线性层，计算形式为 y = Wx + b。 | 完成特征混合、升维或降维，是神经网络的基本线性部件。 | - | [49](site/basics.html#basic0), [04](site/ch3.html#ch3), [07](site/ch6.html#ch6), [11](site/ch10.html#ch10) |
| **Regularization** (正则化) | 核心 | 通过限制模型复杂度来抑制 Overfitting 的一组方法。 | 让模型在训练集之外的数据上保持稳定表现。 | - | [11](site/ch10.html#ch10) |

## Token 与序列模型

| 术语 | 级别 | 定义 | 作用 | 常见误解 | 章节 |
|---|---|---|---|---|---|
| **Token** (token / 词元) | 核心 | 模型读写文本的最小单位，可能对应一个字、词或子词片段。 | 把原始文本变成模型可处理的整数序列。 | Token 数量不等于字符数，中文、英文和代码的切分比例都不同。 | [01](site/ch0.html#ch0), [12](site/ch10b.html#ch10b), [19](site/ch16.html#ch16) |
| **Tokenizer** (tokenizer / 分词器) | 核心 | 在文本与 Token 序列之间互相转换的工具，并维护 Vocabulary 与切分规则。 | 保证训练、微调和推理使用一致的文本切分。 | - | [12](site/ch10b.html#ch10b), [14](site/ch12.html#ch12), [19](site/ch16.html#ch16), [24](site/ch19.html#ch19) |
| **Vocabulary** (词表) | 核心 | Tokenizer 能识别的全部 Token 及其对应整数 ID 的集合。 | 决定模型输入输出的离散空间大小。 | - | [12](site/ch10b.html#ch10b), [19](site/ch16.html#ch16) |
| **BPE** (Byte Pair Encoding / 字节对编码) | 核心 | 反复合并高频相邻片段来构造子词词表的 Tokenizer 算法。 | 在词表大小和未登录词之间取得平衡。 | - | [12](site/ch10b.html#ch10b), [19](site/ch16.html#ch16) |
| **Special Token** (特殊 token / 特殊 Token) | 核心 | 承担控制或结构标记职责的保留 Token，如句首、句尾、填充和角色边界。 | 为对话模板和训练样本提供结构信号。 | - | [12](site/ch10b.html#ch10b), [19](site/ch16.html#ch16), [24](site/ch19.html#ch19) |
| **Chat Template** (对话模板) | 核心 | 把 system、user、assistant 等消息组织成 Token 序列的固定格式。 | 保证 SFT 训练与推理时的输入格式一致。 | - | [12](site/ch10b.html#ch10b), [19](site/ch16.html#ch16), [24](site/ch19.html#ch19), [25](site/ch20.html#ch20) |
| **N-gram** (N-gram 语言模型) | 入门 | 用前 n-1 个 Token 统计预测下一个 Token 的经典语言模型。 | 提供最小可理解的语言模型原型，用来说明稀疏问题。 | - | [13](site/ch11.html#ch11), [15](site/ch12b.html#ch12b), [29](site/ch24.html#ch24) |
| **Embedding** (词向量 / 嵌入 / 向量嵌入) | 核心 | 把离散 Token ID 映射成连续向量的查表表示。 | 让 Token 的语义和关系可以用向量运算刻画。 | - | [03](site/ch2.html#ch2), [14](site/ch12.html#ch12), [15](site/ch12b.html#ch12b), [18](site/ch15.html#ch15) |
| **RNN** (循环神经网络) | 入门 | 按时间步复用带隐状态的网络，每一步读取一个 Token 并更新记忆。 | 处理变长序列，为 Transformer 之前的序列建模主线。 | - | [16](site/ch13.html#ch13), [29](site/ch24.html#ch24) |
| **LSTM** (长短期记忆网络) | 入门 | 带输入门、遗忘门和输出门的 RNN，用于缓解长依赖遗忘。 | 让早期序列模型能记住更早的信息。 | - | [16](site/ch13.html#ch13), [29](site/ch24.html#ch24) |
| **Context Window** (上下文窗口 / 上下文长度) | 核心 | 模型一次推理或训练时能读入的最大 Token 数量。 | 限制单次输入长度，并直接影响显存与成本。 | - | [01](site/ch0.html#ch0), [19](site/ch16.html#ch16), [26](site/ch21.html#ch21), [37](site/ch32.html#ch32) |
| **Positional Encoding** (位置编码) | 核心 | 把 Token 的顺序信息加入表示的编码方式，可用正弦函数或可学习向量实现。 | 让对顺序不敏感的 Attention 知道谁在前、谁在后。 | - | [18](site/ch15.html#ch15), [37](site/ch32.html#ch32) |
| **Word2Vec** | 入门 | 通过上下文预测任务学习词向量的经典方法家族。 | 展示连续向量表示如何缓解 N-gram 的稀疏问题。 | - | [14](site/ch12.html#ch12), [15](site/ch12b.html#ch12b), [29](site/ch24.html#ch24) |
| **GRU** (门控循环单元) | 进阶 | 用更新门和重置门控制隐状态的 RNN 变体，结构比 LSTM 更简洁。 | 在序列建模中提供较轻量的门控记忆方案。 | - | [16](site/ch13.html#ch13) |

## Transformer 与 Attention

| 术语 | 级别 | 定义 | 作用 | 常见误解 | 章节 |
|---|---|---|---|---|---|
| **Transformer** (Transformer 架构) | 核心 | 以 Attention 为主干、可高度并行训练的序列建模架构。 | 现代大语言模型的通用底座。 | - | [02](site/ch1.html#ch1), [17](site/ch14.html#ch14), [18](site/ch15.html#ch15), [20](site/ch17.html#ch17), [29](site/ch24.html#ch24) |
| **Attention** (注意力 / 注意力机制) | 核心 | 用相关性分数对序列中不同位置加权汇总信息的机制。 | 直接建立远距离依赖，替代循环结构的长路径传递。 | - | [17](site/ch14.html#ch14), [18](site/ch15.html#ch15), [20](site/ch17.html#ch17), [37](site/ch32.html#ch32) |
| **Self-Attention** (自注意力 / 自注意力机制) | 核心 | 序列内部每个位置都对同一序列其他位置计算 Attention 的方式。 | 是 Transformer 编码上下文的核心操作。 | - | [17](site/ch14.html#ch14), [18](site/ch15.html#ch15), [20](site/ch17.html#ch17), [29](site/ch24.html#ch24) |
| **Query / Key / Value** (Q/K/V / Q、K、V / 查询 键 值) | 核心 | Attention 中的三个投影向量：Query 发起匹配，Key 提供索引，Value 提供被加权汇总的内容。 | 把相关性计算和内容读取拆成可学习的三步。 | - | [17](site/ch14.html#ch14), [18](site/ch15.html#ch15) |
| **Causal Mask** (因果掩码 / 因果 mask) | 核心 | 在生成式 Attention 中屏蔽未来位置的掩码，使位置 i 只能看到不超过 i 的 Token。 | 防止训练时偷看答案，保证自回归生成一致。 | - | [17](site/ch14.html#ch14), [20](site/ch17.html#ch17) |
| **Multi-Head Attention** (多头注意力 / 多头自注意力) | 核心 | 多组 Attention 头并行计算不同子空间的权重后再拼接的机制。 | 同时捕捉语法、指代、位置等多种关系。 | - | [17](site/ch14.html#ch14), [18](site/ch15.html#ch15) |
| **Encoder** (编码器) | 核心 | Transformer 中读取输入并生成上下文化表示的部分，通常使用双向 Attention。 | 负责理解输入，供分类、检索或 Decoder 使用。 | - | [20](site/ch17.html#ch17) |
| **Decoder** (解码器) | 核心 | Transformer 中按因果掩码逐步生成输出的部分。 | 负责逐 Token 生成，GPT 类模型采用 Decoder-only 结构。 | - | [20](site/ch17.html#ch17) |
| **FFN** (前馈网络 / Feed-Forward Network) | 核心 | Transformer 层中先升维、再激活、再降维的前馈子层。 | 对每个 Token 的位置独立做特征变换和非线性表达。 | - | [18](site/ch15.html#ch15) |
| **Residual Connection** (残差连接) | 核心 | 把子层输入直接加到子层输出上的捷径连接，即 x + Sublayer(x)。 | 为深层网络提供梯度直通路，缓解训练不稳定。 | - | [18](site/ch15.html#ch15) |
| **LayerNorm** (层归一化) | 核心 | 对单个样本的特征维度做减均值、除标准差的归一化操作。 | 稳定 Transformer 深层训练，Pre-LN 与 Post-LN 决定放置位置。 | - | [18](site/ch15.html#ch15) |
| **RMSNorm** | 进阶 | 只按均方根缩放特征、不减均值的归一化变体。 | 在不少现代大模型中替代 LayerNorm，减少计算并保持稳定。 | - | [18](site/ch15.html#ch15) |
| **RoPE** (旋转位置编码 / Rotary Position Embedding) | 进阶 | 通过旋转 Query 和 Key 来注入相对位置信息的位置编码方法。 | 被许多现代 Decoder-only 模型采用，并影响长度外推。 | - | [18](site/ch15.html#ch15), [34](site/ch29.html#ch29), [37](site/ch32.html#ch32) |
| **FlashAttention** | 进阶 | 通过分块计算和减少显存读写来加速 Attention 的实现技术。 | 降低长序列 Attention 的显存占用与运行成本。 | - | [27](site/ch22.html#ch22), [37](site/ch32.html#ch32) |
| **Autoregressive Generation** (自回归生成) | 核心 | 每次根据已有 Token 预测下一个 Token，再把结果接回输入继续生成的模式。 | Decoder-only 大模型逐字输出文本的基本方式。 | - | [20](site/ch17.html#ch17), [26](site/ch21.html#ch21) |

## 训练与对齐

| 术语 | 级别 | 定义 | 作用 | 常见误解 | 章节 |
|---|---|---|---|---|---|
| **Pretraining** (预训练 / Pretrain) | 核心 | 在大规模文本上用下一个 Token 预测目标先训练通用语言能力的阶段。 | 为后续 SFT 和 Alignment 提供通用底座。 | - | [22](site/ch18.html#ch18), [29](site/ch24.html#ch24) |
| **Fine-tuning** (微调) | 核心 | 在预训练模型基础上，用特定任务或领域数据继续训练的过程。 | 把通用模型调整到特定指令、风格或领域任务。 | - | [24](site/ch19.html#ch19), [32](site/ch27.html#ch27) |
| **SFT** (监督微调 / Supervised Fine-Tuning) | 核心 | 用指令与回答成对的数据做有监督微调，通常只对回答部分计算 Loss。 | 让预训练模型从续写文本变成会遵循指令。 | - | [20](site/ch17.html#ch17), [24](site/ch19.html#ch19), [25](site/ch20.html#ch20) |
| **RLHF** (基于人类反馈的强化学习) | 进阶 | 用人类偏好训练 Reward Model，再用强化学习优化策略模型的 Alignment 路线。 | 让模型输出更符合人类偏好和安全要求。 | - | [25](site/ch20.html#ch20) |
| **Reward Model** (奖励模型) | 进阶 | 学习人类偏好、给模型回答打质量分数的模型。 | 为 RLHF 或偏好优化提供可比较的标量奖励信号。 | - | [25](site/ch20.html#ch20) |
| **PPO** (Proximal Policy Optimization) | 进阶 | 一类限制每次策略更新幅度的强化学习算法。 | 在 RLHF 中根据 Reward Model 分数稳定地更新语言模型策略。 | - | [25](site/ch20.html#ch20) |
| **DPO** (Direct Preference Optimization / 直接偏好优化) | 核心 | 直接用 chosen/rejected 偏好对构造 Loss、不需要单独训练 Reward Model 的 Alignment 方法。 | 简化偏好对齐流程，降低训练复杂度。 | - | [25](site/ch20.html#ch20) |
| **Preference Pair** (偏好对) | 核心 | 同一个 Prompt 下被标为更好（chosen）和更差（rejected）的两个回答。 | 为 DPO、Reward Model 和偏好评估提供比较样本。 | - | [25](site/ch20.html#ch20) |
| **Alignment** (对齐 / 偏好对齐) | 核心 | 让模型行为符合人类意图、偏好与安全规则的一组训练和约束手段。 | 让模型更有用、更诚实、更不容易被滥用。 | - | [25](site/ch20.html#ch20), [35](site/ch30.html#ch30) |
| **Distillation** (蒸馏 / 知识蒸馏 / Knowledge Distillation) | 核心 | 让小模型学习大模型输出分布或软标签的压缩方法，大模型为教师、小模型为学生。 | 把大模型能力迁移到更小、更便宜的模型。 | - | [28](site/ch23.html#ch23) |
| **Scaling Law** (规模定律 / 缩放定律) | 核心 | 描述 Loss 随参数量、数据量和算力增加按幂律下降的经验规律。 | 指导有限算力下如何分配参数、Token 和训练预算。 | - | [01](site/ch0.html#ch0), [23](site/ch18b.html#ch18b) |
| **Epoch** (训练轮次 / 轮次) | 入门 | 把完整训练集从头到尾遍历一遍的次数。 | 描述训练规模；大模型预训练通常只训练不到一个 Epoch。 | - | [22](site/ch18.html#ch18), [42](site/ch37.html#ch37) |
| **Batch** (批大小 / 批次) | 核心 | 一次参数更新所使用的一组样本。 | 用并行计算提高吞吐，同时影响梯度噪声和显存占用。 | - | [11](site/ch10.html#ch10), [22](site/ch18.html#ch18), [42](site/ch37.html#ch37), [43](site/ch38.html#ch38) |
| **Gradient Accumulation** (梯度累积) | 核心 | 把多个 micro-batch 的梯度累加后再做一次参数更新。 | 在小显存上模拟更大的 Batch。 | - | [26](site/ch21.html#ch21), [27](site/ch22.html#ch22), [43](site/ch38.html#ch38) |
| **Gradient Clipping** (梯度裁剪) | 核心 | 把梯度范数限制在阈值以内，防止单步更新过大。 | 避免梯度爆炸导致 Loss 发散。 | - | [43](site/ch38.html#ch38) |
| **Gradient Checkpointing** (梯度检查点 / 激活重算) | 进阶 | 反向传播时不保存全部中间激活，而是按需重新计算。 | 用额外计算换取更低的显存占用。 | - | [26](site/ch21.html#ch21), [27](site/ch22.html#ch22) |
| **Mixed Precision** (混合精度 / AMP) | 核心 | 用 FP16 或 BF16 做主要计算，同时用 FP32 保留关键累加和高精度状态。 | 减少显存并提升训练吞吐，同时控制数值误差。 | - | [22](site/ch18.html#ch18), [26](site/ch21.html#ch21), [27](site/ch22.html#ch22), [43](site/ch38.html#ch38) |
| **Optimizer** (优化器) | 核心 | 根据 Gradient 更新模型参数的算法，如 SGD、AdamW。 | 决定参数每一步怎样移动，并维护必要的动量或二阶统计。 | - | [05](site/ch4.html#ch4), [43](site/ch38.html#ch38) |
| **AdamW** | 核心 | 带解耦权重衰减的 Adam 优化器变体。 | 是 Transformer 训练和微调中最常用的优化器之一。 | - | [43](site/ch38.html#ch38) |
| **Warmup** (预热) | 核心 | 训练初期让 Learning Rate 从较小值逐步升到目标值的过程。 | 降低训练初期参数和优化器状态不稳定造成的发散风险。 | - | [18](site/ch15.html#ch15), [22](site/ch18.html#ch18), [28](site/ch23.html#ch23), [43](site/ch38.html#ch38) |
| **Checkpoint** (检查点) | 核心 | 训练中保存的权重、优化器状态、随机数状态和数据位置等恢复所需信息。 | 支持断点续训、最优模型保留和失败回滚。 | - | [27](site/ch22.html#ch22), [44](site/ch39.html#ch39) |
| **Resume** (断点恢复 / 恢复训练) | 核心 | 从 Checkpoint 读回模型、优化器、随机状态和数据位置并继续训练。 | 减少重跑成本，保证中断后的训练可以复现。 | - | [44](site/ch39.html#ch39) |
| **Micro-Batch** (micro batch / 微批次) | 核心 | 梯度累积中每次真正送进模型计算的一个小 Batch。 | 决定单次前向和反向的显存峰值。 | - | [27](site/ch22.html#ch22), [43](site/ch38.html#ch38) |

## MoE、LoRA / QLoRA 与压缩

| 术语 | 级别 | 定义 | 作用 | 常见误解 | 章节 |
|---|---|---|---|---|---|
| **MoE** (混合专家 / Mixture of Experts / 混合专家架构) | 核心 | 把 FFN 拆成多个 Expert，并由 Router 为每个 Token 只激活少数 Expert 的稀疏架构。 | 在扩大总参数量的同时控制每个 Token 的计算量。 | 总参数量决定显存预算，激活参数量才影响每 Token 算力，二者不能混为一谈。 | [28](site/ch23.html#ch23), [29](site/ch24.html#ch24) |
| **Expert** (专家) | 核心 | MoE 中独立的一组前馈子网络，通常由训练自行学会分工。 | 作为可被 Router 选择性调用的参数子集。 | - | [28](site/ch23.html#ch23) |
| **Router** (路由器 / 门控网络) | 核心 | 为每个 Token 给各个 Expert 打分并决定激活哪些 Expert 的小网络。 | 决定 Token 的计算路径，是 MoE 稀疏激活的调度器。 | - | [28](site/ch23.html#ch23) |
| **Top-k Routing** (top-k 路由) | 核心 | Router 只保留分数最高的 k 个 Expert 并忽略其余 Expert 的路由策略。 | 用固定激活数量控制每 Token 计算量。 | - | [28](site/ch23.html#ch23) |
| **Load Balancing** (负载均衡) | 进阶 | 通过辅助 Loss 或路由策略让各 Expert 分到的 Token 更均匀。 | 避免少数 Expert 过载、其余 Expert 收不到训练信号。 | - | [28](site/ch23.html#ch23) |
| **Sparse Activation** (稀疏激活) | 核心 | 每个 Token 只经过总参数中的一小部分模块参与计算。 | 把总模型容量与单 Token 计算成本解耦。 | - | [28](site/ch23.html#ch23) |
| **LoRA** (低秩适配 / Low-Rank Adaptation) | 核心 | 冻结原权重，只训练两个低秩矩阵 A、B 组成旁路的参数高效微调方法。 | 显著减少可训练参数、梯度和优化器状态，降低微调成本。 | - | [32](site/ch27.html#ch27) |
| **QLoRA** (量化 LoRA / 量化低秩适配) | 核心 | 把冻结底座量化到 4bit NF4，再在低精度底座上训练 LoRA Adapter 的方法。 | 进一步降低微调显存门槛，让小显存设备也能微调较大模型。 | QLoRA 主要省显存，训练速度往往慢于高精度 LoRA。 | [32](site/ch27.html#ch27), [36](site/ch31.html#ch31), [41](site/ch36.html#ch36) |
| **Rank** (秩 / LoRA rank) | 核心 | LoRA 旁路低秩矩阵的中间维度 r，决定可更新子空间的宽度。 | 控制 LoRA 参数量与表达能力。 | - | [32](site/ch27.html#ch27) |
| **Alpha** (LoRA alpha / 缩放系数 alpha) | 核心 | LoRA 中控制低秩旁路输出缩放幅度的超参数，常按 alpha / r 缩放。 | 调整旁路更新相对原权重的强度。 | - | [32](site/ch27.html#ch27) |
| **Target Modules** (目标模块 / target_modules) | 核心 | LoRA 选择挂载旁路的具体层或投影矩阵，例如 Q、K、V、O 和 FFN 层。 | 决定把可训练更新加在模型哪些位置。 | - | [32](site/ch27.html#ch27) |
| **Adapter** (适配器) | 核心 | 插在冻结底座旁边或内部的小型可训练模块。 | 用少量新增参数承载任务适配能力。 | - | [32](site/ch27.html#ch27) |
| **Quantization** (量化 / 4bit 量化 / 低比特量化) | 核心 | 用更少比特表示权重或激活的压缩方法。 | 降低权重和 KV Cache 的显存占用与带宽需求。 | - | [27](site/ch22.html#ch22), [32](site/ch27.html#ch27), [36](site/ch31.html#ch31) |
| **NF4** (4-bit NormalFloat / NormalFloat4) | 进阶 | 面向近似正态分布权重设计的 4bit 分位数量化格式。 | 在 QLoRA 中显著压缩冻结底座，同时尽量保留精度。 | - | [32](site/ch27.html#ch27) |
| **INT8** (int8 / INT4 / int4) | 核心 | 用 8 位或 4 位整数近似表示浮点权重的量化数据类型。 | INT8 每参数约 1 字节，INT4 每参数约半字节，用于压缩模型。 | - | [27](site/ch22.html#ch22), [36](site/ch31.html#ch31) |
| **Scale** (缩放系数 / 量化缩放因子) | 核心 | 把原浮点范围映射到整数格点范围的缩放因子。 | 量化时缩小、反量化时还原数值尺度。 | - | [36](site/ch31.html#ch31) |
| **Zero Point** (零点) | 核心 | 非对称量化中用来平移数值区间的整数偏移量。 | 让真实数值 0 落在量化格点上，适合不对称分布。 | - | [36](site/ch31.html#ch31) |
| **Calibration** (校准 / 校准集) | 进阶 | 用一小批代表性数据统计激活或权重范围，以确定 Scale 和 Zero Point 的过程。 | 让量化范围贴合真实数据分布，减小量化误差。 | - | [36](site/ch31.html#ch31) |
| **Dequantization** (反量化) | 核心 | 把低比特整数还原成近似浮点值的过程。 | 让量化后的权重或激活可以参与浮点计算。 | - | [32](site/ch27.html#ch27), [36](site/ch31.html#ch31) |
| **Quantization Error** (量化误差) | 核心 | 原浮点值与量化后再还原值之间的差异。 | 衡量低比特压缩带来的精度损失。 | - | [36](site/ch31.html#ch31) |
| **Outlier** (离群值 / 异常值) | 核心 | 明显偏离主体分布的极端数值。 | 会撑大量化范围并放大 Quantization Error，需要分通道或分块处理。 | - | [36](site/ch31.html#ch31) |

## 推理与部署

| 术语 | 级别 | 定义 | 作用 | 常见误解 | 章节 |
|---|---|---|---|---|---|
| **Inference** (推理 / 模型推理) | 核心 | 模型训练完成后，用固定参数对新输入做预测或生成的过程。 | 把训练好的模型变成可实际使用的服务能力。 | - | [01](site/ch0.html#ch0), [26](site/ch21.html#ch21), [46](site/ch41.html#ch41) |
| **KV Cache** (KV cache / 键值缓存) | 核心 | 缓存已生成 Token 的 Key 和 Value，生成下一个 Token 时不再重算前缀。 | 显著降低自回归生成每步的重复计算。 | - | [26](site/ch21.html#ch21), [27](site/ch22.html#ch22), [29](site/ch24.html#ch24), [37](site/ch32.html#ch32) |
| **GQA** (Grouped-Query Attention / 分组查询注意力) | 进阶 | 把多个 Query 头分组共享少量 Key/Value 头的 Attention 变体。 | 缩小 KV Cache，降低长上下文推理显存。 | - | [18](site/ch15.html#ch15), [27](site/ch22.html#ch22), [37](site/ch32.html#ch32) |
| **Speculative Decoding** (推测解码) | 进阶 | 先由小模型快速起草多个 Token，再由大模型并行校验接受或拒绝。 | 在不改变目标分布的前提下降低自回归生成的延迟。 | - | [26](site/ch21.html#ch21) |
| **Sliding Window Attention** (滑窗注意力) | 进阶 | 每个位置只关注前后固定窗口内 Token 的 Attention 方式。 | 把长序列 Attention 成本从平方级压到接近线性。 | - | [37](site/ch32.html#ch32) |
| **Position Extrapolation** (位置外推 / 长度外推) | 进阶 | 模型在超过训练长度后仍保持合理位置关系的能力或方法。 | 扩展有效 Context Window，处理更长的输入。 | - | [37](site/ch32.html#ch32) |
| **Throughput** (吞吐量 / 吞吐) | 核心 | 系统在单位时间内能处理的请求数或生成的 Token 数。 | 衡量服务整体产能与资源利用率。 | - | [01](site/ch0.html#ch0), [26](site/ch21.html#ch21), [41](site/ch36.html#ch36) |
| **Latency** (延迟 / 时延) | 核心 | 从请求发出到系统返回结果所消耗的时间。 | 衡量用户等待时间，常拆成 TTFT 和 TPOT 分析。 | - | [26](site/ch21.html#ch21), [34](site/ch29.html#ch29), [46](site/ch41.html#ch41) |
| **TTFT** (Time To First Token / 首 Token 延迟) | 核心 | 从请求开始到生成第一个 Token 所需的时间。 | 衡量交互式对话中用户首次看到响应前的等待。 | - | [26](site/ch21.html#ch21) |
| **TPOT** (Time Per Output Token / 每输出 Token 时间) | 核心 | 生成阶段平均每产生一个 Token 所需的时间。 | 衡量流式输出速度和长回答的等待成本。 | - | [26](site/ch21.html#ch21) |
| **Streaming** (流式输出 / 流式) | 核心 | 模型每生成一个或一小段 Token 就立即返回给客户端，而不是等全部生成完。 | 降低感知延迟，让用户更快看到回复开始。 | - | [26](site/ch21.html#ch21), [29](site/ch24.html#ch24), [46](site/ch41.html#ch41) |
| **OpenAI-compatible API** (OpenAI 兼容接口 / OpenAI 兼容 API) | 核心 | 遵循 OpenAI Chat Completions 等接口格式的推理服务接口。 | 让现有 SDK、聊天前端和工具链可以直接接入本地模型服务。 | - | [26](site/ch21.html#ch21), [46](site/ch41.html#ch41) |
| **Control Plane** (控制面) | 进阶 | 负责任务、配额、状态、准入和运维的管理服务层。 | 让推理和训练服务可管理、可审计、可恢复。 | - | [46](site/ch41.html#ch41), [47](site/ch42.html#ch42) |
| **Rate Limit** (限流) | 核心 | 限制客户端在单位时间内可发送的请求量或 Token 量。 | 保护后端不被突发流量压垮，并公平分配资源。 | - | [46](site/ch41.html#ch41) |
| **Health Check** (健康检查) | 核心 | 探测服务是否存活、是否就绪以及基础依赖是否正常的检查接口。 | 让负载均衡和运维系统尽早发现异常实例。 | - | [46](site/ch41.html#ch41) |

## 数据、评估与工程

| 术语 | 级别 | 定义 | 作用 | 常见误解 | 章节 |
|---|---|---|---|---|---|
| **Data Cleaning** (数据清洗 / 清洗) | 核心 | 去除乱码、广告、模板噪声、重复和有害内容的数据处理步骤。 | 提高训练语料质量，减少无效 Token 和噪声。 | - | [21](site/ch17b.html#ch17b), [42](site/ch37.html#ch37) |
| **Deduplication** (数据去重 / 去重) | 核心 | 删除完全相同或高度相似的训练样本。 | 防止模型重复背诵、分布偏移以及验证集泄漏。 | - | [21](site/ch17b.html#ch17b), [42](site/ch37.html#ch37) |
| **Data Mixture** (数据配比 / 配比) | 核心 | 不同来源、语言和领域数据在训练中的采样比例。 | 决定模型能力的分布与偏科程度。 | - | [21](site/ch17b.html#ch17b), [25](site/ch20.html#ch20), [42](site/ch37.html#ch37) |
| **Data Pipeline** (数据管线) | 核心 | 从原始数据采集、清洗、Tokenize、分桶到落盘的可复现流水线。 | 让训练数据可复现、可检查、可断点续跑。 | - | [42](site/ch37.html#ch37) |
| **Data Contamination** (数据污染) | 核心 | 评测题或答案出现在训练数据中，导致分数虚高、评估失真。 | 提醒学习者检查训练与评测数据是否隔离。 | - | [21](site/ch17b.html#ch17b), [31](site/ch26.html#ch26) |
| **Benchmark** (基准测试 / 评测基准) | 核心 | 一套标准化评测集与指标，用于横向比较模型能力。 | 提供可重复的粗筛依据，但不能替代具体业务验收。 | - | [30](site/ch25.html#ch25), [31](site/ch26.html#ch26) |
| **Precision** (精确率 / 查准率) | 核心 | 预测为正的样本里真正为正的比例。 | 衡量误报水平和输出结果的可靠性。 | - | [31](site/ch26.html#ch26), [45](site/ch40.html#ch40) |
| **Recall** (召回率 / 查全率) | 核心 | 真正为正的样本里被模型找回来的比例。 | 衡量漏报水平和覆盖能力。 | - | [31](site/ch26.html#ch26), [45](site/ch40.html#ch40) |
| **Confusion Matrix** (混淆矩阵) | 核心 | 按 TP、FP、FN、TN 四格统计分类结果的表。 | 帮助看清模型具体把哪类样本判对或判错。 | - | [31](site/ch26.html#ch26), [45](site/ch40.html#ch40) |
| **Atomic Write** (原子写) | 核心 | 先写临时文件，完成后再重命名替换目标文件的写入方式。 | 避免断电或中断时留下半截文件，损坏 Checkpoint。 | - | [44](site/ch39.html#ch39) |
| **CI** (持续集成 / Continuous Integration) | 核心 | 每次代码变更自动执行构建、测试和检查的工程实践。 | 在合并前尽早发现回归和文档不一致。 | - | [48](site/ch43.html#ch43) |
| **Release Gate** (发布门禁 / 质量门禁) | 核心 | 合并或上线前必须通过的自动检查集合。 | 防止未通过测试、链接或质量检查的版本进入发布。 | - | [48](site/ch43.html#ch43) |
| **Versioning** (版本号 / 版本管理) | 核心 | 用可比较、可追踪的版本号标识代码、教程和模型产物的做法。 | 保证发布、回滚和问题定位有明确依据。 | - | [48](site/ch43.html#ch43) |
| **Exit Code** (退出码) | 核心 | 进程结束时返回给调用方的整数状态，通常 0 表示成功、非 0 表示失败。 | 让脚本和 CI 能自动判断命令成功还是失败。 | - | [41](site/ch36.html#ch36), [48](site/ch43.html#ch43) |
| **Memmap** (memory-mapped file / 内存映射文件) | 进阶 | 把磁盘上的二进制数据映射成可按偏移随机读取的数组视图。 | 无需把全量 Token 数据读进内存，也能高效按样本取数。 | - | [22](site/ch18.html#ch18), [42](site/ch37.html#ch37) |
| **Requirement** (需求 / 用户场景) | 入门 | 说明用户、场景、目标与边界的可检查描述。 | 防止项目一开始就做错方向。 | - | [38](site/ch33.html#ch33), [39](site/ch34.html#ch34) |
| **Scope** (范围 / 不做清单) | 入门 | 本次项目承诺交付的内容以及明确不做的内容。 | 控制需求扩张，管理交付预期。 | - | [39](site/ch34.html#ch34) |
| **Acceptance Criteria** (验收标准 / 验收) | 核心 | 包含指标、阈值和测试条件的可检查完成标准。 | 把“感觉能用”变成可验证的交付判断。 | - | [38](site/ch33.html#ch33), [39](site/ch34.html#ch34) |
| **Architecture** (架构) | 入门 | 系统各模块的职责划分及它们之间的依赖关系设计。 | 让分工、接口和替换边界清楚。 | - | [38](site/ch33.html#ch33), [40](site/ch35.html#ch35) |
| **Layering** (分层) | 核心 | 把接口、业务、数据和基础设施职责分到不同层的设计方式。 | 降低 Coupling，让每层可以独立修改和测试。 | - | [40](site/ch35.html#ch35) |
| **Coupling** (耦合) | 核心 | 模块之间相互依赖、相互影响的程度。 | 帮助判断改动一个模块时会影响多少其他部分。 | - | [40](site/ch35.html#ch35) |
| **Interface** (接口) | 核心 | 模块或服务对外承诺的调用契约，包括输入、输出和错误约定。 | 让实现可以替换，让调用方可以稳定接入。 | - | [40](site/ch35.html#ch35), [46](site/ch41.html#ch41) |
| **Minimum Runnable** (最小可运行) | 核心 | 只保留一条端到端主路径、能够先跑通的最小系统版本。 | 先验证关键链路，再逐步增加功能。 | - | [41](site/ch36.html#ch36) |
| **Configuration** (配置) | 入门 | 控制模型、训练、数据和运行行为的键值集合。 | 让实验不改代码也能复现和调整。 | - | [41](site/ch36.html#ch36), [42](site/ch37.html#ch37) |
| **CLI Entrypoint** (命令行入口 / CLI) | 入门 | 让用户用一条命令启动训练、评估或服务的命令行入口。 | 降低使用门槛，并提供可脚本化的运行方式。 | - | [02](site/ch1.html#ch1), [41](site/ch36.html#ch36) |
| **Rollback** (回滚 / 回滚点) | 核心 | 发布或变更出现问题时，恢复到上一个可用版本或状态的操作。 | 限制故障影响范围，让系统可以安全迭代。 | - | [47](site/ch42.html#ch42), [48](site/ch43.html#ch43) |

## RAG、Agent 与安全

| 术语 | 级别 | 定义 | 作用 | 常见误解 | 章节 |
|---|---|---|---|---|---|
| **RAG** (检索增强生成 / Retrieval-Augmented Generation) | 核心 | 先从外部知识库检索证据，再让模型基于证据生成回答的架构。 | 补充模型知识、降低 Hallucination，并让答案可追溯。 | - | [32](site/ch27.html#ch27), [33](site/ch28.html#ch28), [38](site/ch33.html#ch33) |
| **Chunking** (切块 / 文档切块) | 核心 | 把长文档切成大小合适、可检索的文本片段。 | 平衡检索粒度、上下文长度和证据完整性。 | - | [33](site/ch28.html#ch28) |
| **Retrieval** (召回 / 检索) | 核心 | 根据用户问题从知识库中找出可能相关的候选片段。 | 为 RAG 缩小阅读范围并提供生成证据。 | - | [33](site/ch28.html#ch28) |
| **Rerank** (重排 / 重排序) | 核心 | 用更精细的模型对初步召回候选重新打分排序。 | 把最相关的片段排到前面，减少噪声证据。 | - | [33](site/ch28.html#ch28) |
| **Citation** (引用 / 来源引用) | 核心 | 在回答中标出所依据的文档片段或来源编号。 | 让读者可以核查答案，降低无依据生成的风险。 | - | [33](site/ch28.html#ch28) |
| **Vector Retrieval** (向量检索 / 向量召回) | 核心 | 用 Embedding 向量的相似度从向量库中检索相关片段。 | 支持按语义而不是只看关键词找候选证据。 | - | [14](site/ch12.html#ch12), [33](site/ch28.html#ch28) |
| **Agent** (智能体 / AI Agent) | 核心 | 让模型在“观察 → 决策 → 调用工具 → 再观察”的受控循环中完成任务的系统。 | 把模型能力接到查询、计算和外部操作上。 | - | [32](site/ch27.html#ch27), [34](site/ch29.html#ch29), [38](site/ch33.html#ch33) |
| **Tool Calling** (工具调用 / Function Calling) | 核心 | 模型输出结构化的工具名称和参数请求，由执行层校验后真正执行。 | 让模型可以查询、计算和操作外部系统。 | - | [19](site/ch16.html#ch16), [30](site/ch25.html#ch25), [34](site/ch29.html#ch29), [38](site/ch33.html#ch33) |
| **Tool Schema** (工具 Schema / 工具 Schema 定义) | 核心 | 描述工具名称、参数类型、枚举和必填项的结构化约定。 | 让模型生成合法调用，让执行层能严格校验。 | - | [34](site/ch29.html#ch29) |
| **ReAct** (ReAct 循环) | 核心 | 把推理步骤与工具动作交替进行的 Agent 循环范式。 | 让 Agent 边想边查边做，并根据观察结果调整下一步。 | - | [34](site/ch29.html#ch29) |
| **State Machine** (状态机) | 核心 | 用有限状态和合法迁移条件描述流程的模型。 | 限制 Agent 和控制面的非法跳转，保证流程可审计。 | - | [34](site/ch29.html#ch29), [47](site/ch42.html#ch42) |
| **Prompt Injection** (提示注入 / 提示词注入) | 核心 | 把恶意指令混进用户输入或外部文档，诱导模型违背原任务。 | 提醒系统把外部内容当作不可信数据，而不是高优先级指令。 | - | [31](site/ch26.html#ch26), [34](site/ch29.html#ch29), [35](site/ch30.html#ch30), [38](site/ch33.html#ch33) |
| **Guardrail** (护栏 / 输入护栏 / 输出护栏) | 核心 | 部署在输入、工具执行和输出层的规则、过滤与权限检查。 | 限制 Prompt Injection、越权和敏感信息泄露的破坏半径。 | - | [35](site/ch30.html#ch30), [38](site/ch33.html#ch33), [46](site/ch41.html#ch41) |
| **Red Teaming** (红队 / 红队测试) | 核心 | 主动模拟攻击者、寻找模型和系统绕过路径的测试活动。 | 在上线前发现 Guardrail 漏洞和越权风险。 | - | [35](site/ch30.html#ch30) |
| **Hallucination** (幻觉 / 模型幻觉) | 核心 | 模型生成看似合理但与事实或证据不符的内容。 | 提醒系统用检索、引用和人工核查降低事实错误。 | - | [29](site/ch24.html#ch24), [30](site/ch25.html#ch25), [31](site/ch26.html#ch26), [32](site/ch27.html#ch27), [33](site/ch28.html#ch28) |
| **Multimodal** (多模态 / 多模态模型) | 核心 | 同时处理文本、图像、音频等两种或多种模态信息的模型或任务。 | 让大模型不止能读写文字，还能理解视觉和语音输入。 | - | [30](site/ch25.html#ch25) |
