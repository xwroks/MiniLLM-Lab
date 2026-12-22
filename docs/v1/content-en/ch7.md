---
id: ch7
order: 7
number: '08'
section: Neural Networks
title: Activation Functions
nav_title: Activation Functions
subtitle: Without nonlinearity, a deep network is still a straight line
level: Core
path: Main track
math_level: 2
code_level: 1
visual_min: 3
practice_min: 3
archetype: concept
duration: 20
prereq:
- ch6
objectives:
- Explain in one line of algebra why two linear layers without an activation are still equivalent to one layer
- Describe the saturation ranges and gradient behavior of Sigmoid, Tanh, and ReLU, and explain dying ReLU and the three ways to mitigate it
- Explain how GELU / SiLU differ from ReLU near zero, and describe the gating structure of SwiGLU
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
<img src="../diagrams/activation-curves.svg" alt="Comparison of four activation functions: in the top row, the left plot shows bounded outputs for Sigmoid and Tanh, while the right plot shows unbounded outputs for ReLU and GELU; the bottom panel zooms in near zero, where GELU dips slightly to about −0.17 and ReLU is exactly 0 in the negative region" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px"><strong>Figure 8-1</strong> Comparison of four activation functions: the outputs of Sigmoid / Tanh are confined to a bounded interval, while ReLU / GELU keep growing with the input. For x&lt;0, GELU dips slightly to about −0.17 before rising again: this is the key difference between it and ReLU (the bottom panel is a zoom-in near zero).</figcaption>
</figure>
        
### Opening question

        
The previous chapter said that a neuron is just a weighted sum followed by an activation function. But without an activation function, a neuron's output is a linear function of its input. Stack many layers of linear functions and the result is still a linear function: a hundred layers are no different from one. So what does an activation function actually do that makes deep networks meaningful?

        
### Minimal approach: no activation functions

        
Suppose we have a two-layer network, where each layer is a linear transformation: the first layer computes y = W1·x + b1, and the second computes z = W2·y + b2. Substituting gives z = W2·(W1·x+b1)+b2 = (W2·W1)·x + (W2·b1+b2). This is still a linear function, equivalent to one layer.

        
### Finding the gap: a composition of linear functions is still linear

        
Without activation functions, no matter how many layers we stack, the entire network is equivalent to a single linear transformation. Real-world problems such as image recognition and language understanding are almost always nonlinear, and linear functions simply cannot learn them. We need to introduce "bends" between layers so the network can express complex nonlinear functions.

        
### Iteration: activation functions introduce nonlinearity

        
An **activation function** is a nonlinear function sandwiched between two linear transformations. It bends "straight lines," which is what makes stacking layers meaningful. Common activation functions:

        
#### Sigmoid

        
It squashes any input into the interval (0,1). Formula: σ(x) = 1/(1+e^(-x)). Early neural networks commonly used it, but it has two problems: when the input is very large or very small, the gradient is almost 0 (vanishing gradients); and its output is not zero-mean (which makes training unstable). It is rarely used in hidden layers today.

        
#### Tanh

        
It squashes the input into (-1,1). Its output is zero-mean, which makes it better than Sigmoid, but it still has the vanishing-gradient problem.

        
#### ReLU (most common)

        
Formula: f(x) = max(0, x). Negative inputs become 0; positive inputs stay unchanged. It is simple, fast to compute, and mitigates vanishing gradients (in the positive region the gradient is always 1). It is currently the most commonly used activation function. However, it has a "dying neuron" problem: if the input stays negative, the gradient is always 0, and the neuron is effectively dead. There are three common ways to mitigate this: (1) lower the learning rate and use a suitable initialization, so that one large update does not push many neurons into the negative region; (2) switch to Leaky ReLU, GELU, or SiLU, which still have small gradients in the negative region; (3) use LayerNorm/BatchNorm to stabilize the input distribution of each layer.

        
#### GELU / SiLU / SwiGLU (common in LLMs)

        
Large language models (LLMs) such as GPT commonly use GELU: it is a "smooth version" of ReLU, with activation values that are continuous and differentiable everywhere; for x<0 it does not drop straight to zero, but dips slightly to about −0.17 and then rises again (the bottom zoom-in panel of Figure 8-1). SiLU (= x·σ(x), also written Swish) is similarly smooth, with a minimum of about −0.28 in the negative region. Models such as LLaMA use SiLU as a gate to form the SwiGLU feed-forward layer; this project's production architecture also adopts this structure. **SwiGLU is not a single activation function**; it is a feed-forward layer that uses SiLU as a gate: one path computes `SiLU(W₁x)` as the gate and the other computes `W₃x` as the candidate; the two paths are **multiplied element-wise**, and then W₂ reduces the dimension.

        
### How to choose an activation function

        
- Hidden layers: prefer ReLU (simple and effective); LLMs commonly use GELU, or SwiGLU feed-forward layers with SiLU as the gate
- Binary classification output layer: Sigmoid (outputs a probability between 0 and 1)
- Multiclass classification output layer: Softmax (outputs a probability for each class)
- Regression output layer: no activation (output the value directly)

        
## Knowledge Cards

