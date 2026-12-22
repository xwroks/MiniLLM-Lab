---
id: ch9
order: 9
number: '10'
section: Neural Networks
title: Backpropagation
nav_title: Backpropagation
subtitle: How the output layer's error is traced back to the first layer
level: Core
path: Main track
math_level: 3
code_level: 2
visual_min: 3
practice_min: 3
archetype: concept
duration: 30
prereq:
- ch8
objectives:
- Derive the gradients of a two-layer network by hand using the chain rule
- Explain why the forward pass must save intermediate activations and what that costs
- Explain what backpropagation (backward), parameter updates (step), and gradient zeroing (zero_grad) each do, and what happens if you do not zero the gradients
objective_exercises:
- [1]
- [1]
- [2,3]

labs:
- labs/08_backprop.py
commands:
- uv run python labs/08_backprop.py
format: markdown---

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 420" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Computation graph and backpropagation: blue solid lines are the forward data flow; red dashed lines are the backward gradient flow, red dots mark the source of each gradient, and red arrows point to the receiving node">
  <title>Computation graph and backpropagation: forward in blue solid lines, backward in red dashed lines</title>
  <style>
    @keyframes red-flow { from { stroke-dashoffset: 0; } to { stroke-dashoffset: -24; } }
    .red-flow { animation: red-flow 2.4s linear infinite; }
    @media (prefers-reduced-motion: reduce) { .red-flow { animation: none; } }
  </style>
  <defs>
    <marker id="arrow9" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#3B82F6"/></marker>
    <marker id="arrow9r" markerUnits="userSpaceOnUse" markerWidth="12" markerHeight="9" refX="11" refY="4.5" orient="auto"><polygon points="0 0,9 4.5,0 9" fill="#EF4444"/></marker>
  </defs>
  <rect x="60" y="70" width="110" height="50" rx="9" fill="#EEF2FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="115" y="91" text-anchor="middle" font-size="15" font-weight="700" fill="#1D4ED8">Input x</text>
  <text x="115" y="108" text-anchor="middle" font-size="14" fill="#5A6172">Scalar</text>
  <rect x="60" y="190" width="110" height="50" rx="9" fill="#EEF2FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="115" y="211" text-anchor="middle" font-size="15" font-weight="700" fill="#1D4ED8">Parameter w</text>
  <text x="115" y="228" text-anchor="middle" font-size="14" fill="#5A6172">Trainable</text>
  <rect x="270" y="115" width="140" height="70" rx="9" fill="#E0E7FF" stroke="#4F46E5" stroke-width="2"/>
  <text x="340" y="143" text-anchor="middle" font-size="15" font-weight="700" fill="#4338CA">Multiply</text>
  <text x="340" y="162" text-anchor="middle" font-size="14" fill="#5A6172">z = x · w</text>
  <rect x="470" y="115" width="130" height="70" rx="9" fill="#ECFEFF" stroke="#06B6D4" stroke-width="2"/>
  <text x="535" y="143" text-anchor="middle" font-size="15" font-weight="700" fill="#0E7490">Activation</text>
  <text x="535" y="162" text-anchor="middle" font-size="14" fill="#5A6172">y = f(z)</text>
  <rect x="660" y="115" width="150" height="70" rx="9" fill="#FEF2F2" stroke="#EF4444" stroke-width="2"/>
  <text x="735" y="143" text-anchor="middle" font-size="15" font-weight="700" fill="#B91C1C">Loss</text>
  <text x="735" y="162" text-anchor="middle" font-size="14" fill="#5A6172">L = (y − t)²</text>
  <!-- Forward: blue solid lines -->
  <line x1="170" y1="95" x2="270" y2="135" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow9)"/>
  <line x1="170" y1="215" x2="270" y2="165" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow9)"/>
  <line x1="410" y1="150" x2="470" y2="150" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow9)"/>
  <line x1="600" y1="150" x2="660" y2="150" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow9)"/>
  <!-- Backward segment 1: loss → activation, entering at the bottom right of activation -->
  <path class="red-flow" d="M735 185 L735 245 L585 245 L585 192" fill="none" stroke="#EF4444" stroke-width="2.5" stroke-dasharray="7 5"/>
  <line x1="585" y1="192" x2="585" y2="185" stroke="#EF4444" stroke-width="2.5" marker-end="url(#arrow9r)" data-fixed="true"/>
  <circle cx="735" cy="185" r="3.5" fill="#EF4444"/>
  <text x="650" y="235" text-anchor="middle" font-size="14" fill="#DC2626">∂L/∂y = 2(y−t)</text>
  <!-- Backward segment 2: activation → multiply, leaving from the bottom left of activation -->
  <path class="red-flow" d="M470 185 L470 300 L390 300 L390 192" fill="none" stroke="#EF4444" stroke-width="2.5" stroke-dasharray="7 5"/>
  <line x1="390" y1="192" x2="390" y2="185" stroke="#EF4444" stroke-width="2.5" marker-end="url(#arrow9r)" data-fixed="true"/>
  <circle cx="470" cy="185" r="3.5" fill="#EF4444"/>
  <text x="430" y="322" text-anchor="middle" font-size="14" fill="#DC2626">∂L/∂z = ∂L/∂y · f′(z)</text>
  <!-- Backward segment 3a: multiply → w, leaving from the bottom left of multiply -->
  <path class="red-flow" d="M290 185 L290 355 L115 355 L115 247" fill="none" stroke="#EF4444" stroke-width="2.5" stroke-dasharray="7 5"/>
  <line x1="115" y1="247" x2="115" y2="240" stroke="#EF4444" stroke-width="2.5" marker-end="url(#arrow9r)" data-fixed="true"/>
  <circle cx="290" cy="185" r="3.5" fill="#EF4444"/>
  <text x="200" y="345" text-anchor="middle" font-size="14" fill="#DC2626">∂L/∂w = ∂L/∂z · x</text>
  <!-- Backward segment 3b: multiply → x, leaving from the top left of multiply -->
  <path class="red-flow" d="M300 115 L300 40 L115 40 L115 62" fill="none" stroke="#EF4444" stroke-width="2.5" stroke-dasharray="7 5"/>
  <line x1="115" y1="62" x2="115" y2="70" stroke="#EF4444" stroke-width="2.5" marker-end="url(#arrow9r)" data-fixed="true"/>
  <circle cx="300" cy="115" r="3.5" fill="#EF4444"/>
  <text x="225" y="30" text-anchor="middle" font-size="14" fill="#DC2626">∂L/∂x = ∂L/∂z · w</text>
  <text x="220" y="382" text-anchor="middle" font-size="15" fill="#3B82F6">Blue solid: forward data flow</text>
  <text x="610" y="382" text-anchor="middle" font-size="15" fill="#DC2626">Red dashed: backward gradient flow (dot = source, arrow = destination)</text>
  <text x="450" y="402" text-anchor="middle" font-size="14" fill="#5A6172">Backward order: ∂L/∂y → ∂L/∂z → ∂L/∂w / ∂L/∂x; x is not trainable, but its gradient still flows onward.</text>
