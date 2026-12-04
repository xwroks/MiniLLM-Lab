# 章节与实验路由

> 本文件由 `scripts/generate_lab_route.py` 生成，请勿手工编辑。
> 源文件的 `id` 是稳定标识；页面的 `number` 才是显示章号，
> `labs/` 的文件编号也不等于教学顺序。

## 编号规则

- 章节源文件按 `id` 命名，发布后不改名：例如 `ch10.md` 显示为第 11 章，
  `ch10b.md` 显示为第 12 章，`ch11.md` 显示为第 13 章。
- lab 文件编号是历史 ID，不等于章节号：例如 `labs/10_ngram.py` 用于第 13 章，
  `labs/17_ffnn_lm.py` 用于第 15 章。
- 学习顺序以 `guide_order` 为准，完整路线见 [`docs/guide.md`](../guide.md)。

## 章节 → lab

| 源文件 | 显示章号 | 标题 | 本章 lab |
|---|---|---|---|
| `docs/v2/content/ch0.md` | 1 | AI 是什么 | — |
| `docs/v2/content/ch1.md` | 2 | 第一次跑通全流程 | — |
| `docs/v2/content/ch2.md` | 3 | 向量与相似度 | `labs/01_vector.py`（向量——把世界变成数字） |
| `docs/v2/content/ch3.md` | 4 | 矩阵与线性变换 | `labs/02_matrix.py`（矩阵与线性变换——神经网络每层在做什么） |
| `docs/v2/content/ch4.md` | 5 | 梯度与梯度下降 | `labs/03_gradient.py`（梯度——蒙着眼睛怎么走到山谷最低点）<br>`labs/22_optimizers.py`（梯度下降与优化器） |
| `docs/v2/content/ch5.md` | 6 | 概率与交叉熵 | `labs/04_probability.py`（概率与交叉熵——模型输出为什么叫"概率"）<br>`labs/18_softmax.py`（Softmax 与概率） |
| `docs/v2/content/ch6.md` | 7 | 单个神经元 | `labs/05_neuron.py`（单个神经元——大模型最基本的计算单元） |
| `docs/v2/content/ch7.md` | 8 | 激活函数 | `labs/06_activation.py`（激活函数——给神经网络注入非线性） |
| `docs/v2/content/ch8.md` | 9 | 损失函数 | `labs/07_loss_function.py`（损失函数——模型用什么标准衡量对错） |
| `docs/v2/content/ch9.md` | 10 | 反向传播 | `labs/08_backprop.py`（反向传播——梯度是怎么算出来的） |
| `docs/v2/content/ch10.md` | 11 | 完整神经网络 | `labs/09_neural_network.py`（神经网络基础） |
| `docs/v2/content/ch10b.md` | 12 | Token 与分词 | `labs/15_tokenizer.py`（Tokenizer——模型眼里的字） |
| `docs/v2/content/ch11.md` | 13 | N-gram 语言模型 | `labs/10_ngram.py`（N-gram 语言模型——大模型的祖先） |
| `docs/v2/content/ch12.md` | 14 | 词向量（Embedding） | `labs/11_word_embedding.py`（词向量——语义的空间表示） |
| `docs/v2/content/ch12b.md` | 15 | 前馈语言模型 | `labs/17_ffnn_lm.py`（前馈神经网络语言模型——N-gram 之后的重要一步） |
| `docs/v2/content/ch13.md` | 16 | RNN 与 LSTM | `labs/12_rnn_lstm.py`（RNN 与 LSTM——序列模型的演进） |
| `docs/v2/content/ch14.md` | 17 | 注意力机制 | `labs/13_attention.py`（注意力机制（Self-Attention））<br>`labs/19_multihead_attention.py`（多头注意力） |
| `docs/v2/content/ch15.md` | 18 | Transformer 架构 | `labs/14_transformer.py`（Transformer 拆解——大模型的骨架）<br>`labs/20_residual_layernorm.py`（残差连接与 LayerNorm） |
| `docs/v2/content/ch16.md` | 19 | 分词器与词表 | `labs/15_tokenizer.py`（Tokenizer——模型眼里的字） |
| `docs/v2/content/ch17.md` | 20 | 编码器与解码器 | `labs/16_encoder_decoder.py`（编码器与解码器——GPT 为什么只用解码器） |
| `docs/v2/content/ch17b.md` | 21 | 数据工程 | `labs/34_data_pipeline.py`（数据管线） |
| `docs/v2/content/ch18.md` | 22 | 预训练 Pretrain | — |
| `docs/v2/content/ch18b.md` | 23 | 规模定律 | — |
| `docs/v2/content/ch19.md` | 24 | 监督微调 SFT | — |
| `docs/v2/content/ch20.md` | 25 | 偏好对齐 DPO | — |
| `docs/v2/content/ch21.md` | 26 | 推理与部署 | `labs/21_sparse_attention.py`（稀疏注意力与 FlashAttention） |
| `docs/v2/content/ch22.md` | 27 | 显存优化 | — |
| `docs/v2/content/ch23.md` | 28 | 混合专家 MoE 与蒸馏 | — |
| `docs/v2/content/ch24.md` | 29 | 四代语言模型串讲 | `labs/14_transformer.py`（Transformer 拆解——大模型的骨架） |
| `docs/v2/content/ch25.md` | 30 | 前沿与未来 | — |
| `docs/v2/content/ch26.md` | 31 | 评估与基准 | `labs/23_evaluation.py`（评估与基准——准确率之外，还要看什么？） |
| `docs/v2/content/ch27.md` | 32 | LoRA 与高效微调 | `labs/24_lora.py`（LoRA——只训练一小块低秩增量） |
| `docs/v2/content/ch28.md` | 33 | RAG 与向量检索 | `labs/25_rag.py`（RAG——召回、重排、带引用生成） |
| `docs/v2/content/ch29.md` | 34 | Agent 与工具调用 | `labs/26_tool_agent.py`（Agent 与工具调用——受控循环、schema、失败与权限） |
| `docs/v2/content/ch30.md` | 35 | 安全与对齐 | `labs/27_guardrails.py`（安全与护栏——输入、执行、输出三层） |
| `docs/v2/content/ch31.md` | 36 | 量化与低比特推理 | `labs/28_quantization.py`（量化——更小的数字，换来什么误差？） |
| `docs/v2/content/ch32.md` | 37 | 长上下文与位置外推 | `labs/29_long_context.py`（长上下文——位置、窗口与注意力预算） |
| `docs/v2/content/ch33.md` | 38 | 领域助手实战 | `labs/30_capstone.py`（Capstone——检索、工具、护栏、评估的最小闭环） |
| `docs/v2/content/ch34.md` | 39 | 需求与边界 | `labs/31_requirements.py`（需求与边界） |
| `docs/v2/content/ch35.md` | 40 | 架构与分层 | `labs/32_architecture.py`（架构与分层） |
| `docs/v2/content/ch36.md` | 41 | 最小可运行 | `labs/33_minimal_runnable.py`（最小可运行） |
| `docs/v2/content/ch37.md` | 42 | 数据管线 | `labs/34_data_pipeline.py`（数据管线） |
| `docs/v2/content/ch38.md` | 43 | 训练内核 | `labs/35_training_core.py`（训练内核） |
| `docs/v2/content/ch39.md` | 44 | 检查点与恢复 | `labs/36_recovery.py`（可恢复性） |
| `docs/v2/content/ch40.md` | 45 | 评估与指标 | `labs/37_evaluation.py`（评估） |
| `docs/v2/content/ch41.md` | 46 | 推理服务 | `labs/38_serving.py`（服务化） |
| `docs/v2/content/ch42.md` | 47 | 控制面 | `labs/39_control_plane.py`（控制面） |
| `docs/v2/content/ch43.md` | 48 | 测试与发布 | `labs/40_release.py`（测试、门禁与发布） |
| `docs/v2/content/basics.md` | 49 | 基础卷 | `labs/01_vector.py`（向量——把世界变成数字）<br>`labs/02_matrix.py`（矩阵与线性变换——神经网络每层在做什么）<br>`labs/03_gradient.py`（梯度——蒙着眼睛怎么走到山谷最低点）<br>`labs/04_probability.py`（概率与交叉熵——模型输出为什么叫"概率"）<br>`labs/05_neuron.py`（单个神经元——大模型最基本的计算单元）<br>`labs/06_activation.py`（激活函数——给神经网络注入非线性）<br>`labs/07_loss_function.py`（损失函数——模型用什么标准衡量对错）<br>`labs/08_backprop.py`（反向传播——梯度是怎么算出来的）<br>`labs/09_neural_network.py`（神经网络基础）<br>`labs/10_ngram.py`（N-gram 语言模型——大模型的祖先）<br>`labs/11_word_embedding.py`（词向量——语义的空间表示）<br>`labs/12_rnn_lstm.py`（RNN 与 LSTM——序列模型的演进）<br>`labs/17_ffnn_lm.py`（前馈神经网络语言模型——N-gram 之后的重要一步）<br>`labs/18_softmax.py`（Softmax 与概率）<br>`labs/22_optimizers.py`（梯度下降与优化器） |

