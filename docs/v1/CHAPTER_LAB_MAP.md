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
| `docs/v1/content/ch0.md` | 1 | 人工智能是什么：从程序到语言模型 | — |
| `docs/v1/content/ch1.md` | 2 | 第一次跑通：训练小模型生成一句话 | — |
| `docs/v1/content/ch2.md` | 3 | 向量（Vector）与相似度：怎样看有多像 | `labs/01_vector.py`（向量——把世界变成数字） |
| `docs/v1/content/ch3.md` | 4 | 矩阵（Matrix）与线性变换：一层网络怎样算 | `labs/02_matrix.py`（矩阵与线性变换——神经网络每层在做什么） |
| `docs/v1/content/ch4.md` | 5 | 梯度下降（Gradient Descent）：怎样找最低点 | `labs/03_gradient.py`（梯度——蒙着眼睛怎么走到山谷最低点）<br>`labs/22_optimizers.py`（梯度下降与优化器） |
| `docs/v1/content/ch5.md` | 6 | 概率与交叉熵（Cross-Entropy）：输出怎样当概率 | `labs/04_probability.py`（概率与交叉熵——模型输出为什么叫"概率"）<br>`labs/18_softmax.py`（Softmax 与概率） |
| `docs/v1/content/ch6.md` | 7 | 神经元（Neuron）：加权求和与激活 | `labs/05_neuron.py`（单个神经元——大模型最基本的计算单元） |
| `docs/v1/content/ch7.md` | 8 | 激活函数（Activation Function）：为什么需要非线性 | `labs/06_activation.py`（激活函数——给神经网络注入非线性） |
| `docs/v1/content/ch8.md` | 9 | 损失函数（Loss Function）：用数字衡量预测有多差 | `labs/07_loss_function.py`（损失函数——模型用什么标准衡量对错） |
| `docs/v1/content/ch9.md` | 10 | 反向传播（Backpropagation）：梯度怎样传回各层 | `labs/08_backprop.py`（反向传播——梯度是怎么算出来的） |
| `docs/v1/content/ch10.md` | 11 | 多层神经网络（MLP）：从单层到完整训练 | `labs/09_neural_network.py`（神经网络基础） |
| `docs/v1/content/ch10b.md` | 12 | 词元（Token）与分词器：文字怎样变成数字 | `labs/15_tokenizer.py`（Tokenizer——模型眼里的字） |
| `docs/v1/content/ch11.md` | 13 | N 元语法（N-gram）：只靠计数预测下一个词 | `labs/10_ngram.py`（N-gram 语言模型——大模型的祖先） |
| `docs/v1/content/ch12.md` | 14 | 词向量（Embedding）：意思怎样变成坐标 | `labs/11_word_embedding.py`（词向量——语义的空间表示） |
| `docs/v1/content/ch12b.md` | 15 | 前馈网络（FFN）：固定窗口预测下一个词 | `labs/17_ffnn_lm.py`（前馈神经网络语言模型——N-gram 之后的重要一步） |
| `docs/v1/content/ch13.md` | 16 | 循环神经网络（RNN）：让模型记住前文 | `labs/12_rnn_lstm.py`（RNN 与 LSTM——序列模型的演进） |
| `docs/v1/content/ch14.md` | 17 | 注意力机制（Attention）：每个词该关注谁 | `labs/13_attention.py`（注意力机制（Self-Attention））<br>`labs/19_multihead_attention.py`（多头注意力） |
| `docs/v1/content/ch15.md` | 18 | Transformer 架构：注意力怎样组成语言模型 | `labs/14_transformer.py`（Transformer 拆解——大模型的骨架）<br>`labs/20_residual_layernorm.py`（残差连接与 LayerNorm） |
| `docs/v1/content/ch16.md` | 19 | 分词器与字节对编码（BPE）：文字怎样切分 | `labs/15_tokenizer.py`（Tokenizer——模型眼里的字） |
| `docs/v1/content/ch17.md` | 20 | 编码器与解码器（Encoder/Decoder）：三种架构怎么分工 | `labs/16_encoder_decoder.py`（编码器与解码器——GPT 为什么只用解码器） |
| `docs/v1/content/ch17b.md` | 21 | 数据工程（Data Engineering）：数据质量决定模型上限 | `labs/34_data_pipeline.py`（数据管线） |
| `docs/v1/content/ch18.md` | 22 | 预训练（Pretraining）：先让模型学会预测下一词 | — |
| `docs/v1/content/ch18b.md` | 23 | 规模定律（Scaling Law）：参数、数据与算力怎么配 | — |
| `docs/v1/content/ch19.md` | 24 | 监督微调（SFT）：让模型学会听指令 | — |
| `docs/v1/content/ch20.md` | 25 | 偏好对齐（Alignment）：让回答符合人类偏好 | — |
| `docs/v1/content/ch21.md` | 26 | 推理与部署（Inference）：训练好的模型怎样服务 | `labs/21_sparse_attention.py`（稀疏注意力与 FlashAttention） |
| `docs/v1/content/ch22.md` | 27 | 显存优化（GPU Memory）：小显存怎样跑大模型 | — |
| `docs/v1/content/ch23.md` | 28 | 混合专家（MoE）与知识蒸馏：大模型怎样更省 | — |
| `docs/v1/content/ch24.md` | 29 | 语言模型四代演进：从计数到 Transformer | `labs/14_transformer.py`（Transformer 拆解——大模型的骨架） |
| `docs/v1/content/ch25.md` | 30 | 前沿与未来：大模型之后往哪里走 | — |
| `docs/v1/content/ch26.md` | 31 | 模型评估（Evaluation）：怎样判断模型好用 | `labs/23_evaluation.py`（评估与基准——准确率之外，还要看什么？） |
| `docs/v1/content/ch27.md` | 32 | 低秩微调（LoRA）：冻结原权重，只训练新增小矩阵 | `labs/24_lora.py`（LoRA——只训练一小块低秩增量） |
| `docs/v1/content/ch28.md` | 33 | 检索增强（RAG）：先找资料再让模型回答 | `labs/25_rag.py`（RAG——召回、重排、带引用生成） |
| `docs/v1/content/ch29.md` | 34 | 智能体（Agent）与工具：让模型学会动手 | `labs/26_tool_agent.py`（Agent 与工具调用——受控循环、schema、失败与权限） |
| `docs/v1/content/ch30.md` | 35 | 安全与对齐（Alignment）：防住提示注入与越权 | `labs/27_guardrails.py`（安全与护栏——输入、执行、输出三层） |
| `docs/v1/content/ch31.md` | 36 | 模型量化（Quantization）：用更低精度换更小显存 | `labs/28_quantization.py`（量化——更小的数字，换来什么误差？） |
| `docs/v1/content/ch32.md` | 37 | 长上下文（Context Window）：外推、滑窗与注意力成本 | `labs/29_long_context.py`（长上下文——位置、窗口与注意力预算） |
| `docs/v1/content/ch33.md` | 38 | 领域助手实战：把所学串成完整系统 | `labs/30_capstone.py`（Capstone——检索、工具、护栏、评估的最小闭环） |
| `docs/v1/content/ch34.md` | 39 | 需求与边界：先划清做什么不做什么 | `labs/31_requirements.py`（需求与边界） |
| `docs/v1/content/ch35.md` | 40 | 架构与分层：先定依赖再定目录 | `labs/32_architecture.py`（架构与分层） |
| `docs/v1/content/ch36.md` | 41 | 最小可运行（Minimum Runnable）：先跑通骨架 | `labs/33_minimal_runnable.py`（最小可运行） |
| `docs/v1/content/ch37.md` | 42 | 数据管线（Data Pipeline）：从文本到训练批次 | `labs/34_data_pipeline.py`（数据管线） |
| `docs/v1/content/ch38.md` | 43 | 训练内核：一次参数更新的七步 | `labs/35_training_core.py`（训练内核） |
| `docs/v1/content/ch39.md` | 44 | 检查点（Checkpoint）：断电能接着训练 | `labs/36_recovery.py`（可恢复性） |
| `docs/v1/content/ch40.md` | 45 | 评估与指标（Metrics）：先统一口径再看结论 | `labs/37_evaluation.py`（评估） |
| `docs/v1/content/ch41.md` | 46 | 推理服务（Inference Service）：把模型封装成接口 | `labs/38_serving.py`（服务化） |
| `docs/v1/content/ch42.md` | 47 | 控制面（Control Plane）：管理状态、准入与对账 | `labs/39_control_plane.py`（控制面） |
| `docs/v1/content/ch43.md` | 48 | 测试与发布：把能跑变成可交付 | `labs/40_release.py`（测试、门禁与发布） |
| `docs/v1/content/basics.md` | 49 | 基础卷：从向量到语言模型 | `labs/01_vector.py`（向量——把世界变成数字）<br>`labs/02_matrix.py`（矩阵与线性变换——神经网络每层在做什么）<br>`labs/03_gradient.py`（梯度——蒙着眼睛怎么走到山谷最低点）<br>`labs/04_probability.py`（概率与交叉熵——模型输出为什么叫"概率"）<br>`labs/05_neuron.py`（单个神经元——大模型最基本的计算单元）<br>`labs/06_activation.py`（激活函数——给神经网络注入非线性）<br>`labs/07_loss_function.py`（损失函数——模型用什么标准衡量对错）<br>`labs/08_backprop.py`（反向传播——梯度是怎么算出来的）<br>`labs/09_neural_network.py`（神经网络基础）<br>`labs/10_ngram.py`（N-gram 语言模型——大模型的祖先）<br>`labs/11_word_embedding.py`（词向量——语义的空间表示）<br>`labs/12_rnn_lstm.py`（RNN 与 LSTM——序列模型的演进）<br>`labs/17_ffnn_lm.py`（前馈神经网络语言模型——N-gram 之后的重要一步）<br>`labs/18_softmax.py`（Softmax 与概率）<br>`labs/22_optimizers.py`（梯度下降与优化器） |