</svg>
<p class="figure-caption"><strong>Figure 10-1</strong> Computation graph and backpropagation: the forward pass uses blue solid lines to compute z, y, and L; the backward pass uses red dashed lines to propagate ∂L/∂y, ∂L/∂z, ∂L/∂x, and ∂L/∂w back layer by layer. x is not a trainable parameter, but its gradient is still propagated onward.</p>
</div>
        
### Opening question

        
Gradient descent needs to know the gradient of every parameter: the partial derivative of the loss with respect to that parameter. But a neural network has millions of parameters nested layer upon layer, so how do we compute all the gradients efficiently? How do we "trace back" an error at the output layer to a particular weight in the first layer and tell it how much responsibility it bears?

        
### Minimal approach: compute a partial derivative by hand for every parameter

        
The most naive idea: compute the partial derivative for each parameter from the definition. Add a tiny ε to the parameter, see how much the loss changes, and divide by ε. But that requires millions of forward passes, each running the entire network, which is far too slow to be practical.

        
### Finding the gap: numerical differentiation is too slow

        
A network with 1 million parameters would need 1 million forward passes to compute gradients by numerical differentiation. If each forward pass takes a few seconds, computing one gradient takes tens of days. We need a smarter method that computes the gradients of all parameters in one go.

        
### Iteration: the chain rule + backpropagation

        
Calculus has the **chain rule**: the derivative of a composite function equals the product of the derivatives of its layers. A neural network is one giant composite function, so we can use the chain rule to compute gradients layer by layer from the end back to the start. This is **backpropagation**.

        
### The two steps of backpropagation

        
**Step 1: forward propagation.** Run from the input to the output, computing layer by layer and saving each layer's intermediate results (activation values, weighted sums, and so on). Finally, compute the loss.

        
**Step 2: backward propagation.** Start at the output layer, first compute the gradient of the loss with respect to the output, then propagate layer by layer toward the input using the chain rule. Each layer uses the gradient passed from the layer after it and its own saved intermediate results to compute the gradients of its parameters, then passes the gradient to the previous layer.