## lab → 章节

| lab 文件 | 标题 | 教学顺序 | 首次出现 | 全部出现 |
|---|---|---:|---|---|
| `labs/01_vector.py` | 向量——把世界变成数字 | 1 | 第3章 · 向量与相似度 | 第3章 · 向量与相似度<br>第49章 · 基础卷 |
| `labs/02_matrix.py` | 矩阵与线性变换——神经网络每层在做什么 | 2 | 第4章 · 矩阵与线性变换 | 第4章 · 矩阵与线性变换<br>第49章 · 基础卷 |
| `labs/03_gradient.py` | 梯度——蒙着眼睛怎么走到山谷最低点 | 3 | 第5章 · 梯度与梯度下降 | 第5章 · 梯度与梯度下降<br>第49章 · 基础卷 |
| `labs/22_optimizers.py` | 梯度下降与优化器 | 4 | 第5章 · 梯度与梯度下降 | 第5章 · 梯度与梯度下降<br>第49章 · 基础卷 |
| `labs/04_probability.py` | 概率与交叉熵——模型输出为什么叫"概率" | 5 | 第6章 · 概率与交叉熵 | 第6章 · 概率与交叉熵<br>第49章 · 基础卷 |
| `labs/18_softmax.py` | Softmax 与概率 | 6 | 第6章 · 概率与交叉熵 | 第6章 · 概率与交叉熵<br>第49章 · 基础卷 |
| `labs/05_neuron.py` | 单个神经元——大模型最基本的计算单元 | 7 | 第7章 · 单个神经元 | 第7章 · 单个神经元<br>第49章 · 基础卷 |
| `labs/06_activation.py` | 激活函数——给神经网络注入非线性 | 8 | 第8章 · 激活函数 | 第8章 · 激活函数<br>第49章 · 基础卷 |
| `labs/07_loss_function.py` | 损失函数——模型用什么标准衡量对错 | 9 | 第9章 · 损失函数 | 第9章 · 损失函数<br>第49章 · 基础卷 |
| `labs/08_backprop.py` | 反向传播——梯度是怎么算出来的 | 10 | 第10章 · 反向传播 | 第10章 · 反向传播<br>第49章 · 基础卷 |
| `labs/09_neural_network.py` | 神经网络基础 | 11 | 第11章 · 完整神经网络 | 第11章 · 完整神经网络<br>第49章 · 基础卷 |
| `labs/10_ngram.py` | N-gram 语言模型——大模型的祖先 | 12 | 第13章 · N-gram 语言模型 | 第13章 · N-gram 语言模型<br>第49章 · 基础卷 |
| `labs/11_word_embedding.py` | 词向量——语义的空间表示 | 13 | 第14章 · 词向量（Embedding） | 第14章 · 词向量（Embedding）<br>第49章 · 基础卷 |
| `labs/17_ffnn_lm.py` | 前馈神经网络语言模型——N-gram 之后的重要一步 | 14 | 第15章 · 前馈语言模型 | 第15章 · 前馈语言模型<br>第49章 · 基础卷 |
| `labs/12_rnn_lstm.py` | RNN 与 LSTM——序列模型的演进 | 15 | 第16章 · RNN 与 LSTM | 第16章 · RNN 与 LSTM<br>第49章 · 基础卷 |
| `labs/13_attention.py` | 注意力机制（Self-Attention） | 16 | 第17章 · 注意力机制 | 第17章 · 注意力机制 |
| `labs/19_multihead_attention.py` | 多头注意力 | 17 | 第17章 · 注意力机制 | 第17章 · 注意力机制 |
| `labs/14_transformer.py` | Transformer 拆解——大模型的骨架 | 18 | 第18章 · Transformer 架构 | 第18章 · Transformer 架构<br>第29章 · 四代语言模型串讲 |
| `labs/20_residual_layernorm.py` | 残差连接与 LayerNorm | 19 | 第18章 · Transformer 架构 | 第18章 · Transformer 架构 |
| `labs/15_tokenizer.py` | Tokenizer——模型眼里的字 | 20 | 第12章 · Token 与分词 | 第12章 · Token 与分词<br>第19章 · 分词器与词表 |
| `labs/16_encoder_decoder.py` | 编码器与解码器——GPT 为什么只用解码器 | 21 | 第20章 · 编码器与解码器 | 第20章 · 编码器与解码器 |
| `labs/21_sparse_attention.py` | 稀疏注意力与 FlashAttention | 22 | 第26章 · 推理与部署 | 第26章 · 推理与部署 |
| `labs/23_evaluation.py` | 评估与基准——准确率之外，还要看什么？ | 23 | 第31章 · 评估与基准 | 第31章 · 评估与基准 |
| `labs/24_lora.py` | LoRA——只训练一小块低秩增量 | 24 | 第32章 · LoRA 与高效微调 | 第32章 · LoRA 与高效微调 |
| `labs/25_rag.py` | RAG——召回、重排、带引用生成 | 25 | 第33章 · RAG 与向量检索 | 第33章 · RAG 与向量检索 |
| `labs/26_tool_agent.py` | Agent 与工具调用——受控循环、schema、失败与权限 | 26 | 第34章 · Agent 与工具调用 | 第34章 · Agent 与工具调用 |
| `labs/27_guardrails.py` | 安全与护栏——输入、执行、输出三层 | 27 | 第35章 · 安全与对齐 | 第35章 · 安全与对齐 |
| `labs/28_quantization.py` | 量化——更小的数字，换来什么误差？ | 28 | 第36章 · 量化与低比特推理 | 第36章 · 量化与低比特推理 |
| `labs/29_long_context.py` | 长上下文——位置、窗口与注意力预算 | 29 | 第37章 · 长上下文与位置外推 | 第37章 · 长上下文与位置外推 |
| `labs/30_capstone.py` | Capstone——检索、工具、护栏、评估的最小闭环 | 30 | 第38章 · 领域助手实战 | 第38章 · 领域助手实战 |
| `labs/31_requirements.py` | 需求与边界 | 31 | 第39章 · 需求与边界 | 第39章 · 需求与边界 |
| `labs/32_architecture.py` | 架构与分层 | 32 | 第40章 · 架构与分层 | 第40章 · 架构与分层 |
| `labs/33_minimal_runnable.py` | 最小可运行 | 33 | 第41章 · 最小可运行 | 第41章 · 最小可运行 |
| `labs/34_data_pipeline.py` | 数据管线 | 34 | 第21章 · 数据工程 | 第21章 · 数据工程<br>第42章 · 数据管线 |
| `labs/35_training_core.py` | 训练内核 | 35 | 第43章 · 训练内核 | 第43章 · 训练内核 |
| `labs/36_recovery.py` | 可恢复性 | 36 | 第44章 · 检查点与恢复 | 第44章 · 检查点与恢复 |
| `labs/37_evaluation.py` | 评估 | 37 | 第45章 · 评估与指标 | 第45章 · 评估与指标 |
| `labs/38_serving.py` | 服务化 | 38 | 第46章 · 推理服务 | 第46章 · 推理服务 |
| `labs/39_control_plane.py` | 控制面 | 39 | 第47章 · 控制面 | 第47章 · 控制面 |
| `labs/40_release.py` | 测试、门禁与发布 | 40 | 第48章 · 测试与发布 | 第48章 · 测试与发布 |