## lab → 章节

| lab 文件 | 标题 | 教学顺序 | 首次出现 | 全部出现 |
|---|---|---:|---|---|
| `labs/01_vector.py` | 向量——把世界变成数字 | 1 | 第3章 · 向量（Vector）与相似度：怎样看有多像 | 第3章 · 向量（Vector）与相似度：怎样看有多像<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/02_matrix.py` | 矩阵与线性变换——神经网络每层在做什么 | 2 | 第4章 · 矩阵（Matrix）与线性变换：一层网络怎样算 | 第4章 · 矩阵（Matrix）与线性变换：一层网络怎样算<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/03_gradient.py` | 梯度——蒙着眼睛怎么走到山谷最低点 | 3 | 第5章 · 梯度下降（Gradient Descent）：怎样找最低点 | 第5章 · 梯度下降（Gradient Descent）：怎样找最低点<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/22_optimizers.py` | 梯度下降与优化器 | 4 | 第5章 · 梯度下降（Gradient Descent）：怎样找最低点 | 第5章 · 梯度下降（Gradient Descent）：怎样找最低点<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/04_probability.py` | 概率与交叉熵——模型输出为什么叫"概率" | 5 | 第6章 · 概率与交叉熵（Cross-Entropy）：输出怎样当概率 | 第6章 · 概率与交叉熵（Cross-Entropy）：输出怎样当概率<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/18_softmax.py` | Softmax 与概率 | 6 | 第6章 · 概率与交叉熵（Cross-Entropy）：输出怎样当概率 | 第6章 · 概率与交叉熵（Cross-Entropy）：输出怎样当概率<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/05_neuron.py` | 单个神经元——大模型最基本的计算单元 | 7 | 第7章 · 神经元（Neuron）：加权求和与激活 | 第7章 · 神经元（Neuron）：加权求和与激活<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/06_activation.py` | 激活函数——给神经网络注入非线性 | 8 | 第8章 · 激活函数（Activation Function）：为什么需要非线性 | 第8章 · 激活函数（Activation Function）：为什么需要非线性<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/07_loss_function.py` | 损失函数——模型用什么标准衡量对错 | 9 | 第9章 · 损失函数（Loss Function）：用数字衡量预测有多差 | 第9章 · 损失函数（Loss Function）：用数字衡量预测有多差<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/08_backprop.py` | 反向传播——梯度是怎么算出来的 | 10 | 第10章 · 反向传播（Backpropagation）：梯度怎样传回各层 | 第10章 · 反向传播（Backpropagation）：梯度怎样传回各层<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/09_neural_network.py` | 神经网络基础 | 11 | 第11章 · 多层神经网络（MLP）：从单层到完整训练 | 第11章 · 多层神经网络（MLP）：从单层到完整训练<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/10_ngram.py` | N-gram 语言模型——大模型的祖先 | 12 | 第13章 · N 元语法（N-gram）：只靠计数预测下一个词 | 第13章 · N 元语法（N-gram）：只靠计数预测下一个词<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/11_word_embedding.py` | 词向量——语义的空间表示 | 13 | 第14章 · 词向量（Embedding）：意思怎样变成坐标 | 第14章 · 词向量（Embedding）：意思怎样变成坐标<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/17_ffnn_lm.py` | 前馈神经网络语言模型——N-gram 之后的重要一步 | 14 | 第15章 · 前馈网络（FFN）：固定窗口预测下一个词 | 第15章 · 前馈网络（FFN）：固定窗口预测下一个词<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/12_rnn_lstm.py` | RNN 与 LSTM——序列模型的演进 | 15 | 第16章 · 循环神经网络（RNN）：让模型记住前文 | 第16章 · 循环神经网络（RNN）：让模型记住前文<br>第49章 · 基础卷：从向量到语言模型 |
| `labs/13_attention.py` | 注意力机制（Self-Attention） | 16 | 第17章 · 注意力机制（Attention）：每个词该关注谁 | 第17章 · 注意力机制（Attention）：每个词该关注谁 |
| `labs/19_multihead_attention.py` | 多头注意力 | 17 | 第17章 · 注意力机制（Attention）：每个词该关注谁 | 第17章 · 注意力机制（Attention）：每个词该关注谁 |
| `labs/14_transformer.py` | Transformer 拆解——大模型的骨架 | 18 | 第18章 · Transformer 架构：注意力怎样组成语言模型 | 第18章 · Transformer 架构：注意力怎样组成语言模型<br>第29章 · 语言模型四代演进：从计数到 Transformer |
| `labs/20_residual_layernorm.py` | 残差连接与 LayerNorm | 19 | 第18章 · Transformer 架构：注意力怎样组成语言模型 | 第18章 · Transformer 架构：注意力怎样组成语言模型 |
| `labs/15_tokenizer.py` | Tokenizer——模型眼里的字 | 20 | 第12章 · 词元（Token）与分词器：文字怎样变成数字 | 第12章 · 词元（Token）与分词器：文字怎样变成数字<br>第19章 · 分词器与字节对编码（BPE）：文字怎样切分 |
| `labs/16_encoder_decoder.py` | 编码器与解码器——GPT 为什么只用解码器 | 21 | 第20章 · 编码器与解码器（Encoder/Decoder）：三种架构怎么分工 | 第20章 · 编码器与解码器（Encoder/Decoder）：三种架构怎么分工 |
| `labs/21_sparse_attention.py` | 稀疏注意力与 FlashAttention | 22 | 第26章 · 推理与部署（Inference）：训练好的模型怎样服务 | 第26章 · 推理与部署（Inference）：训练好的模型怎样服务 |
| `labs/23_evaluation.py` | 评估与基准——准确率之外，还要看什么？ | 23 | 第31章 · 模型评估（Evaluation）：怎样判断模型好用 | 第31章 · 模型评估（Evaluation）：怎样判断模型好用 |
| `labs/24_lora.py` | LoRA——只训练一小块低秩增量 | 24 | 第32章 · 低秩微调（LoRA）：冻结原权重，只训练新增小矩阵 | 第32章 · 低秩微调（LoRA）：冻结原权重，只训练新增小矩阵 |
| `labs/25_rag.py` | RAG——召回、重排、带引用生成 | 25 | 第33章 · 检索增强（RAG）：先找资料再让模型回答 | 第33章 · 检索增强（RAG）：先找资料再让模型回答 |
| `labs/26_tool_agent.py` | Agent 与工具调用——受控循环、schema、失败与权限 | 26 | 第34章 · 智能体（Agent）与工具：让模型学会动手 | 第34章 · 智能体（Agent）与工具：让模型学会动手 |
| `labs/27_guardrails.py` | 安全与护栏——输入、执行、输出三层 | 27 | 第35章 · 安全与对齐（Alignment）：防住提示注入与越权 | 第35章 · 安全与对齐（Alignment）：防住提示注入与越权 |
| `labs/28_quantization.py` | 量化——更小的数字，换来什么误差？ | 28 | 第36章 · 模型量化（Quantization）：用更低精度换更小显存 | 第36章 · 模型量化（Quantization）：用更低精度换更小显存 |
| `labs/29_long_context.py` | 长上下文——位置、窗口与注意力预算 | 29 | 第37章 · 长上下文（Context Window）：外推、滑窗与注意力成本 | 第37章 · 长上下文（Context Window）：外推、滑窗与注意力成本 |
| `labs/30_capstone.py` | Capstone——检索、工具、护栏、评估的最小闭环 | 30 | 第38章 · 领域助手实战：把所学串成完整系统 | 第38章 · 领域助手实战：把所学串成完整系统 |
| `labs/31_requirements.py` | 需求与边界 | 31 | 第39章 · 需求与边界：先划清做什么不做什么 | 第39章 · 需求与边界：先划清做什么不做什么 |
| `labs/32_architecture.py` | 架构与分层 | 32 | 第40章 · 架构与分层：先定依赖再定目录 | 第40章 · 架构与分层：先定依赖再定目录 |
| `labs/33_minimal_runnable.py` | 最小可运行 | 33 | 第41章 · 最小可运行（Minimum Runnable）：先跑通骨架 | 第41章 · 最小可运行（Minimum Runnable）：先跑通骨架 |
| `labs/34_data_pipeline.py` | 数据管线 | 34 | 第21章 · 数据工程（Data Engineering）：数据质量决定模型上限 | 第21章 · 数据工程（Data Engineering）：数据质量决定模型上限<br>第42章 · 数据管线（Data Pipeline）：从文本到训练批次 |
| `labs/35_training_core.py` | 训练内核 | 35 | 第43章 · 训练内核：一次参数更新的七步 | 第43章 · 训练内核：一次参数更新的七步 |
| `labs/36_recovery.py` | 可恢复性 | 36 | 第44章 · 检查点（Checkpoint）：断电能接着训练 | 第44章 · 检查点（Checkpoint）：断电能接着训练 |
| `labs/37_evaluation.py` | 评估 | 37 | 第45章 · 评估与指标（Metrics）：先统一口径再看结论 | 第45章 · 评估与指标（Metrics）：先统一口径再看结论 |
| `labs/38_serving.py` | 服务化 | 38 | 第46章 · 推理服务（Inference Service）：把模型封装成接口 | 第46章 · 推理服务（Inference Service）：把模型封装成接口 |
| `labs/39_control_plane.py` | 控制面 | 39 | 第47章 · 控制面（Control Plane）：管理状态、准入与对账 | 第47章 · 控制面（Control Plane）：管理状态、准入与对账 |
| `labs/40_release.py` | 测试、门禁与发布 | 40 | 第48章 · 测试与发布：把能跑变成可交付 | 第48章 · 测试与发布：把能跑变成可交付 |
