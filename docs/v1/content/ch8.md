---
id: ch8
order: 8
number: '09'
section: 神经网络
title: 损失函数（Loss Function）：用数字衡量预测有多差
nav_title: 损失函数：衡量差距
subtitle: 用 MSE 与交叉熵衡量错得多离谱
level: 核心
path: 主线
math_level: 3
code_level: 2
visual_min: 3
practice_min: 3
archetype: concept
duration: 20
prereq:
- ch7
objectives:
- 能按任务选Loss：回归用MSE，分类用Cross-Entropy
- 能解释为什么「自信且错误」会被重罚
- 能说清标签平滑改了什么、代价是什么
objective_exercises:
- [1,4]
- [2]
- [3]

labs:
- labs/07_loss_function.py
commands:
- uv run python labs/07_loss_function.py
format: markdown---

<div class="callout callout-tip">
<div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic8">基础卷 8：Loss与Backpropagation</a>，理解误差怎么传回去再回来。</p>
        </div>

        
### 开场问题

        
神经网络预测了一个结果，和真实答案有差距。但「差距」是模糊的——差多少算好？怎么告诉模型「你这次错得很离谱，下次要改」？我们需要一个明确的数字，来衡量预测的好坏，并且这个数字要能指导Gradient Descent优化参数。

        
### 最小方案：直接算差值

        
最朴素的想法：预测值减真实值，取绝对值。比如预测价格105元，真实100元，差5元——这是**单个样本的绝对误差**；对多个样本取平均才是 MAE（平均绝对误差）。

        
### 发现不足：尖点不可导，大错误惩罚太轻

        
MAE 有两个问题：第一，绝对值在 0 点不可导。工程上可以用**Subgradient**（例如把 0 点的导数取 0）继续优化，但尖点附近的更新不如平滑Loss稳定；第二，对大错误的惩罚不够——差10和差100，MAE只是10倍，但实际影响可能远大于10倍。我们希望「大错特错」时模型能收到强烈信号。

        
### 迭代：均方误差（MSE）

        
把差值平方再取平均：`MSE = (预测-真实)² 的平均`。平方有两个好处：第一，处处可导（包括 0 点），Gradient Descent友好；第二，大错误被放大——差10是100，差100是10000，惩罚力度按平方增长。回归任务（预测数值）常用MSE。

        
### 分类任务：交叉熵损失（Cross-Entropy Loss）

        
但大模型是分类任务——从Vocabulary里选一个词。<a href="ch5.html">第 6 章</a>讲过，模型输出的是每个词的概率，我们用**Cross-Entropy Loss**：Loss = -log(正确答案的概率)。

<div class="callout callout-tip">
<div class="callout-title">为什么分类不用MSE</div>
          <p style="margin:0">MSE假设误差服从高斯分布，适合回归。分类任务的输出是概率分布，误差服从多项分布，Cross-Entropy是对应的最大似然估计。用MSE训练分类模型，Gradient会很小，收敛很慢。</p>
        </div>

<figure class="chart-figure" data-chart="loss-curves" data-fallback="../diagrams/loss-curves.svg">
  <div class="chart-stage" role="img" aria-label="Cross-Entropy、MAE、MSE 随正确类概率 p 的变化"></div>
  <noscript><img src="../diagrams/loss-curves.svg" alt="Cross-Entropy、MAE、MSE 随正确类概率变化的对比曲线"></noscript>
  <figcaption>图 9-1　三种Loss随正确类概率 p 的变化。p=0.01 时Cross-Entropy 4.61，MAE 0.99、MSE 0.98——自信且错误会被重罚。</figcaption>
</figure>
        

        
### 常见损失函数（Loss）一览

<div class="table-wrap">
<table>
            <colgroup><col style="width:25%"><col style="width:35%"><col style="width:40%"></colgroup>
            <thead><tr><th>Loss 函数</th><th>适用场景</th><th>特点</th></tr></thead>
            <tbody>
              <tr><td>MSE MSE</td><td>回归（预测数值）</td><td>大错误惩罚重，处处可导</td></tr>
              <tr><td>MAE 平均绝对误差</td><td>回归，对异常值鲁棒</td><td>0点不可导（可用 Subgradient），大错误惩罚线性</td></tr>
              <tr><td>Cross-Entropy</td><td>分类（大模型主流）</td><td>概率分布的自然距离，Gradient形式简单</td></tr>
              <tr><td>对比Loss</td><td>Embedding学习</td><td>让相似的靠近，不相似的远离</td></tr>
              <tr><td>DPOLoss</td><td>Alignment</td><td>直接用Preference Pair优化，不需要训练Reward Model</td></tr>
            </tbody>
          </table>
        </div>

        
### 损失函数与梯度下降的关系

        
Loss 函数是「目标」——我们要最小化它。Gradient Descent是「方法」——算Loss对每个参数的Gradient，往反方向走。两者配合：前向传播算Loss，Backpropagation算Gradient，Optimizer更新参数。Loss 函数选得好不好，直接决定模型能不能学好。