### Card 1: Without activation functions, why are multiple layers equivalent to one?

- **Question**: Without activation functions, why are multiple layers equivalent to one?
- **30-second intuition**: Two linear transformations composed together are still just one linear transformation.
- **Look at the figure**: Figure 8-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Substitute y=2x+1 into y=3x−2 and simplify; it is still a linear function.
- **One-sentence definition**: A composition of linear functions is still a linear function; stacking layers does not increase expressive power.
- **Common misconception**: Using Sigmoid throughout the network.
- **Check question**: Can you explain in one line of algebra why "two linear layers without an activation are still equivalent to one layer"?

### Card 2: What are ReLU, Sigmoid, and Tanh each good for?

- **Question**: What are ReLU, Sigmoid, and Tanh each good for?
- **30-second intuition**: ReLU is like a switch, Sigmoid is like a compressor, and Tanh is like a two-way compressor centered at 0.
- **Look at the figure**: Figure 8-2. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Compute the output of all three activations for x=−2, 0, 2, and make a three-row table.
- **One-sentence definition**: ReLU keeps positive values and zeroes out negative values; Sigmoid compresses to 0–1; Tanh compresses to −1–1.
- **Common misconception**: Pairing ReLU with too large a learning rate.
- **Check question**: Can you state the saturation ranges and gradient behavior of Sigmoid, Tanh, and ReLU?

### Card 3: Why do saturation regions slow down learning?

- **Question**: Why do saturation regions slow down learning?
- **30-second intuition**: Like a spring pulled to its limit, it barely changes no matter how hard you pull.
- **Look at the figure**: Figure 8-3. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Compare the slope of Sigmoid at x=6 with its slope at x=0.
- **One-sentence definition**: The derivatives of Sigmoid and Tanh approach 0 at both ends, so gradients get smaller and smaller as they propagate backward.
- **Common misconception**: Using the wrong activation in the output layer.
- **Check question**: Can you explain how dying ReLU happens and the three ways to mitigate it?

## Terminology Cards