<div class="callout callout-tip">
<div class="callout-title">Walk through a two-layer network</div>
          <p style="margin:0 0 8px">Network: input x → hidden layer h=σ(W1·x+b1) → output y=W2·h+b2 → loss L</p>
          <p style="margin:0 0 8px">Forward: compute h and y and save them. Compute L.</p>
          <p style="margin:0 0 8px">Backward: first compute ∂L/∂y, then ∂L/∂W2 = ∂L/∂y · hᵀ and ∂L/∂h = W2ᵀ · ∂L/∂y</p>
          <p style="margin:0 0 8px">Then through the activation: ∂L/∂z1 = ∂L/∂h ⊙ σ'(z1), where z1 = W1·x+b1</p>
          <p style="margin:0">Then the weights: ∂L/∂W1 = ∂L/∂z1 · xᵀ. One forward pass plus one backward pass computes all the gradients.</p>
        </div>

        
### Why is it called "backpropagation"?

        
Because gradients are computed in the opposite direction from the data flow. Data flows from the input to the output (forward), while gradients flow from the output to the input (backward). Each layer's gradient depends on the next layer's gradient, so computation must go from the end back to the start. Each layer only needs to remember its inputs and outputs from the forward pass; when it receives the gradient from the next layer, it uses the chain rule to compute the gradients of its own parameters and passes them farther back.

        
### Vanishing and exploding gradients

        
Backpropagation multiplies gradients layer by layer. If each layer's gradient is less than 1, multiplying through dozens of layers drives the gradient toward 0: **vanishing gradients**, and the earlier layers learn nothing. If each layer's gradient is greater than 1, multiplying through dozens of layers makes the gradient explode: **exploding gradients**, and training becomes unstable. This is why deep networks need residual connections, LayerNorm, good initialization, and other techniques to keep gradients flowing smoothly (covered in detail in the Transformer chapter).

        
### What backward, zero_grad, and step each do

`loss.backward()` walks the computation graph backward from the loss and accumulates each parameter's gradient into `.grad`; it does not change the parameters itself. `optimizer.zero_grad()` clears the leftovers from the previous round before the next backward pass (PyTorch accumulates gradients by default). Only optimizer.step() updates the parameters. The order is fixed: `zero_grad() → backward() → step()`. Skipping the zeroing quietly adds the historical gradients into the current update as well.

