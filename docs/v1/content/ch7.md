---
id: ch7
order: 7
number: '08'
section: 神经网络
title: 激活函数（Activation Function）：为什么需要非线性
nav_title: 激活函数：非线性
subtitle: Sigmoid、ReLU 等函数让深层网络有意义
level: 核心
path: 主线
math_level: 2
code_level: 1
visual_min: 3
practice_min: 3
archetype: concept
duration: 20
prereq:
- ch6
objectives:
- 能用一行公式说明两层线性不加激活为什么仍等价于一层
- 能说出 Sigmoid、Tanh、ReLU 的饱和区间与Gradient表现，并解释 ReLU 死亡和三种缓解办法
- 能说明 GELU / SiLU 与 ReLU 在零附近的差别，以及 SwiGLU 的门控结构
objective_exercises:
- [1]
- [2]
- [3]

labs:
- labs/06_activation.py
commands:
- uv run python labs/06_activation.py
format: markdown---

<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/activation-curves.svg" alt="四种Activation Function对比：上排左图 Sigmoid 与 Tanh 输出有界，右图 ReLU 与 GELU 输出无界；下方面板放大零附近，GELU 轻微下探到约 −0.17，ReLU 在负区严格为 0" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px"><strong>图 8-1</strong>　四种Activation Function对比：Sigmoid / Tanh 的输出被限制在有限区间；ReLU / GELU 随输入一直增长。GELU 在 x&lt;0 时轻微下探到约 −0.17 再回升——这是它和 ReLU 的关键差别（下方面板为零附近的放大图）。</figcaption>
</figure>
        
### 开场问题

        
上一章说，一个神经元就是「加权求和+Activation Function」。但如果没有Activation Function，神经元的输出就是输入的线性函数。那把很多层线性函数叠起来，结果还是一个线性函数——一百层和一层没有区别。Activation Function到底做了什么，让深度网络有意义？

        
### 最小方案：不用激活函数（Activation Function）

        
假设两层网络，每层都是线性变换：第一层 y = W1·x + b1，第二层 z = W2·y + b2。代入得到 z = W2·(W1·x+b1)+b2 = (W2·W1)·x + (W2·b1+b2)。这还是一个线性函数，等效于一层。

        
### 发现不足：线性函数的组合还是线性函数

        
没有Activation Function，不管叠多少层，整个网络都等价于一个线性变换。而现实世界的问题（图像识别、语言理解）几乎都是非线性的——线性函数根本学不了。我们需要在层与层之间引入「弯折」，让网络能表达复杂的非线性函数。

        
### 迭代：激活函数（Activation Function）引入非线性

        
**Activation Function**就是一个非线性函数，夹在两层线性变换之间。它把「直线」掰弯，让叠层有意义。常见的Activation Function：

        
#### Sigmoid 函数：把输入压到 0–1

        
把任意输入压缩到 (0,1) 之间。公式：σ(x) = 1/(1+e^(-x))。早期神经网络常用，但有两个问题：输入很大或很小时Gradient几乎为0（Gradient 消失），输出不是0均值（训练不稳定）。现在很少在隐藏层用了。

        
#### Tanh 函数：把输入压到 −1–1

        
把输入压缩到 (-1,1)，输出是0均值，比Sigmoid好。但仍然有Gradient 消失问题。

        
#### ReLU 函数：负数归零（最常用）

        
公式：f(x) = max(0, x)。负数变0，正数不变。简单、计算快、缓解了Gradient 消失（正区间Gradient恒为1）。是目前最常用的Activation Function。但有「神经元死亡」问题——如果输入一直是负的，Gradient永远是0，这个神经元就废了。常见缓解办法有三种：① 降低Learning Rate、使用合适初始化，避免一次大更新把大量神经元推进负区；② 换成负区仍有小Gradient的 Leaky ReLU、GELU、SiLU；③ 用 LayerNorm/BatchNorm 稳住每层输入分布。

        
#### GELU、SiLU 与 SwiGLU：大模型常用激活函数

        
GPT 等大模型常用 GELU：它是 ReLU 的「平滑版」，激活值连续、处处可导；在 x<0 时不会直接归零，而是轻微下探到约 −0.17 再回升（图 8-1 的下方放大图）。SiLU（= x·σ(x)，也写作 Swish）同样平滑，负区最低约 −0.28。LLaMA 等模型把 SiLU 当作门控，组成 SwiGLU 前馈层；本项目的生产架构也采用这一结构。**SwiGLU 不是单个Activation Function**，而是把 SiLU 当门的一层前馈结构：一路算 `SiLU(W₁x)` 当门，一路算 `W₃x` 当候选，两路**逐元素相乘**再由 W₂ 降维。

        
### 怎么选激活函数（Activation Function）

        
- 隐藏层：优先 ReLU（简单有效）；大模型常用 GELU，或把 SiLU 当门控的 SwiGLU 前馈层
- 二分类输出层：Sigmoid（输出0-1的概率）
- 多分类输出层：Softmax（输出每个类别的概率）
- 回归输出层：不用激活（直接输出数值）

        
## 本章知识卡