### 为什么损失函数必须可导

Gradient Descent要沿导数走，所以Loss 函数必须对参数可导——这就是为什么分类任务不用「预测对了几个」这种离散计数：它要么对要么错，导数处处为 0，模型不知道该往哪改。Cross-Entropy把「正确类的概率」平滑地映射成一个连续值，概率偏离正确方向一点点，Loss 就变大一点点，Gradient才有方向。MSE 处处可导，MAE 除 0 点外可导（0 点可用 Subgradient），二者都是「错得多离谱」的可导代理，而不是最终业务指标本身。

        
### 标签平滑：别让模型太自信

Cross-Entropy会鼓励模型把正确类概率推到 1——只要训练得够久，模型会对每个样本都「押满」。但真实数据里有标注噪声，过度自信会让模型在遇到难样本时错得很惨，输出分布也过度尖锐。**标签平滑**（Label Smoothing）的做法是：不再把正确类的目标设成 1、其余设成 0，而是设成 `1-ε` 和 `ε/(类别数-1)`。比如 5 分类、ε=0.1 时，正确类目标 0.9，其余四类各 0.025。这样 Loss 不再逼模型输出 100% 的确定性，泛化通常更稳。代价是模型输出的概率会被系统性压低，做概率校准时要考虑这一点。

## 本章知识卡

### 卡 1：均方误差（MSE）在惩罚什么样的错误

- **问题**：MSE 在惩罚什么样的错误？
- **30 秒直觉**：预测差多少就平方多少，差得越远罚得越重。
- **看图**：图 9-1。先找输入、输出和结论，再读图注。
- **手算/演示**：预测 3、目标 5，误差平方 4；预测 4.5，误差平方 0.25。
- **一句话定义**：MSE 是预测减目标的平方再取平均，常用于回归。
- **常见误会**：回归用Cross-Entropy、分类用 MSE。
- **检查题**：能说出 MSE 与Cross-Entropy分别适合什么任务，以及为什么。

### 卡 2：交叉熵（Cross-Entropy）和 MSE 对分类错误有何不同

- **问题**：Cross-Entropy和 MSE 对分类错误有何不同？
- **30 秒直觉**：分类错得很自信时，Cross-Entropy像抓住“又错又嘴硬”重罚。
- **看图**：图 9-2。先找输入、输出和结论，再读图注。
- **手算/演示**：正确类概率 0.1 时，分别算 CE 和 MSE，比较大小。
- **一句话定义**：Cross-Entropy直接惩罚正确类概率过低，MSE 对概率误差惩罚更平。
- **常见误会**：忘记对 batch 取平均。
- **检查题**：能解释「自信且错误」为什么会被重罚。

### 卡 3：损失地形和“取平均”有什么用

- **问题**：Loss 地形和“取平均”有什么用？
- **30 秒直觉**：地形图告诉你哪里有坑；取平均让每个样本的发言权差不多。
- **看图**：图 9-1。先找输入、输出和结论，再读图注。
- **手算/演示**：两个样本 Loss 为 0.2 和 1.8，算平均 1.0，再说为什么不能只看总和。
- **一句话定义**：Loss 地形是参数变化时Loss的形状，平均让批量大小不影响量级。
- **常见误会**：类别不均衡只看 accuracy。
- **检查题**：能手算一个小 batch 的Cross-Entropy并取平均。

## 本章术语卡