The forward pass must save intermediate activations (each layer's input, the softmax denominator, and so on) so that gradient computation in the backward pass can reuse them directly instead of recomputing. The cost is GPU memory: activation usage grows linearly with batch size, sequence length, hidden dimension, and number of layers, and during long-context training it is often larger than the parameters themselves. Gradient checkpointing (activation checkpointing) reduces memory by storing less and recomputing more, trading compute time for that memory.

### PyTorch does it for you automatically

        
You do not need to derive backpropagation by hand. PyTorch's `autograd` records the computation graph automatically, and when you call `loss.backward()` it uses the chain rule to compute all parameter gradients. You only need to define the forward pass; backpropagation is free.

## Knowledge Cards

### Card 1: Why does the forward pass need to keep a record?

- **Question**: Why does the forward pass need to keep a record?
- **30-second intuition**: Like a package leaving a scan record at every stop, so when something goes wrong you know which stop lost it.
- **Look at the figure**: Figure 10-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Draw four steps, x→z→a→loss, and write each step's value next to its arrow.
- **One-sentence definition**: The forward pass saves intermediate values and how they were computed, which gives backpropagation the material it needs to compute gradients.
- **Common misconception**: Forgetting `zero_grad()`.
- **Check question**: Can you derive the gradients of a two-layer network by hand using the chain rule?

### Card 2: What is the intuition behind the chain rule?

- **Question**: What is the intuition behind the chain rule?
- **30-second intuition**: Responsibility is shared back one layer at a time: how much the final output was off, multiplied by each link's share of influence.
- **Look at the figure**: Figure 10-2. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: If the gradient of loss with respect to a is 0.5 and the gradient of a with respect to z is 2, compute the gradient of loss with respect to z.
- **One-sentence definition**: The derivative of a composite function is the product of the local derivatives of its layers.
- **Common misconception**: Freezing parameters without turning off `requires_grad`.
- **Check question**: Can you explain why the forward pass must save intermediate activations and what that costs?

### Card 3: Which numbers change in one weight update?

- **Question**: Which numbers change in one weight update?
- **30-second intuition**: Work out the responsibility, scale the penalty by the learning rate, and nudge the weight a little in the right direction.
- **Look at the figure**: Figure 10-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: w=0.5, gradient −0.289, learning rate 0.1: compute the new w=0.529.
- **One-sentence definition**: The new weight equals the old weight minus the learning rate times the gradient.
- **Common misconception**: Training inside `no_grad`.
- **Check question**: Can you explain what `loss.backward()` and `optimizer.step()` each do?

## Terminology Cards

- **Backpropagation**: The process of applying the chain rule backward from Loss to compute every parameter's Gradient. Role: Gives all parameters in a large network an update direction. [Glossary](../site/en/glossary.html#term-backpropagation)
- **Computation Graph**: A directed graph that records a forward computation as nodes and edges. Role: Provides the structure for automatic differentiation and Backpropagation. [Glossary](../site/en/glossary.html#term-computation-graph)
- **Gradient**: A vector of partial derivatives pointing in the direction of steepest increase. Role: Tells training which way and how much to adjust each parameter. [Glossary](../site/en/glossary.html#term-gradient)
- **Loss**: A scalar measuring the gap between a model's prediction and the target. Role: Gives training an optimizable quantity to reduce. [Glossary](../site/en/glossary.html#term-loss)
- **Optimizer**: An algorithm such as SGD or AdamW that updates model parameters from Gradients. Role: Decides how parameters move each step and maintains momentum or second-order statistics. [Glossary](../site/en/glossary.html#term-optimizer)

## Summary
Starting from "how do we compute millions of gradients efficiently?", we found that numerical differentiation is too slow, so we used the chain rule to compute layer by layer from the end back to the start: backpropagation. One forward pass saves intermediate results, and one backward pass computes all gradients. This is the core algorithm of neural network training and the foundation that makes deep learning work.

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            Run it: implement backpropagation yourself
          </div>
```text
uv run python labs/08_backprop.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">Run backpropagation on a two-layer network with autograd, then compute the gradient of W2 by hand and compare it with PyTorch's result.</p>
        </div>
        
        
### Code walkthrough: the core of 08_backprop.py

```python
x = torch.tensor(2.0, requires_grad=True)
g = 2 * x + 1  # intermediate function; when x=2, g=5
y = g**2  # final output, y=25
y.backward()  # backpropagation: dy/dx = dy/dg × dg/dx = 2g × 2 = 10 × 2 = 20
print(x.grad)  # 20.0 (the chain rule does it automatically)
```
        
Chain rule: `dy/dx = dy/dg × dg/dx`. PyTorch's `.backward()` automatically works backward from the output layer; each layer's gradient is computed exactly, with no manual derivation needed.

<div class="code-ref">Corresponding code: labs/08_backprop.py</div>
<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/backprop-flow.svg" alt="Forward propagation and backpropagation" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">The forward pass computes predictions and loss; the backward pass uses the chain rule to propagate the error back layer by layer</figcaption>
</figure>


<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">Run it (corresponding lab)</div>
```text
uv run python labs/08_backprop.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">Compute gradients by hand and compare them with PyTorch autograd.</p>
        </div>
The chapter's main thread in four steps (Figure 10-2): **forward pass computes outputs → compute the loss → differentiate with the chain rule → update parameters**.

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 240" xmlns="http://www.w3.org/2000/svg" role="img" data-static="true" aria-label="The chapter's four main steps: forward → loss → differentiate → update">
  <title>Chapter main thread: forward pass computes outputs → compute the loss → differentiate with the chain rule → update parameters</title>
  <text x="450" y="30" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">Chapter main thread: forward → loss → differentiate → update</text>
  <rect x="30" y="66" width="165" height="82" rx="9" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="112" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#1D4ED8">Step 1</text>
  <text x="112" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">Forward pass</text>
  <line x1="195" y1="107" x2="255" y2="107" stroke="#64748B" stroke-width="2" marker-end="url(#arr9)"/>
  <rect x="255" y="66" width="165" height="82" rx="9" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/>
  <text x="337" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#0E7490">Step 2</text>
  <text x="337" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">Compute loss</text>
  <line x1="420" y1="107" x2="480" y2="107" stroke="#64748B" stroke-width="2" marker-end="url(#arr9)"/>
  <rect x="480" y="66" width="165" height="82" rx="9" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/>
  <text x="562" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#6D28D9">Step 3</text>
  <text x="562" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">Apply chain rule</text>
  <line x1="645" y1="107" x2="705" y2="107" stroke="#64748B" stroke-width="2" marker-end="url(#arr9)"/>
  <rect x="705" y="66" width="165" height="82" rx="9" fill="#FFF7ED" stroke="#EA580C" stroke-width="2"/>
  <text x="787" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#C2410C">Step 4</text>
  <text x="787" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">Update parameters</text>
  <defs><marker id="arr9" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto"><path d="M0,0 L8,4 L0,8 Z" fill="#64748B"/></marker></defs>
  <text x="450" y="190" text-anchor="middle" font-size="13" fill="#5A6172">If you can repeat these four steps in order, you have grasped the chapter's main thread; go back to the text for the details.</text>
</svg>
<p class="figure-caption"><strong>Figure 10-2</strong> Chapter main thread review: forward → loss → differentiate → update. The four steps form a roadmap you can retell; if any step is unclear, go back to the corresponding section.</p>
</div>


## Common Mistakes

- **Forgetting `zero_grad()`.** `.grad` accumulates, so without zeroing, the previous round's gradients are included too.
- **Freezing parameters without turning off `requires_grad`.** You compute gradients for nothing and waste GPU memory, and the optimizer may even update them by mistake.
- **Training inside `no_grad`.** No computation graph is built, so `backward()` errors out.
- **Using in-place operations on intermediate tensors.** The forward values that backpropagation needs get overwritten, so gradients are wrong or an error is raised.
- **Assuming `.grad` holds only this round's gradient.** It is always an accumulated value; it equals the current round's gradient only when paired with zeroing.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can derive the gradients of a two-layer network by hand using the chain rule;
- [ ] I can explain why the forward pass must save intermediate activations and what that costs;
- [ ] I can explain what `loss.backward()` and `optimizer.step()` each do;
- [ ] I can explain the causes of vanishing and exploding gradients and three ways to mitigate them;
- [ ] I can run `labs/08_backprop.py` and match the autograd results against my hand calculation.

<div class="think-box exercise-box" id="exercises-ch9">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>What role does the chain rule play in backpropagation? Why does the forward pass save intermediate activations?</li>
            <li>In PyTorch, what is a parameter's .grad after loss.backward()? Why call zero_grad() before each update round?</li>
          <li>Run `labs/08_backprop.py`, change the input `x` from 2.0 to -1.0, compute `dy/dx` by hand first and then compare it with the output, and explain which factor in the chain rule changed.</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>Backpropagation uses the chain rule to multiply the output-layer error back through each layer's parameters; forward activations are saved so that each layer's gradient can reuse them directly.</li>
              <li>.grad is the gradient of the loss with respect to that parameter; PyTorch accumulates gradients by default, so without zeroing, the previous round's gradients are added in too.</li>
            <li>y=(2x+1)², dy/dx=4(2x+1); when x=-1, g=-1 and dy/dx=-4. The factor that changes is the outer derivative with respect to g, `2g`, while `dg/dx=2` stays unchanged; the chain rule multiplies the two factors, so the sign flips along with it. When your hand calculation and autograd disagree, check the intermediate variable first, not the framework.</li></ol>
          </details>
        </div>
