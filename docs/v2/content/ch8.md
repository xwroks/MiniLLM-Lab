---
id: ch8
order: 8
number: 08
section: 神经网络
title: 损失函数
subtitle: 把「错得多离谱」变成一个数
level: 核心
duration: 20
prereq:
- ch7
objectives:
- 区分 MSE 与交叉熵的适用场景
- 理解「自信且错误」的惩罚
- 知道标签平滑的作用
source: v1/02-nn.html
labs:
- labs/07_loss_function.py
commands:
- uv run python labs/07_loss_function.py
format: markdown
---

<div class="callout callout-tip">
<div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic8">基础卷 B8：损失与反向传播</a>，理解误差怎么传回去再回来。</p>
        </div>

        
### 开场问题

        
神经网络预测了一个结果，和真实答案有差距。但「差距」是模糊的——差多少算好？怎么告诉模型「你这次错得很离谱，下次要改」？我们需要一个明确的数字，来衡量预测的好坏，并且这个数字要能指导梯度下降优化参数。

        
### 最小方案：直接算差值

        
最朴素的想法：预测值减真实值，取绝对值。比如预测价格105元，真实100元，差5元。这个叫**平均绝对误差（MAE）**。

        
### 发现不足：差值有正有负，而且对大错误不够敏感

        
MAE有两个问题：第一，在0点不可导（绝对值函数在0点有尖点），优化不稳定；第二，对大错误的惩罚不够——差10和差100，MAE只是10倍，但实际影响可能远大于10倍。我们希望「大错特错」时模型能收到强烈信号。

        
### 迭代：均方误差（MSE）

        
把差值平方再取平均：`MSE = (预测-真实)² 的平均`。平方有两个好处：第一，处处可导，梯度下降友好；第二，大错误被放大——差10是100，差100是10000，惩罚力度指数级增长。回归任务（预测数值）常用MSE。

        
### 分类任务：交叉熵损失

        
但大模型是分类任务——从词表里选一个词。上一章讲过，模型输出的是每个词的概率，我们用**交叉熵损失**：loss = -log(正确答案的概率)。

<div class="callout callout-tip">
<div class="callout-title">为什么分类不用MSE</div>
          <p style="margin:0">MSE假设误差服从高斯分布，适合回归。分类任务的输出是概率分布，误差服从多项分布，交叉熵是对应的最大似然估计。用MSE训练分类模型，梯度会很小，收敛很慢。</p>
        </div>

        
### 常见损失函数一览

<div class="table-wrap">
<table>
            <colgroup><col style="width:25%"><col style="width:35%"><col style="width:40%"></colgroup>
            <thead><tr><th>损失函数</th><th>适用场景</th><th>特点</th></tr></thead>
            <tbody>
              <tr><td>MSE 均方误差</td><td>回归（预测数值）</td><td>大错误惩罚重，处处可导</td></tr>
              <tr><td>MAE 平均绝对误差</td><td>回归，对异常值鲁棒</td><td>0点不可导，大错误惩罚线性</td></tr>
              <tr><td>交叉熵</td><td>分类（大模型主流）</td><td>概率分布的自然距离，梯度形式简单</td></tr>
              <tr><td>对比损失</td><td>embedding学习</td><td>让相似的靠近，不相似的远离</td></tr>
              <tr><td>DPO损失</td><td>偏好对齐</td><td>直接用偏好对优化，不需要训练奖励模型</td></tr>
            </tbody>
          </table>
        </div>

        
### 损失函数和梯度下降的关系

        
损失函数是「目标」——我们要最小化它。梯度下降是「方法」——算损失对每个参数的梯度，往反方向走。两者配合：前向传播算损失，反向传播算梯度，优化器更新参数。损失函数选得好不好，直接决定模型能不能学好。

        
### 总结

        
从「怎么衡量预测好坏」出发，我们从简单的差值开始，发现不可导、对大错误不敏感，于是迭代出MSE（回归）和交叉熵（分类）。损失函数把「错得多离谱」变成一个可优化的数字，是训练的指挥棒。

<div class="hands-on">
<div class="hands-on-title">
<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：对比不同损失函数
          </div>
<div class="code-block">
<div class="code-header"><span class="code-lang">终端</span><button class="copy-btn">复制</button></div>
<pre><code>uv run python labs/07_loss_function.py</code></pre>
          </div>
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">可视化 MSE、MAE、交叉熵的曲线，理解不同损失函数的行为差异。</p>
        </div>
        
        
### 代码精读：07_loss_function.py 核心

<div class="code-block">
<div class="code-header"><span class="code-lang">Python</span><button class="copy-btn">复制</button></div>
<pre><code>import torch.nn.functional as F
# MSE：预测数字时用（回归任务）
mse = F.mse_loss(pred, target)  # 等价于 mean((pred - target)²)
# 交叉熵：分类任务用（大模型预测下一个词就是分类）
ce_loss = F.cross_entropy(logits, target)  # 内部自动做 softmax + 负对数似然
# 训练时：loss.backward() 自动算每个参数对 loss 的梯度</code></pre>
        </div>
        
MSE 算"预测值和真实值差多少"，交叉熵算"预测概率和真实分布差多少"。实验中用 `F.mse_loss` 和 `F.cross_entropy` 直接调用，不需要手动写公式。大模型用交叉熵——预测下一个词本质是分类问题。

<div class="code-ref">对应代码：labs/07_loss_function.py</div>
      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
<div class="code-block"><pre><code>uv run python labs/07_loss_function.py</code></pre></div>
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">对比 MSE 与交叉熵对错误预测的惩罚。</p>
        </div>
## 常见错误

- **回归用交叉熵、分类用 MSE**。损失和输出层不匹配，梯度会很小甚至方向错误。
- **忘记对 batch 取平均**。loss 随 batch 大小线性变化，等效学习率也跟着漂移。
- **类别不均衡只看 accuracy**。全预测多数类也能有 95%，但少数类全错。
- **在不该平滑的地方做标签平滑**。需要精确概率或校准的场景，平滑会系统性压低置信度。

## 自检

- [ ] 能说出 MSE 与交叉熵分别适合什么任务，以及为什么；
- [ ] 能解释「自信且错误」为什么会被重罚；
- [ ] 能手算一个小 batch 的交叉熵并取平均；
- [ ] 能说清标签平滑改变了什么、代价是什么；
- [ ] 能跑通 `labs/07_loss_function.py`，并解释不同预测下的 loss 差异。

<div class="think-box exercise-box" id="exercises-ch8">
<div class="think-box-title">练习</div>
          <ol>
            <li>MSE 和交叉熵分别适合什么任务？为什么分类通常用交叉熵？</li>
            <li>模型对错误类别给出 0.99 的自信预测，为什么 loss 会非常大？</li>
          <li>为什么「对 batch 取平均」和「取总和」会改变有效学习率？</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>MSE 适合回归；交叉熵适合分类/概率输出，对「自信且错误」的惩罚更强，梯度也更适合 softmax。</li>
              <li>交叉熵是 −log(正确类概率)，正确类概率接近 0 时 −log p 会急剧增大。</li>
            <li>取总和时，梯度幅度随 batch 大小线性放大，等效学习率变大；取平均把尺度归一化，同一个学习率在不同 batch 大小下含义一致。换 batch 大小时不调整学习率，训练曲线会明显不同，原因就在这里。</li></ol>
          </details>
        </div>