### 卡 1：没有激活函数，多层为什么等于一层

- **问题**：没有Activation Function，多层为什么等于一层？
- **30 秒直觉**：两个线性变换套在一起，仍然只是一个线性变换。
- **看图**：图 8-1。先找输入、输出和结论，再读图注。
- **手算/演示**：把 y=2x+1 再代入 y=3x−2，化简看还是一次函数。
- **一句话定义**：线性函数复合仍是线性函数，堆层不会增加表达能力。
- **常见误会**：整网都用 Sigmoid。
- **检查题**：能用一行公式说明「两层线性不加激活仍等价于一层」。

### 卡 2：ReLU、Sigmoid、Tanh 各适合什么

- **问题**：ReLU、Sigmoid、Tanh 各适合什么？
- **30 秒直觉**：ReLU 像开关，Sigmoid 像挤压器，Tanh 像以 0 为中心的双向挤压器。
- **看图**：图 8-2。先找输入、输出和结论，再读图注。
- **手算/演示**：对 x=−2,0,2 分别算三种激活的输出，列一张三行表。
- **一句话定义**：ReLU 保留正值、负值归零；Sigmoid 压到 0–1；Tanh 压到 −1–1。
- **常见误会**：ReLU 配过大的Learning Rate。
- **检查题**：能说出 Sigmoid、Tanh、ReLU 各自的饱和区间和Gradient表现。

### 卡 3：饱和区为什么会让学习变慢

- **问题**：饱和区为什么会让学习变慢？
- **30 秒直觉**：像弹簧被拉到底，再用力也几乎不变。
- **看图**：图 8-3。先找输入、输出和结论，再读图注。
- **手算/演示**：看 x=6 时 Sigmoid 的斜率，和 x=0 时的斜率比一比。
- **一句话定义**：Sigmoid/Tanh 在两端导数接近 0，Gradient传回去会越来越小。
- **常见误会**：输出层乱用激活。
- **检查题**：能解释 ReLU 死亡是怎么发生的，以及三种缓解办法。

## 本章术语卡