- **Loss**：衡量模型预测与目标之间差距的数值。 作用：给训练提供可优化、可下降的方向。 [词典](../site/glossary.html#term-loss)
- **MSE**：预测值与目标值之差的平方取平均，即均方误差。 作用：回归任务最常用的可导 Loss。 [词典](../site/glossary.html#term-mse)
- **Cross-Entropy**：衡量预测概率分布与真实目标分布差距的 Loss。 作用：分类与语言模型下一个 Token 预测的标准优化目标。 [词典](../site/glossary.html#term-cross-entropy)
- **Softmax**：把一组实数分数转成总和为 1 的概率分布的函数。 作用：让 Logits 或 Attention 分数可以被解释为概率或权重。 [词典](../site/glossary.html#term-softmax)
- **Perplexity**：平均 Cross-Entropy 取指数得到 exp(L)，可理解为模型平均在多少个候选间犹豫。 作用：用统一尺度观察语言模型预测质量。 [词典](../site/glossary.html#term-perplexity)

## 总结

        
从「怎么衡量预测好坏」出发，我们从简单的差值开始，发现不可导、对大错误不敏感，于是迭代出MSE（回归）和Cross-Entropy（分类）。Loss 函数把「错得多离谱」变成一个可优化的数字，是训练的指挥棒。

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：对比不同Loss 函数
          </div>
```text
uv run python labs/07_loss_function.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">对比 MSE、MAE、Cross-Entropy在同一批预测上的数值，理解不同Loss 函数的行为差异。</p>
        </div>
        
        
### 代码精读：07_loss_function.py 核心

```python
import torch.nn.functional as F

# MSE：预测数字时用（回归任务）
mse = F.mse_loss(pred, target)  # 等价于 mean((pred - target)²)
# MAE：同样是回归损失，对异常值更鲁棒
mae = F.l1_loss(pred, target)  # 等价于 mean(|pred - target|)
# 交叉熵：分类任务用（大模型预测下一个词就是分类）
ce_loss = F.cross_entropy(logits, target)  # 内部自动做 softmax + 负对数似然
# 训练时：loss.backward() 自动算每个参数对 loss 的梯度
```
        
MSE 算“预测值和真实值差多少”，MAE 用绝对值衡量同一个差距，Cross-Entropy算“预测概率和真实分布差多少”。实验中用 `F.mse_loss`、`F.l1_loss` 和 `F.cross_entropy` 直接调用，不需要手动写公式。大模型用Cross-Entropy——预测下一个词本质是分类问题。

<div class="code-ref">对应代码：labs/07_loss_function.py</div>
      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python labs/07_loss_function.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">对比 MSE、MAE 与Cross-Entropy在同一批预测上的数值，看谁罚得更重。</p>
        </div>
<figure class="chart-figure" data-chart="loss-logits-vs-prob" data-fallback="../diagrams/loss-logits-vs-prob.svg">
  <div class="chart-stage" role="img" aria-label="Cross-Entropy与 MSE 在分类任务上的Gradient差异：Cross-EntropyGradient为 p−y，MSE Gradient被 sigmoid 压扁"></div>
  <noscript><img src="../diagrams/loss-logits-vs-prob.svg" alt="Cross-Entropy与 MSE 在分类任务上的Gradient差异：Cross-EntropyGradient为 p−y，MSE Gradient被 sigmoid 压扁"></noscript>
  <figcaption>图 9-2　同样的错误，谁的Gradient更大：Cross-EntropyGradient是 |p−y|，MSE 的被 sigmoid 导数压到约 0.296 峰值。</figcaption>
</figure>

## 常见错误

- **回归用Cross-Entropy、分类用 MSE**。Loss和输出层不匹配，Gradient会很小甚至方向错误。
- **忘记对 batch 取平均**。Loss 随 batch 大小线性变化，等效Learning Rate也跟着漂移。
- **类别不均衡只看 accuracy**。全预测多数类也能有 95%，但少数类全错。
- **在不该平滑的地方做标签平滑**。需要精确概率或校准的场景，平滑会系统性压低置信度。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能说出 MSE 与Cross-Entropy分别适合什么任务，以及为什么；
- [ ] 能解释「自信且错误」为什么会被重罚；
- [ ] 能手算一个小 batch 的Cross-Entropy并取平均；
- [ ] 能说清标签平滑改变了什么、代价是什么；
- [ ] 能跑通 `labs/07_loss_function.py`，并解释不同预测下的 Loss 差异。

<div class="think-box exercise-box" id="exercises-ch8">
<div class="think-box-title">练习</div>
          <ol>
            <li>MSE 和Cross-Entropy分别适合什么任务？为什么分类通常用Cross-Entropy？</li>
            <li>模型对错误类别给出 0.99 的自信预测，为什么 Loss 会非常大？</li>
            <li>5 分类、ε=0.1 时，标签平滑给正确类和其余类的目标概率分别是多少？它为什么能抑制过度自信，代价是什么？</li>
          <li>运行 `labs/07_loss_function.py`，把第一个样本的 Logits 第一行改成 `[0.1, 5.0, 4.0, 3.0, 2.0]`（正确答案仍是第 0 类），记录该样本的概率、单样本 Loss 和总 Loss 的变化，并解释为什么「自信且错误」比「不确定」更糟。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>MSE 适合回归；Cross-Entropy适合分类/概率输出，对「自信且错误」的惩罚更强，Gradient也更适合 Softmax。</li>
              <li>Cross-Entropy是 −log(正确类概率)，正确类概率接近 0 时 −log p 会急剧增大。</li>
              <li>正确类目标 0.9，其余四类各 0.025；硬目标 0/1 会逼模型把概率推到极端，平滑后的目标更平缓，对标注噪声更稳；代价是输出概率被系统性压低，需要精确概率或校准的场景要慎用。</li>
            <li>样本 1 给正确类的概率从约 0.520 掉到约 0.0048，单样本 Loss 从约 0.654 涨到约 5.345，总 Loss 从约 0.576 涨到约 2.140；模型越自信地押错，惩罚和一阶修正信号越强。若给正确类 0.5，Loss 约 0.69，介于两者之间，说明「不确定」的代价远小于「自信地错」。</li></ol>
          </details>
        </div>