- **Activation Function**: A nonlinear function applied to a linear output, such as ReLU, GELU, or SwiGLU. Role: Lets a multi-layer network fit nonlinear relationships. [Glossary](../site/en/glossary.html#term-activation-function)
- **ReLU**: The activation function max(0, x), keeping positives and zeroing negatives. Role: Simple and cheap; eases vanishing Gradients and was common in early Transformers. [Glossary](../site/en/glossary.html#term-relu)
- **FFN**: The feed-forward sublayer in a Transformer layer that expands, activates, then projects back down. Role: Transforms and adds nonlinear capacity at each Token position independently. [Glossary](../site/en/glossary.html#term-ffn)
- **Neuron**: A computational unit that applies a weighted sum plus bias, then an Activation Function. Role: Serves as the basic computational node of a neural network. [Glossary](../site/en/glossary.html#term-neuron)
- **Gradient**: A vector of partial derivatives pointing in the direction of steepest increase. Role: Tells training which way and how much to adjust each parameter. [Glossary](../site/en/glossary.html#term-gradient)

## Summary

        
Starting from "why doesn't stacking layers help?", we found that a composition of linear functions is still linear, so we introduced activation functions to add nonlinear "bends" between layers. From Sigmoid to ReLU and then to GELU / SiLU, activation functions have evolved to help gradients flow better and to increase expressive power; SwiGLU, in turn, is a single feed-forward layer that uses SiLU as a gate.

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            Run it: compare activation functions
          </div>
```text
uv run python labs/06_activation.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">Use ASCII mini-curves and batch gradients on a grid to compare the shapes and gradients of Sigmoid, Tanh, ReLU, and GELU, and see why ReLU became the mainstream choice.</p>
        </div>
        
        
### Code walkthrough: the core of 06_activation.py

```python
x = torch.linspace(-6.0, 6.0, 21)  # 21 equally spaced sample points covering [-6, 6]
sigmoid = torch.sigmoid(x)  # Sigmoid: compresses to 0~1
tanh = torch.tanh(x)  # Tanh: compresses to -1~1
relu = torch.relu(x)  # ReLU: negative values become 0, positive values stay unchanged
gelu = torch.nn.functional.gelu(x)  # GELU: the smooth version of ReLU
```
        
ReLU is the most common choice (fast to compute, mitigates vanishing gradients), and its formula is simply `max(0, x)`. Transformers (GPT/BERT) generally use GELU. Without activation functions, multiple linear transformations are equivalent to one layer; activation functions are the key to a network's ability to learn complex patterns.

The script prints the values at the 21 sample points as a table, draws mini-curves with block characters (it automatically falls back to plain ASCII characters when the terminal encoding does not support block characters), and finally computes gradients in batch over the whole grid: the slope of the curve is the gradient distribution.

<figure class="chart-figure" data-chart="activation-gradients" data-fallback="../diagrams/activation-gradients.svg">
  <div class="chart-stage" role="img" aria-label="Derivative curves of four activation functions: Sigmoid and Tanh approach zero at both ends, ReLU is 1 in the positive region, and GELU is briefly negative in the negative region"></div>
  <noscript><img src="../diagrams/activation-gradients.svg" alt="Derivative curves of four activation functions: Sigmoid and Tanh approach zero at both ends, ReLU is 1 in the positive region, and GELU is briefly negative in the negative region"></noscript>
  <figcaption>Figure 8-2 Derivatives of four activation functions: sigmoid is already close to 0 at x=±6, ReLU is always 1 in the positive region, and the derivative of GELU briefly turns negative in the negative region (about −0.127 at x≈−1.5).</figcaption>
</figure>
        

<div class="code-ref">Corresponding code: labs/06_activation.py</div>
      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">Run it (corresponding lab)</div>
```text
uv run python labs/06_activation.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">Compare the ASCII mini-curves and grid gradients of Sigmoid / Tanh / ReLU / GELU.</p>
        </div>
<figure style="margin:24px 0;text-align:center">
  <img src="../diagrams/swiglu-gating.svg" alt="Gating structure of the SwiGLU feed-forward layer: x splits into two paths, W₁·x passes through SiLU as the gate, is multiplied element-wise with W₃·x, and W₂ then reduces the dimension" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px"><strong>Figure 8-3</strong> SwiGLU's "gate" is an element-wise valve: `SiLU(W₁x)` is multiplied by `W₃x`, and then the dimension is reduced. A SiLU gate can be positive or negative; it is not a 0/1 switch. The gate looks only at the current position, not at attention. Shrinking the intermediate dimension from 4d to 8d/3 makes the parameter count match the ReLU version while performing better.</figcaption>
</figure>

## Common Mistakes

- **Using Sigmoid throughout the network.** In deep networks it saturates at both ends, gradients stay close to 0, and training barely moves.
- **Pairing ReLU with too large a learning rate.** Many neurons receive negative inputs for a long time, die outright, and never recover.
- **Using the wrong activation in the output layer.** Multiclass classification needs softmax, binary classification uses sigmoid, and regression usually adds no activation.
- **Assuming newer activation functions are always better.** GELU and SiLU are usually smoother, but their element-wise computation costs more than ReLU; on small models, the difference is often swamped by other factors such as data scale and learning rate.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can explain in one line of algebra why "two linear layers without an activation are still equivalent to one layer";
- [ ] I can state the saturation ranges and gradient behavior of Sigmoid, Tanh, and ReLU;
- [ ] I can explain how dying ReLU happens and the three ways to mitigate it;
- [ ] I can explain how GELU / SiLU differ from ReLU near zero, and why SwiGLU is not a single activation function;
- [ ] I can choose the output-layer activation for a given task;
- [ ] I can run `labs/06_activation.py` successfully and compare the gradient magnitudes of different activations.

<div class="think-box exercise-box" id="exercises-ch7">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>Why do neural networks need nonlinear activation functions?</li>
            <li>What problems does Sigmoid easily run into in very deep networks? Why is ReLU more common?</li>
          <li>How do GELU and SiLU differ from ReLU near zero? Why is SwiGLU not a single activation function, and what is its gating structure?</li>
          <li>Run `labs/06_activation.py`, change the grid from `torch.linspace(-6, 6, 21)` to `torch.linspace(-10, 10, 41)`, run it again, record how Sigmoid and Tanh change at both ends, and explain why deep networks prefer ReLU.</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>Without activation functions, stacking multiple linear transformations is still a linear transformation, so the network cannot fit nonlinear relationships such as curves or XOR.</li>
              <li>Sigmoid saturates at both ends with gradients close to 0, so deep networks easily suffer from vanishing gradients; ReLU has a gradient of 1 in the positive region, is simple to compute, and converges faster, but dead neurons may appear.</li>
            <li>ReLU is not differentiable at 0 and maps the negative region directly to zero; GELU and SiLU are both smooth activations that dip slightly in the negative region before rising again (GELU bottoms out around −0.17, SiLU around −0.28), so their gradients are more continuous. SwiGLU, by contrast, is a one-layer feed-forward structure that uses `SiLU(W₁x)` as the gate and `W₃x` as the candidate, multiplies the two paths element-wise, and then reduces the dimension with `W₂`; it is not a single activation function.</li>
            <li>After expanding the grid to ±10 (41 points), the sigmoid output sits almost at 0 or 1, tanh sits almost at ±1, and the derivatives of both are close to 0; on the positive half-axis, ReLU's derivative is always 1 and does not saturate. Backpropagation through deep networks multiplies many layers' derivatives together, and a saturating function makes the gradient decay exponentially, which is why ReLU is more common, at the cost of possible neuron death on the negative half-axis.</li></ol>
          </details>
        </div>
