---
id: ch6
order: 6
number: '07'
section: Neural Networks
title: "A Neuron: Weighted Sum & Activation"
nav_title: A Single Neuron
subtitle: How weighted sum, bias, and activation start a neural network
level: Core
path: Main track
math_level: 2
code_level: 2
visual_min: 3
practice_min: 3
archetype: concept
duration: 25
prereq:
- ch2
objectives:
- Write y = activation(w·x + b) and state the shape of each symbol
- Explain how the bias shifts the activation threshold
- Draw a line to show why a single-layer perceptron cannot separate XOR
objective_exercises:
- [1]
- [1,3]
- [2]

labs:
- labs/05_neuron.py
commands:
- uv run python labs/05_neuron.py
format: markdown---

<div class="callout callout-tip">
<div class="callout-title">Stuck?</div>
          <p style="margin:0">First read <a href="basics.html#basic7">Basics 7: Neurons and Activation Functions</a>, work through a weighted sum + activation by hand, then come back.</p>
        </div>

        
<div class="figure">
<svg style="max-width:1000px" viewBox="0 0 1000 400" role="img" aria-label="A neuron: inputs x1, x2, and x3 are multiplied by weights w1, w2, and w3, summed with bias b to give z, and passed through activation function f to produce output y" xmlns="http://www.w3.org/2000/svg">
  <title>A neuron: weighted sum + bias → activation → output</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <defs>
    <marker id="arrow6" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#3B82F6"/></marker>
  </defs>
  <text x="500" y="30" text-anchor="middle" font-size="16" font-weight="700" fill="#1A1F2E">A neuron: weighted sum → add bias → activation → output</text>
  <rect x="50" y="90" width="120" height="52" rx="10" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <text x="110" y="113" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">x₁</text>
  <text x="110" y="133" text-anchor="middle" font-size="14" fill="#5A6172">Input feature</text>
  <rect x="50" y="170" width="120" height="52" rx="10" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <text x="110" y="193" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">x₂</text>
  <text x="110" y="213" text-anchor="middle" font-size="14" fill="#5A6172">Input feature</text>
  <rect x="50" y="250" width="120" height="52" rx="10" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <text x="110" y="273" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">x₃</text>
  <text x="110" y="293" text-anchor="middle" font-size="14" fill="#5A6172">Input feature</text>
  <line x1="170" y1="116" x2="300" y2="170" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow6)"/>
  <line x1="170" y1="196" x2="300" y2="200" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow6)"/>
  <line x1="170" y1="276" x2="300" y2="230" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow6)"/>
  <text x="235" y="130" text-anchor="middle" font-size="14" font-weight="700" fill="#4F46E5">w₁</text>
  <text x="235" y="184" text-anchor="middle" font-size="14" font-weight="700" fill="#4F46E5">w₂</text>
  <text x="235" y="242" text-anchor="middle" font-size="14" font-weight="700" fill="#4F46E5">w₃</text>
  <rect x="300" y="145" width="220" height="110" rx="10" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <text x="410" y="182" text-anchor="middle" font-size="16" font-weight="700" fill="#4338CA">z = Σ wᵢxᵢ + b</text>
  <text x="410" y="207" text-anchor="middle" font-size="14" fill="#5A6172">Weighted sum + bias</text>
  <text x="410" y="231" text-anchor="middle" font-size="14" fill="#5A6172">(linear part)</text>
  <line x1="520" y1="200" x2="600" y2="200" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow6)"/>
  <text x="560" y="187" text-anchor="middle" font-size="14" fill="#5A6172">z</text>
  <rect x="600" y="155" width="150" height="90" rx="10" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <text x="675" y="190" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">f(·)</text>
  <text x="675" y="215" text-anchor="middle" font-size="14" fill="#5A6172">Activation function</text>
  <line x1="750" y1="200" x2="830" y2="200" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow6)"/>
  <text x="790" y="187" text-anchor="middle" font-size="14" fill="#5A6172">y = f(z)</text>
  <rect x="830" y="170" width="110" height="60" rx="10" fill="#F0FDF4" stroke="#22C55E" stroke-width="2"/>
  <text x="885" y="197" text-anchor="middle" font-size="18" font-weight="700" fill="#15803D">y</text>
  <text x="885" y="217" text-anchor="middle" font-size="14" fill="#5A6172">Output</text>
  <text x="500" y="348" text-anchor="middle" font-size="15" fill="#1A1F2E">z = Σᵢ wᵢxᵢ + b, y = f(z)</text>
  <text x="500" y="374" text-anchor="middle" font-size="14" fill="#5A6172">w and b are the learnable parameters of this neuron</text>