- **Activation Function**：作用在线性输出上的非线性函数，如 ReLU、GELU、SwiGLU。 作用：让多层网络具备拟合非线性关系的能力。 [词典](../site/glossary.html#term-activation-function)
- **ReLU**：把负数变成 0、正数保持不变的激活函数，即 max(0, x)。 作用：计算简单，能缓解梯度消失，常用于早期 Transformer。 [词典](../site/glossary.html#term-relu)
- **FFN**：Transformer 层中先升维、再激活、再降维的前馈子层。 作用：对每个 Token 的位置独立做特征变换和非线性表达。 [词典](../site/glossary.html#term-ffn)
- **Neuron**：先做加权求和、加偏置，再通过 Activation Function 的计算单元。 作用：构成神经网络的基本计算节点。 [词典](../site/glossary.html#term-neuron)
- **Gradient**：函数对所有参数偏导数组成的向量，指向上升最快的方向。 作用：告诉训练过程每个参数应该往哪个方向调、调多少。 [词典](../site/glossary.html#term-gradient)

## 总结

        
从「为什么叠层没用」出发，我们发现线性函数的组合还是线性的，于是引入Activation Function——在层之间加入非线性「弯折」。从 Sigmoid 到 ReLU，再到 GELU / SiLU，Activation Function的演化就是为了让Gradient更好传、表达能力更强——SwiGLU 则是把 SiLU 当门控用的一层结构。

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：对比各种Activation Function
          </div>
```text
uv run python labs/06_activation.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">用 ASCII 迷你曲线和网格上的批量Gradient，对比 Sigmoid、Tanh、ReLU、GELU 的形状与Gradient，理解为什么ReLU成为主流。</p>
        </div>
        
        
### 代码精读：06_activation.py 核心

```python
x = torch.linspace(-6.0, 6.0, 21)  # 21 个等间距采样点，覆盖 [-6, 6]
sigmoid = torch.sigmoid(x)  # Sigmoid：压缩到 0~1
tanh = torch.tanh(x)  # Tanh：压缩到 -1~1
relu = torch.relu(x)  # ReLU：负数变 0，正数不变
gelu = torch.nn.functional.gelu(x)  # GELU：ReLU 的平滑版
```
        
ReLU 最常用（计算快、缓解Gradient 消失），公式就是 `max(0, x)`。Transformer（GPT/BERT）则普遍用 GELU。没有Activation Function，多层线性变换等价于一层——Activation Function是网络能学复杂模式的关键。

脚本会把 21 个采样点的取值打成表格，再用方块字符画出迷你曲线（终端编码不支持方块字符时自动退回普通 ASCII 字符），最后在整张网格上批量算一遍Gradient：曲线的斜率就是Gradient的分布。

<figure class="chart-figure" data-chart="activation-gradients" data-fallback="../diagrams/activation-gradients.svg">
  <div class="chart-stage" role="img" aria-label="四种Activation Function的导数曲线：Sigmoid/Tanh 两端趋零，ReLU 正区间为 1，GELU 负区短暂为负"></div>
  <noscript><img src="../diagrams/activation-gradients.svg" alt="四种Activation Function的导数曲线：Sigmoid/Tanh 两端趋零，ReLU 正区间为 1，GELU 负区短暂为负"></noscript>
  <figcaption>图 8-2　四种Activation Function的导数：sigmoid 在 x=±6 处已接近 0，ReLU 正区间恒为 1；GELU 的导数在负区会短暂变负（x≈−1.5 时约 −0.127）。</figcaption>
</figure>
        

<div class="code-ref">对应代码：labs/06_activation.py</div>
      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python labs/06_activation.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">对比 Sigmoid / Tanh / ReLU / GELU 的 ASCII 迷你曲线与网格Gradient。</p>
        </div>
<figure style="margin:24px 0;text-align:center">
  <img src="../diagrams/swiglu-gating.svg" alt="SwiGLU 前馈层的门控结构：x 分两路，W₁·x 过 SiLU 当门，与 W₃·x 逐元素相乘，再由 W₂ 降维" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px"><strong>图 8-3</strong>　SwiGLU 的「门」是逐元素阀门：`SiLU(W₁x)` 乘 `W₃x` 再降维。SiLU 门控可正可负，不是 0/1 开关；门控只看当前位置，不是Attention。把中间维从 4d 缩到 8d/3，参数量就和 ReLU 版持平而效果更好。</figcaption>
</figure>

## 常见错误

- **整网都用 Sigmoid**。深层里两端饱和、Gradient接近 0，训练几乎不动。
- **ReLU 配过大的Learning Rate**。大量神经元输入长期为负，直接死亡且不再恢复。
- **输出层乱用激活**。多分类要 Softmax，二分类用 sigmoid，回归通常不加激活。
- **以为Activation Function越新越好**。GELU、SiLU 通常更平滑，但逐元素计算比 ReLU 更贵；小模型上差异常常被数据规模、Learning Rate等其他因素淹没。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能用一行公式说明「两层线性不加激活仍等价于一层」；
- [ ] 能说出 Sigmoid、Tanh、ReLU 各自的饱和区间和Gradient表现；
- [ ] 能解释 ReLU 死亡是怎么发生的，以及三种缓解办法；
- [ ] 能说明 GELU / SiLU 在零附近与 ReLU 的差别，以及 SwiGLU 为什么不是单个Activation Function；
- [ ] 能根据任务选择输出层激活；
- [ ] 能跑通 `labs/06_activation.py`，并对比不同激活的Gradient大小。

<div class="think-box exercise-box" id="exercises-ch7">
<div class="think-box-title">练习</div>
          <ol>
            <li>为什么神经网络必须加非线性Activation Function？</li>
            <li>Sigmoid 在很深网络里容易遇到什么问题？ReLU 为什么更常用？</li>
          <li>GELU、SiLU 与 ReLU 在零点附近有什么差别？SwiGLU 为什么不是单个Activation Function，它的门控结构是什么？</li>
          <li>运行 `labs/06_activation.py`，把网格从 `torch.linspace(-6, 6, 21)` 改成 `torch.linspace(-10, 10, 41)` 再跑一次，记录 Sigmoid 和 Tanh 在两端的变化，并解释为什么深层网络更偏爱 ReLU。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>没有Activation Function时，多层线性变换叠加仍然是线性变换，无法拟合曲线、XOR 等非线性关系。</li>
              <li>Sigmoid 两端饱和、Gradient接近 0，深层容易Gradient 消失；ReLU 正区间Gradient为 1，计算简单、收敛更快，但可能出现死亡神经元。</li>
            <li>ReLU 在 0 点不可导、负区直接归零；GELU 与 SiLU 都是平滑激活，负区会先轻微下探再回升（GELU 最低约 −0.17、SiLU 约 −0.28），Gradient更连续。SwiGLU 则是把 `SiLU(W₁x)` 当门、`W₃x` 当候选，两路逐元素相乘后再由 `W₂` 降维的一层前馈结构，不是单个Activation Function。</li>
            <li>网格扩到 ±10（41 个点）后，sigmoid 输出几乎贴 0 或 1、tanh 贴 ±1，导数都接近 0；ReLU 在正半轴导数恒为 1，不饱和。深层Backpropagation要连乘很多层导数，饱和函数会让Gradient指数衰减，这就是 ReLU 更常用的原因，代价是负半轴可能死亡。</li></ol>
          </details>
        </div>
