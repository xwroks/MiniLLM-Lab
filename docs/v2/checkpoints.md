> 🌐 语言 / Language: **简体中文** · [English](checkpoints.en.md)

> 这不是考试，而是六次复习。每关 10–15 分钟：先合上书回答，再跑一个任务；答对 4/5 再前进，否则回到对应章节。

## 关卡 0：先定位起点

- 点积、梯度、softmax 还说不清：先读 [基础卷](site/basics.html#basic0) 或第 3–11 章。
- 能解释 attention 和 Q/K/V：可以从第 17 章开始，跳过前面的补课。
- 能独立写 CLI、配置和测试：可在第 22 章后进入第 39–48 章系统线；动手前先读第 31 章评估口径。
- 想先做应用：完成第 25–26 章后，先读第 31 章评估，再进入第 32–35 章（LoRA / RAG / Agent / 安全），最后做第 38 章领域助手 capstone。第 48 章工程交付 capstone 属于系统线，需先走完第 39–48 章。

## 关卡 1：基础与神经网络

**覆盖**：[第 3–11 章](site/ch2.html#ch2)、[基础卷](site/basics.html#basic0)。

1. 余弦相似度为什么不受向量整体放大的影响？
2. `nn.Linear(4, 3)` 有多少个参数？写出形状。
3. 梯度指向损失上升还是下降的方向？更新时为什么要取负号？
4. softmax 计算前为什么要减去最大值？
5. 单层感知机为什么分不开 XOR？

<details>
<summary>参考要点</summary>
<ol>
<li>余弦只比较夹角；向量放大只改变模长，不改变方向。</li>
<li>4×3 权重加 3 个偏置，共 15 个；输入 [B,4]，输出 [B,3]。</li>
<li>梯度指向上升方向；参数更新沿负梯度走，才是下降。</li>
<li>防止指数溢出，同时不改变 softmax 的结果。</li>
<li>XOR 不是线性可分；单层感知机只能画一条直线。</li>
</ol>
</details>

**任务**：运行 `uv run python labs/05_neuron.py`，手算一遍 `z = w·x + b`，再对照脚本输出。  
**过关**：5 题至少对 4 题；能解释 `z`、激活和输出三者的关系。

## 关卡 2：语言模型

**覆盖**：[第 13–16 章](site/ch11.html#ch11)。

1. bigram 的 `P(吃 | 喜欢)` 是怎么数出来的？
2. 加一平滑解决了什么问题，代价是什么？
3. 为什么 perplexity 不能跨词表直接比较？
4. Embedding 层本质上在做什么？同一个 token id 为什么总是同一个向量？
5. RNN 训练为什么难以并行？

<details>
<summary>参考要点</summary>
<ol>
<li>统计语料中「喜欢」后面接「吃」的次数，除以「喜欢」出现的次数。</li>
<li>避免未出现组合概率为 0；代价是给未观测组合分配了概率，词表大时平滑项会稀释。</li>
<li>PPL 依赖词表和分词方式；词表不同，分母与序列长度都不同。</li>
<li>按 token id 查表；同一个 id 指向同一行参数，训练更新这一行。</li>
<li>第 t 步依赖第 t−1 步的隐藏状态，时间步必须串行。</li>
</ol>
</details>

**任务**：运行 `uv run python labs/10_ngram.py` 和 `uv run python labs/11_word_embedding.py`，记录一处概率与一次向量更新。  
**过关**：能说出「统计 → 连续表示 → 序列模型」各自的局限。

## 关卡 3：Transformer 与分词

**覆盖**：[第 17–20 章](site/ch14.html#ch14)。

1. Q、K、V 分别回答什么问题？
2. 因果掩码为什么必须在 softmax 之前应用？
3. 多头注意力相比单头多了什么能力？代价是什么？
4. BPE 为什么能兼顾常见词和罕见词？
5. 编码器和解码器的注意力掩码有什么不同？

<details>
<summary>参考要点</summary>
<ol>
<li>Q 是当前位置要查什么，K 是其他位置提供什么索引，V 是被汇总的内容。</li>
<li>掩码要把未来位置的分数置为 −∞，softmax 后权重才是 0；在 softmax 之后置零会破坏归一化。</li>
<li>多个子空间并行观察不同关系；代价是投影、显存和多头调度开销。</li>
<li>高频片段合成一个 token，罕见词退回更小单元，避免整词表爆炸。</li>
<li>编码器可看全序列；解码器只能看已生成前缀，并用因果掩码。</li>
</ol>
</details>

**任务**：运行 `uv run python labs/13_attention.py`，把序列长度改大，观察注意力矩阵和计算量如何变化。  
**过关**：能画出注意力一条数据流，并说明 O(n²) 来自哪里。

## 关卡 4：数据、预训练与对齐

**覆盖**：[第 21–25 章](site/ch17b.html#ch17b)。

1. 为什么去重必须发生在 train/val 划分之前？
2. 预训练为什么输入 `tokens[:-1]`、标签 `tokens[1:]`？
3. SFT 为什么只对 assistant 段算 loss？
4. 规模定律的 `C ≈ 6ND` 和「每参数约 20 token」分别意味着什么？
5. DPO 的 margin 为什么要把策略模型和参考模型一起算？

<details>
<summary>参考要点</summary>
<ol>
<li>先去划分再去做重，会让同一内容同时进入训练和验证，验证泄漏。</li>
<li>这是下一个 token 预测：位置 i 的输入预测位置 i+1 的标签。</li>
<li>模型要学「怎么回答」，不是复述问题；prompt 段 label 置 −100。</li>
<li>`C ≈ 6ND` 是训练算力粗算；每参数约 20 token 是 compute-optimal 的经验配比，不是精确定律。</li>
<li>DPO 比的是相对参考模型的概率提升；只有参考模型在，才能定义「相对变好」。</li>
</ol>
</details>

**任务**：运行 `uv run python labs/34_data_pipeline.py`，改一次 shuffle 种子，观察训练样本顺序、padding 比例与数据指纹是否变化。验证集划分由 `MiniLLM-Lab prepare` 按内容哈希决定，需查看 manifest，本 lab 不演示该步骤。  
**过关**：能分别解释数据、预训练、SFT、DPO 各自改变了什么分布。

## 关卡 5：推理、评估与应用

**覆盖**：[第 26–28、31–37 章](site/ch21.html#ch21)。

1. KV Cache 省的是哪一部分计算？为什么不能把预填充的 O(n²) 变成 O(n)？
2. 4bit 量化为什么会让普通权重被压到同一格点？
3. RAG 中召回和重排各用什么模型，为什么重排只能在候选里挑？
4. Agent 的三个终止条件是什么？
5. benchmark 分数为什么不能直接代表可用性？

<details>
<summary>参考要点</summary>
<ol>
<li>省的是历史 token 的重复 K/V 计算；预填充仍要算当前序列的两两注意力。</li>
<li>离群值把 scale 撑大，4bit 只有 16 个格点，普通权重落在同一格。</li>
<li>召回常用双塔/向量相似度，重排用交叉编码器；重排没有新候选，召不回就救不回。</li>
<li>max_steps、重复检测、超时；任一成立就停。</li>
<li>榜单可能污染、过拟合格式，也与真实任务的分布、延迟、成本和安全不同。</li>
</ol>
</details>

**任务**：运行 `uv run python labs/25_rag.py`，故意删掉正确文档，观察重排是否还能救回来。  
**过关**：能按「检索 → 重排 → 生成 → 护栏」定位一个失败样本。

## 关卡 6：系统工程与发布

**覆盖**：[第 39–48 章](site/ch34.html#ch34)。

1. 为什么依赖只能单向？反向 import 会带来什么具体问题？
2. 「最小可运行」为什么先做假训练？它能验证什么、不能验证什么？
3. 一个可恢复 checkpoint 至少包含哪五件套？
4. 推理服务为什么要把 422、429、500 分开？
5. 发布时「三件事必须同时发生」指什么？

<details>
<summary>参考要点</summary>
<ol>
<li>反向依赖会形成循环，底层无法单独导入，单测被迫加载整个训练栈。</li>
<li>先验证参数、配置、日志、退出码和异常路径；不能验证梯度、显存和数值正确性。</li>
<li>模型参数、优化器状态、调度器、RNG、数据位置；再加上指纹与原子写。</li>
<li>422 是请求/参数错误，429 是准入/容量，500 是服务自身故障；不同错误要不同重试策略。</li>
<li>测试通过、门禁通过、版本与标签同时落下；缺一项历史就对不上。</li>
</ol>
</details>

**任务**：运行 `uv run python docs/build/examples/step03_cli.py train --steps 5`，检查退出码和输出。  
**过关**：能把一次失败按「入口 / 应用 / 底层」归因，并写出一个可复现判据。

## 怎么用这六关

- **一次只做一关**：先合书回答，再展开参考要点；不要边看答案边点头。
- **任务必须跑**：每关都有一个可运行任务，输出是比「看懂了」更可靠的证据。
- **间隔复习**：完成第 3 关后回看第 1 关，完成第 6 关后回看第 3、5 关。
- **不过关就回链**：答错 2 题以上，回到对应章节的「常见错误」和练习，不要继续堆进度。

关卡是自检工具，不是分数排名。真正的目标是：过一段时间再问，你还能把因果链讲清楚。

## 我的六关得分

<div class="checkpoint-dashboard" id="checkpointDashboard">
<p style="margin:0 0 10px">每关 0–5 分；分数只保存在本机浏览器，不上传。总分建议达到 24/30 再进入第 38 章领域助手 capstone；第 48 章工程交付 capstone 另需走完系统线。</p>
<div style="display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:10px;margin:12px 0">
  <label>关卡 1 基础 <input type="number" min="0" max="5" id="gateScore1" data-gate="1" style="width:64px;margin-left:6px"></label>
  <label>关卡 2 语言模型 <input type="number" min="0" max="5" id="gateScore2" data-gate="2" style="width:64px;margin-left:6px"></label>
  <label>关卡 3 Transformer <input type="number" min="0" max="5" id="gateScore3" data-gate="3" style="width:64px;margin-left:6px"></label>
  <label>关卡 4 训练对齐 <input type="number" min="0" max="5" id="gateScore4" data-gate="4" style="width:64px;margin-left:6px"></label>
  <label>关卡 5 推理应用 <input type="number" min="0" max="5" id="gateScore5" data-gate="5" style="width:64px;margin-left:6px"></label>
  <label>关卡 6 系统工程 <input type="number" min="0" max="5" id="gateScore6" data-gate="6" style="width:64px;margin-left:6px"></label>
</div>
<button type="button" id="saveCheckpointScores" style="padding:6px 12px;border-radius:8px;border:1px solid #8B5CF6;background:#EDE9FE;color:#4F46E5;cursor:pointer">保存本机得分</button>
<span id="checkpointTotal" style="margin-left:12px;font-weight:700">总分 0 / 30</span>
<p id="checkpointAdvice" class="tut-note" style="margin-top:10px"></p>
</div>
<script>
(function () {
  var key = 'miniLLM-v2-gates';
  var inputs = Array.prototype.slice.call(document.querySelectorAll('#checkpointDashboard input[data-gate]'));
  var totalEl = document.getElementById('checkpointTotal');
  var adviceEl = document.getElementById('checkpointAdvice');
  function values() {
    return inputs.map(function (input) { return Math.max(0, Math.min(5, Number(input.value) || 0)); });
  }
  function render() {
    var vals = values();
    var total = vals.reduce(function (a, b) { return a + b; }, 0);
    totalEl.textContent = '总分 ' + total + ' / 30';
    var weak = [];
    vals.forEach(function (v, i) { if (v < 4) weak.push(i + 1); });
    adviceEl.textContent = weak.length
      ? '建议回看关卡 ' + weak.join('、') + ' 对应章节，再进入第 38 章 capstone。'
      : '六关都达到 4 分以上，可以进入第 38 章 capstone；第 48 章还需完成系统线。';
  }
  try {
    var saved = JSON.parse(localStorage.getItem(key) || '[]');
    inputs.forEach(function (input, i) { if (saved[i] != null) input.value = saved[i]; });
  } catch (e) {}
  inputs.forEach(function (input) { input.addEventListener('input', render); });
  document.getElementById('saveCheckpointScores').addEventListener('click', function () {
    try { localStorage.setItem(key, JSON.stringify(values())); } catch (e) {}
    render();
  });
  render();
})();
</script>