</svg>
          <p class="figure-caption"><strong>Figure 7-1</strong> A neuron: inputs × weights, summed → add bias → activation function → output. This is the basic unit of a neural network.</p>
        </div>
        
### Opening question

        
The human brain has about 86 billion neurons, and each one is simple: it receives signals from other neurons, sums them up, and decides whether to "fire" and pass the signal along. How can something so simple produce intelligence when combined? And how does a "neuron" in an artificial neural network work?

        
### Minimal approach: weighted sum + threshold

        
The simplest artificial neuron (a perceptron): it receives several inputs, multiplies each input by a weight (representing how important that input is), and sums them into a total score. If the total score exceeds a threshold, it outputs 1 (active); otherwise it outputs 0 (inactive).

<div class="callout callout-tip">
<div class="callout-title">An example: deciding whether to go out</div>
          <p style="margin:0 0 8px">Inputs: good weather (1), a friend invited you (1), a day off (0)</p>
          <p style="margin:0 0 8px">Weights: weather (0.5), friend (0.4), day off (0.3)</p>
          <p style="margin:0 0 8px">Total score = 1×0.5 + 1×0.4 + 0×0.3 = 0.9</p>
          <p style="margin:0">Threshold = 0.8; 0.9 > 0.8 → go out!</p>
        </div>

        
### Finding the gap: only on or off, so complex things cannot be learned

        
A perceptron has only two outputs, 0 and 1, because of its hard threshold. This causes two problems. First, it is not differentiable: a jump at the threshold cannot be optimized with gradient descent. Second, its expressive power is limited: a single perceptron can only solve linearly separable problems (such as AND and OR) and cannot even solve XOR.

        
### Iteration: replace the hard threshold with a smooth activation function

        
Replace "output 1 when above the threshold" with a smooth function so the output is no longer a hard 0 or 1. This function is called an **activation function**: for example, sigmoid, which squashes values to 0–1, or ReLU, which keeps only positive values. The neuron's output is then continuous and differentiable, so gradient descent can learn the weights.

        
Add a **bias**, a learnable version of the threshold that lets the neuron adjust for itself when to activate.

        
So the computation of a modern neuron becomes: `output = activation(weighted sum + bias)`.

        
### The three components of a neuron

        
- **Weights**: How important each input is; these are parameters learned during training.
- **Bias**: Adjusts the activation threshold; it is also a learnable parameter.
- **Activation function**: Introduces nonlinearity so the network can learn complex patterns. The next chapter covers it in detail.

        
### Why is it called a "neural network"?

        
Arrange many neurons into a layer, and stack many layers together, and you get a neural network. Each layer's neurons receive the previous layer's outputs, compute, and pass the results to the next layer. Information flows from the input layer to the output layer, and the layers in between are called "hidden layers". As long as the network is large enough (even with a single hidden layer), it can theoretically approximate any continuous function on a compact interval to arbitrary accuracy: this is the "universal approximation theorem". Note that it only guarantees that such a network "exists"; it guarantees neither that training will find it nor that it will generalize beyond the training data.

### How many parameters does a neuron have

With input dimension d, a neuron has d weights plus 1 bias, for d+1 parameters in total; its computation is "dot product + bias + activation". A layer with m such neurons has m×(d+1) parameters. As you stack layers, the parameter count grows with "input dimension × output dimension", which is why later models can have billions of parameters: individual neurons did not get smarter; both their number and the dimensions grew.

        
## Knowledge Cards

### Card 1: What are the weighted sum and bias inside a neuron?

- **Question**: What are the weighted sum and bias inside a neuron?
- **30-second intuition**: It is like a panel of judges scoring: each input contributes a weighted component, and then a base score is added.
- **Look at the figure**: Figure 7-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Given x=(1,2), w=(0.5,0.3), and b=−0.2, compute 0.5+0.6−0.2=0.9.
- **One-sentence definition**: A neuron first computes w·x+b, then applies an activation function to get its output.
- **Common misconception**: Treating the bias as an optional decoration.
- **Check question**: Can you write `y = activation(w·x + b)` and state the shape of each symbol?

### Card 2: What is the relationship between the threshold and the decision boundary?

- **Question**: What is the relationship between the threshold and the decision boundary?
- **30-second intuition**: The threshold is a pass/fail line; the decision boundary is the line formed by all the points that sit exactly on it.
- **Look at the figure**: Figure 7-2. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Set 0.5x+0.3y−0.2=0, draw the line, and mark the positive and negative sides.
- **One-sentence definition**: The threshold decides whether the output is positive or negative; the decision boundary is the set of points where the weighted sum equals the threshold.
- **Common misconception**: Training directly with a step function.
- **Check question**: Can you explain how the bias shifts the activation threshold?

### Card 3: Why do multiple neurons form a layer?

- **Question**: Why are multiple neurons connected into a layer?
- **30-second intuition**: One judge can draw only one line; several judges together can enclose a region.
- **Look at the figure**: Figure 7-3. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Draw two boundaries with different slopes, then combine them with a third small network.
- **One-sentence definition**: Multiple neurons extract evidence from different directions in parallel, then hand it to the next layer to combine.
- **Common misconception**: Assuming a single layer can solve XOR.
- **Check question**: Can you draw a line to show why it cannot separate XOR?

## Terminology Cards

- **Neuron**: A computational unit that applies a weighted sum plus bias, then an Activation Function. Role: Serves as the basic computational node of a neural network. [Glossary](../site/en/glossary.html#term-neuron)
- **Activation Function**: A nonlinear function applied to a linear output, such as ReLU, GELU, or SwiGLU. Role: Lets a multi-layer network fit nonlinear relationships. [Glossary](../site/en/glossary.html#term-activation-function)
- **ReLU**: The activation function max(0, x), keeping positives and zeroing negatives. Role: Simple and cheap; eases vanishing Gradients and was common in early Transformers. [Glossary](../site/en/glossary.html#term-relu)
- **Fully Connected Layer**: A linear layer where every input feature connects to every output feature, computed as y = Wx + b. Role: Mixes, expands, or reduces features as a basic neural-network linear building block. [Glossary](../site/en/glossary.html#term-fully-connected-layer)
- **Loss**: A scalar measuring the gap between a model's prediction and the target. Role: Gives training an optimizable quantity to reduce. [Glossary](../site/en/glossary.html#term-loss)

## Summary

        
Starting from "how do brain neurons work?", we built the simplest perceptron (weighted sum + hard threshold), found that it is not differentiable and has weak expressive power, and replaced the hard threshold with smooth activation functions and a learnable bias. A neuron is a weighted sum plus an activation, and stacking many neurons gives a neural network.

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
             Run it: build a neuron by hand
          </div>
```text
uv run python labs/05_neuron.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">Build a neuron by hand and see what the weights, bias, and activation function each do.</p>
        </div>
        
        
### Code walkthrough: the core of 05_neuron.py

```python
x = torch.tensor([0.5, 0.3])  # 2 inputs
w = torch.tensor([0.8, -0.5])  # 2 weights (parameters the model learns)
b = torch.tensor(0.1)  # bias
z = torch.dot(x, w) + b  # weighted sum = x·w + b
output = torch.relu(z)  # activation: negative values clipped to 0, positive values kept
```
        
A neuron = `weighted sum + activation function`. `torch.dot(x, w)` computes the weighted sum, and `relu` clips negative values to 0 while keeping positive values. Large language models are millions of such neurons stacked together.

<div class="code-ref">Corresponding code: labs/05_neuron.py</div>
<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/neuron-flow.svg" alt="The computation of a single neuron" style="width:100%;max-width:900px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px"><strong>Figure 7-2</strong> Weighted sum z = w·x + b, then pass through the activation function y = activation(z)</figcaption>
</figure>

      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">Run it (corresponding lab)</div>
```text
uv run python labs/05_neuron.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">Hand-calculate a neuron's weighted sum and activation value.</p>
        </div>
<figure style="margin:24px 0;text-align:center">
  <img src="../diagrams/neuron-layer.svg" alt="Parameter count of a linear layer: m neurons × (d-dimensional input + 1 bias)" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px"><strong>Figure 7-3</strong> Parameter count = m × (d + 1): the bias is a learnable constant carried by each neuron, not an extra neuron; it lets the decision boundary shift.</figcaption>
</figure>

A single-layer perceptron can only produce one straight line. The next two figures look at the same set of XOR corner points: in the 2D plot, no matter which line you choose, at least one point is misclassified; in the 3D plot, a hidden layer uses two ReLUs to compute x−y and y−x, adds their outputs to get |x−y|, and folds along the diagonal x=y, so all four corner points match at once.

<figure class="chart-figure" data-chart="xor-boundary" data-fallback="../diagrams/xor-boundary.svg">
  <div class="chart-stage" role="img" aria-label="The four corner points of XOR: the line x+y=0.5 puts (0,0) on the 0 side and the other three on the 1 side, getting at most 3 right"></div>
  <noscript><img src="../diagrams/xor-boundary.svg" alt="The four corner points of XOR: the line x+y=0.5 gets 3 right and misclassifies (1,1)"></noscript>
  <figcaption>Figure 7-4 The four XOR corner points are arranged in diagonal pairs (points above the line are classified as class 1): this line puts (0,0) on the 0 side and the other three on the 1 side, so (1,1), whose true label is 0, is still misclassified; one straight line can get at most 3 right.</figcaption>
</figure>

<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">Drag it (interactive)</div>
<p style="margin:0 0 6px">Drag either endpoint or the midpoint of the line and watch how many of the four corner points are classified correctly. No matter how you drag it, at most 3 can be right.</p>
<p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)"><a href="site/demos/xor-boundary.html" target="_blank">Open the XOR line demo →</a></p>
</div>



<figure class="chart-figure" data-chart="xor-hidden-layer" data-fallback="../diagrams/xor-hidden-layer.svg">
  <div class="chart-stage" role="img" aria-label="The XOR problem: a single linear layer cannot separate the classes; after adding a hidden layer, several half-planes combine into a separable region"></div>
  <noscript><img src="../diagrams/xor-hidden-layer.svg" alt="The XOR problem: a single linear layer cannot separate the classes; after adding a hidden layer, several half-planes combine into a separable region"></noscript>
  <figcaption>Figure 7-5 The XOR truth table gives equal values on the diagonals: a single plane cannot match all four corner points at once; a hidden layer uses two ReLUs to fold a crease along the diagonal, so all four corner points match simultaneously.</figcaption>
</figure>

## Common Mistakes

- **Treating the bias as an optional decoration.** Without `b`, the decision boundary is forced through the origin, and many datasets cannot be separated at all.
- **Training directly with a step function.** A step function has a gradient of 0 almost everywhere, so parameters receive no update signal.
- **Assuming a single layer can solve XOR.** One straight line cannot separate the two XOR classes; a hidden layer is required.
- **Treating a "neuron" as a biological neuron.** It is only a weighted sum plus a nonlinearity; do not use biological intuition to infer its capabilities.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can write `y = activation(w·x + b)` and state the shape of each symbol;
- [ ] I can explain how the bias shifts the activation threshold;
- [ ] I can draw a line to show why one straight line cannot separate XOR;
- [ ] I can explain why the hard threshold should be replaced with a smooth activation;
- [ ] I can run `labs/05_neuron.py` successfully and change `b` to observe whether the neuron is activated.

<div class="think-box exercise-box" id="exercises-ch6">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>Write the forward formula of a neuron and explain the role of the bias b.</li>
            <li>Why can't a single perceptron solve the XOR problem?</li>
          <li>Run `labs/05_neuron.py`, change the bias `b` from 0.1 to -3, record how the output and activation state change, and explain the bias's role in the decision boundary.</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>y = activation(w·x + b); the bias shifts the activation threshold, so the neuron does not have to be activated only near the origin.</li>
              <li>XOR is not linearly separable: no single straight line can separate the two classes; at least one hidden layer is needed to form a nonlinear boundary.</li>
              <li>Making the bias smaller effectively shifts the activation threshold to the right, so the same input is less likely to activate the neuron and the output flips (with b=0.1 the output is 0.35; with b=-3, ReLU outputs 0). Geometrically, the bias determines how far the decision boundary is from the origin. Without a bias, the boundary is forced through the origin, and many datasets cannot be separated at all.</li></ol>
          </details>
        </div>
