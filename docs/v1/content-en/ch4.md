---
id: ch4
order: 4
number: '05'
section: Math Foundations
title: Gradients and Gradient Descent
nav_title: Gradient Descent
subtitle: Going downhill blindfolded to find the lowest point
level: Beginner
path: Main track
math_level: 3
code_level: 2
visual_min: 3
practice_min: 3
archetype: concept
duration: 30
prereq:
- ch3
objectives:
- Explain which direction the gradient points and why the update subtracts the gradient
- Tell from a loss curve whether the learning rate is too large, too small, or just right
- Hand-calculate one update step w ← w − lr × dL/dw
objective_exercises:
- [2]
- [1]
- [3]

labs:
- labs/03_gradient.py
- labs/22_optimizers.py
commands:
- uv run python labs/03_gradient.py
- uv run python labs/22_optimizers.py
format: markdown---

<div class="callout callout-tip">
<div class="callout-title">Stuck?</div>
          <p style="margin:0">First read <a href="basics.html#basic4">Basics 4: Gradients and Optimizers</a>, get comfortable with "take a step down the steepest slope," and come back.</p>
        </div>

        
<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 490" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Actual trajectory of gradient descent on y=x²: starting at x=3 with learning rate 0.2, after 10 steps along the negative gradient x is about 0.018, close to the minimum at 0">
  <title>Gradient descent trajectory: y=x², lr=0.2, 10 steps</title>
  <style>
    @keyframes ch4-trace { 0% { stroke-dashoffset: 0; stroke: #F59E0B; } 92% { stroke-dashoffset: -83; stroke: #F59E0B; } 100% { stroke-dashoffset: -90; stroke: transparent; } }
    @keyframes ch4-final { 0%, 100% { fill: #22C55E; } 45% { fill: #166534; } }
    .ch4-trace { stroke: transparent; stroke-width: 5; stroke-dasharray: 10 90; animation: ch4-trace 4s linear 1 both; }
    .ch4-final { animation: ch4-final 0.8s ease-out 3.9s 1 both; }
    @media (prefers-reduced-motion: reduce) {
      .ch4-trace { display: none; }
      .ch4-final { animation: none; }
    }
  </style>
  <defs>
    <marker id="arrow-ch4-axis" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#5A6172"/></marker>
  </defs>
  <text x="40" y="30" font-size="16" font-weight="700" fill="#1A1F2E">Gradient descent trajectory: y = x², lr = 0.2, 10 steps</text>
  <text x="40" y="52" font-size="14" fill="#5A6172">Start x = 3; update rule x ← x − 0.2 × 2x = 0.6x; after 10 steps x ≈ 0.018 (close to 0)</text>
  <polyline points="90.0,94.0 103.8,119.8 117.5,144.5 131.2,168.1 145.0,190.6 158.8,212.0 172.5,232.2 186.2,251.5 200.0,269.6 213.8,286.6 227.5,302.5 241.2,317.3 255.0,331.0 268.8,343.6 282.5,355.1 296.2,365.6 310.0,374.9 323.8,383.1 337.5,390.2 351.2,396.3 365.0,401.2 378.8,405.1 392.5,407.8 406.2,409.5 420.0,410.0 433.8,409.5 447.5,407.8 461.2,405.1 475.0,401.2 488.8,396.3 502.5,390.2 516.2,383.1 530.0,374.9 543.8,365.6 557.5,355.1 571.2,343.6 585.0,331.0 598.8,317.3 612.5,302.5 626.2,286.6 640.0,269.6 653.8,251.5 667.5,232.2 681.2,212.0 695.0,190.6 708.8,168.1 722.5,144.5 736.2,119.8 750.0,94.0" fill="none" stroke="#5A6172" stroke-width="1.5"/>
  <line x1="78" y1="410" x2="790" y2="410" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow-ch4-axis)" data-fixed="true"/>
  <line x1="90" y1="410" x2="90" y2="70" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow-ch4-axis)" data-fixed="true"/>
  <line x1="90" y1="410" x2="90" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="200" y1="410" x2="200" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="310" y1="410" x2="310" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="420" y1="410" x2="420" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="530" y1="410" x2="530" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="640" y1="410" x2="640" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="750" y1="410" x2="750" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="84" y1="410" x2="90" y2="410" stroke="#5A6172" stroke-width="1"/>
  <line x1="84" y1="304.7" x2="90" y2="304.7" stroke="#5A6172" stroke-width="1"/>
  <line x1="84" y1="199.4" x2="90" y2="199.4" stroke="#5A6172" stroke-width="1"/>
  <line x1="84" y1="94" x2="90" y2="94" stroke="#5A6172" stroke-width="1"/>
  <text x="90" y="452" text-anchor="middle" font-size="14" fill="#5A6172">−3</text>
  <text x="200" y="452" text-anchor="middle" font-size="14" fill="#5A6172">−2</text>
  <text x="310" y="452" text-anchor="middle" font-size="14" fill="#5A6172">−1</text>
  <text x="420" y="452" text-anchor="middle" font-size="14" fill="#5A6172">0</text>
  <text x="530" y="452" text-anchor="middle" font-size="14" fill="#5A6172">1</text>
  <text x="640" y="452" text-anchor="middle" font-size="14" fill="#5A6172">2</text>
  <text x="750" y="452" text-anchor="middle" font-size="14" fill="#5A6172">3</text>
  <text x="78" y="414" text-anchor="end" font-size="14" fill="#5A6172">0</text>
  <text x="78" y="308.7" text-anchor="end" font-size="14" fill="#5A6172">3</text>
  <text x="78" y="203.4" text-anchor="end" font-size="14" fill="#5A6172">6</text>
  <text x="78" y="98" text-anchor="end" font-size="14" fill="#5A6172">9</text>
  <text x="790" y="474" text-anchor="end" font-size="14" fill="#5A6172">Parameter x →</text>
  <text x="58" y="240" text-anchor="middle" font-size="14" fill="#5A6172" transform="rotate(-90 58 240)">Loss = x²</text>
  <line x1="750.0" y1="94.0" x2="618.0" y2="296.2" stroke="#3B82F6" stroke-width="2.5"/>
  <polygon points="618.0,296.2 620.4,283.4 628.8,288.9" fill="#3B82F6"/>
  <line x1="618.0" y1="296.2" x2="538.8" y2="369.0" stroke="#3B82F6" stroke-width="2.5"/>
  <polygon points="538.8,369.0 544.3,357.2 551.0,364.6" fill="#3B82F6"/>
  <line x1="538.8" y1="369.0" x2="491.3" y2="395.3" stroke="#3B82F6" stroke-width="2.5"/>
  <polygon points="491.3,395.3 499.4,385.1 504.2,393.9" fill="#3B82F6"/>
  <line x1="491.3" y1="395.3" x2="462.8" y2="404.7" stroke="#3B82F6" stroke-width="2"/>
  <line x1="462.8" y1="404.7" x2="445.7" y2="408.1" stroke="#3B82F6" stroke-width="2"/>
  <line x1="445.7" y1="408.1" x2="435.4" y2="409.3" stroke="#3B82F6" stroke-width="2"/>
  <line x1="435.4" y1="409.3" x2="429.2" y2="409.8" stroke="#3B82F6" stroke-width="2"/>
  <line x1="429.2" y1="409.8" x2="425.5" y2="409.9" stroke="#3B82F6" stroke-width="2"/>
  <line x1="425.5" y1="409.9" x2="423.3" y2="410.0" stroke="#3B82F6" stroke-width="2"/>
  <line x1="423.3" y1="410.0" x2="422.0" y2="410.0" stroke="#3B82F6" stroke-width="2"/>
  <path class="ch4-trace" d="M750 94 L618 296.2 L538.8 369 L491.3 395.3 L462.8 404.7 L445.7 408.1 L435.4 409.3 L429.2 409.8 L425.5 409.9 L423.3 410 L422 410" pathLength="100" fill="none"/>
  <circle cx="750.0" cy="94.0" r="6" fill="#3B82F6"/>
  <circle cx="618.0" cy="296.2" r="3.5" fill="#3B82F6"/>
  <circle cx="538.8" cy="369.0" r="3.5" fill="#3B82F6"/>
  <circle cx="491.3" cy="395.3" r="3.5" fill="#3B82F6"/>
  <circle cx="462.8" cy="404.7" r="3.5" fill="#3B82F6"/>
  <circle cx="445.7" cy="408.1" r="3.5" fill="#3B82F6"/>
  <circle cx="435.4" cy="409.3" r="3.5" fill="#3B82F6"/>
  <circle cx="429.2" cy="409.8" r="3.5" fill="#3B82F6"/>
  <circle cx="425.5" cy="409.9" r="3.5" fill="#3B82F6"/>
  <circle cx="423.3" cy="410.0" r="3.5" fill="#3B82F6"/>
  <circle class="ch4-final" cx="422.0" cy="410.0" r="6" fill="#22C55E"/>
  <text x="738" y="82" text-anchor="end" font-size="14" fill="#1D4ED8">Start: x = 3, Loss = 9</text>
  <text x="600" y="286" text-anchor="end" font-size="14" fill="#1D4ED8">Step 1: x = 1.8</text>
  <text x="515" y="352" text-anchor="end" font-size="14" fill="#1D4ED8">Step 2: x = 1.08</text>
  <text x="479" y="390" text-anchor="end" font-size="14" fill="#1D4ED8">Step 3: x = 0.648</text>
  <text x="408" y="432" text-anchor="end" font-size="14" fill="#15803D">Step 10: x ≈ 0.018, close to 0</text>
</svg>
          <p class="figure-caption"><strong>Figure 5-1</strong> Actual trajectory of gradient descent on y=x²: the figure uses lr=0.2 and 10 steps; the orange-yellow highlight moves along the trajectory from the start toward the minimum to help you see the descent direction. When "reduce motion" is enabled, the animation is turned off and the trajectory stays visible as a static path. The worked example in the text uses lr=0.1 and the same update rule, only with a different step size.</p>
        </div>
        
### Opening question

        
The goal of neural network training is to make the "prediction error" (the loss function) as small as possible. Imagine the loss function is a valley, and we are standing somewhere on its slope, blindfolded. How do we reach the lowest point of the valley?

        
### Minimal approach: random wandering

        
The simplest idea: pick a random direction, take a step, keep going if the loss went down, and back off and try another direction if it went up. But this is far too inefficient. If the valley has 1 million parameter dimensions, random wandering could take hundreds of millions of steps to reach the bottom.

        
### Finding the gap: random directions are too inefficient

        
The problem with random wandering is that it ignores information about the shape of the slope. In fact, even though we are blindfolded, we can feel the slope under our feet: which direction goes uphill and which goes downhill. If we can find the steepest downhill direction and walk straight that way, we will get to the bottom much faster.

        
### Iteration: the gradient is the steepest uphill direction

        
The **gradient** is the "steepest uphill direction" of a function at a given point. It is a vector whose components are the partial derivatives of the function with respect to each parameter. The gradient points in the direction in which the function value grows fastest.

        
Since the gradient points uphill, the **opposite of the gradient** is the steepest downhill direction. To make the loss smaller, take a step in the direction opposite to the gradient. That is **gradient descent**.

<div class="callout callout-tip">
<div class="callout-title">Walk through it with y=x²</div>
          <p style="margin:0 0 8px">Suppose the loss function is y=x², with its minimum at x=0. We are standing at x=3.</p>
          <p style="margin:0 0 8px">The gradient (derivative) = 2x = 6, pointing uphill (in the direction of increasing x).</p>
          <p style="margin:0 0 8px">Take a step in the opposite direction: x_new = x - learning rate × gradient = 3 - 0.1×6 = 2.4</p>
          <p style="margin:0">Compute the gradient again: 4.8, then take another step: x=2.4-0.1×4.8=1.92... approaching 0 step by step.</p>
        </div>

        
### The three steps of gradient descent

        
**Step 1**: Compute the gradient at the current position (the partial derivative for each parameter).

**Step 2**: Take a step in the direction opposite to the gradient, with step size = learning rate × gradient.

**Step 3**: Repeat until you reach the bottom of the valley.

        
### Learning rate: how big should each step be

        
The step size is controlled by the **learning rate**, one of the most important hyperparameters in training:

        
- **Learning rate too small**: progress is slow, many steps are needed to converge, and training takes a long time.
- **Learning rate too large**: it easily overshoots the minimum, or even bounces back and forth across the valley until training diverges (each step goes higher).

        
In practice, training often uses a **learning rate schedule**: first Warmup (increase slowly from 0 to avoid unstable gradients early on), then Cosine Decay (decrease gradually along a cosine curve, shrinking the step near the bottom). It is like driving a car: accelerate gently at the start and brake gently as you approach your destination.

        
### From SGD to Adam: the evolution of optimizers

        
The simplest form of gradient descent is SGD (stochastic gradient descent), which computes gradients from a small batch of data at a time. But SGD has problems: it moves slowly in a "gentle valley" and tends to oscillate in a "steep canyon".

        
So people invented various optimizers:

        
- **Momentum**: adds "inertia" to the gradient, so previous gradient directions influence the current step, reducing oscillation and speeding up convergence. Like a ball rolling down a hill, it moves faster and faster.
- **Adam**: combines Momentum (the first moment) with a moving average of squared gradients (the second moment), automatically adjusting the learning rate for each parameter. It is the most widely used optimizer today, and large model training almost always uses AdamW (Adam + weight decay).

        
### Gradient descent in real models

        
Real models have millions of parameters, and the pipeline is: the forward pass computes the loss → backpropagation computes the gradient for each parameter (see <a href="ch9.html">Chapter 10: Backpropagation</a>) → the optimizer updates the parameters. You do not need to compute gradients by hand; PyTorch's `backward()` does it for you.

        
## Knowledge Cards

### Card 1: How do slope, difference quotient, and gradient connect?

- **Question**: How are slope, difference quotient, and gradient connected?
- **30-second intuition**: Slope tells you how steep the hill is; the gradient tells you which way is steepest to climb.
- **Look at the figure**: Figure 5-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: For y=x² near x=1, take 1 and 1.1 and compute the difference quotient (1.21−1)/0.1.
- **One-sentence definition**: A difference quotient is the average slope between two points; the gradient is the direction in which a multivariable function rises fastest.
- **Common misconception**: Forgetting `zero_grad()`.
- **Check question**: Can you explain which direction the gradient points and why the update subtracts the gradient?

### Card 2: What happens when the learning rate is too large or too small?

- **Question**: What happens when the learning rate is too large or too small?
- **30-second intuition**: On the way down, steps that are too big overshoot the valley, while steps that are too small leave you walking until dark.
- **Look at the figure**: Figure 5-2. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Take three steps each with 0.001, 0.1, and 1.0, and draw the trajectories to compare.
- **One-sentence definition**: The learning rate controls how far each step moves along the gradient, balancing between oscillation and slowness.
- **Common misconception**: Treating the learning rate as "bigger is faster".
- **Check question**: Can you hand-calculate one step `w ← w − lr × dL/dw` and predict whether the loss will increase or decrease?

### Card 3: What are the three steps of one gradient descent update?

- **Question**: What are the three steps of one gradient descent update?
- **30-second intuition**: Look at the path, take a step, look again, and repeat.
- **Look at the figure**: Figure 5-3. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Start at w=0.5 with a gradient of 0.4 and a learning rate of 0.1, and compute the updated w.
- **One-sentence definition**: Compute the gradient, update the parameters using the learning rate, and recompute the loss: three steps per round.
- **Common misconception**: Getting the gradient direction backwards.
- **Check question**: Can you describe the shape of the loss curve when the learning rate is too large and when it is too small?

## Terminology Cards

- **Gradient**: A vector of partial derivatives pointing in the direction of steepest increase. Role: Tells training which way and how much to adjust each parameter. [Glossary](../site/en/glossary.html#term-gradient)
- **Learning Rate**: The step size taken along the negative Gradient when updating parameters. Role: Controls training speed and stability: too large oscillates, too small crawls. [Glossary](../site/en/glossary.html#term-learning-rate)
- **Backpropagation**: The process of applying the chain rule backward from Loss to compute every parameter's Gradient. Role: Gives all parameters in a large network an update direction. [Glossary](../site/en/glossary.html#term-backpropagation)
- **Optimizer**: An algorithm such as SGD or AdamW that updates model parameters from Gradients. Role: Decides how parameters move each step and maintains momentum or second-order statistics. [Glossary](../site/en/glossary.html#term-optimizer)
- **Warmup**: Gradually raising the Learning Rate from a small value to its target during early training. Role: Reduces early-training divergence from unstable parameters and Optimizer state. [Glossary](../site/en/glossary.html#term-warmup)

## Summary

        
Starting from "how do you get down a hill blindfolded?", we found that random wandering is inefficient, so we used slope information: the gradient. The gradient points uphill, its opposite points downhill, and walking that way is gradient descent. The learning rate controls the step size, and optimizers such as Adam make the walk smarter. This is the core algorithm behind neural network training.

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
             Run it: walk through gradient descent by hand
          </div>
```text
uv run python labs/03_gradient.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">Use y=x² to walk through gradient descent by hand and compare learning rates that are too large and too small.</p>
        </div>
        
        
### Code walkthrough: the core of 03_gradient.py

```python
x = torch.tensor(3.0, requires_grad=True)  # mark that we need gradients
y = x**2  # forward pass: y = x²
y.backward()  # backward pass: computes dy/dx automatically
print(x.grad)  # gradient = 2x = 6.0

with torch.no_grad():
    x -= lr * x.grad  # gradient descent: move opposite to the gradient
x.grad.zero_()  # clear the gradient so the next step does not accumulate
```
        
`requires_grad=True` tells PyTorch to track this variable; `.backward()` computes the gradient automatically using the chain rule, and `x.grad` holds the computed gradient. When updating parameters, use `torch.no_grad()` to pause gradient tracking. After the update, you must call `x.grad.zero_()`, or the next step's gradient will accumulate on top of the old one.

<div class="code-ref">Corresponding code: labs/03_gradient.py</div>
      
<figure class="chart-figure" data-chart="gradient-descent" data-fallback="../diagrams/gradient-descent.svg">
  <div class="chart-stage" role="img" aria-label="Gradient descent animation"></div>
  <noscript><img src="../diagrams/gradient-descent.svg" alt="Gradient descent animation"></noscript>
  <figcaption>Figure 5-2 Same starting point x=3: with lr=0.05, after ten steps x≈1.05 and descent is slow; with lr=0.2 it converges steadily; with lr=0.9 it bounces back and forth across the bottom.</figcaption>
</figure>
        
[Open the gradient descent demo →](../site/demos/gradient.html)

<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">Run it (corresponding lab)</div>
```text
uv run python labs/03_gradient.py
uv run python labs/22_optimizers.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">Compare convergence across learning rates and across SGD, Momentum, and Adam.</p>
        </div>

<figure class="chart-figure" data-chart="optimizer-comparison" data-fallback="../diagrams/optimizer-comparison.svg">
  <div class="chart-stage" role="img" aria-label="3D comparison of the optimization trajectories of SGD, Momentum, and Adam on an elongated valley"></div>
  <noscript><img src="../diagrams/optimizer-comparison.svg" alt="Same starting point, three ways to move: comparison of convergence paths for SGD, Momentum, and Adam on an elongated valley"></noscript>
  <figcaption>Figure 5-3 Same starting point (9, 1): trajectories of three optimizers on the elongated valley L=(x²+20y²)/2. Momentum overshoots back and forth in the steep direction, SGD descends steadily, and Adam converges fastest with its adaptive step sizes.</figcaption>
</figure>
        
## Common Mistakes

- **Forgetting `zero_grad()`.** PyTorch accumulates gradients by default; not zeroing them silently multiplies the effective learning rate.
- **Treating the learning rate as "bigger is faster".** Too large and it oscillates or even diverges; too small and the model appears not to be learning at all.
- **Reversing the gradient direction.** The gradient points uphill, so the update must subtract it; writing an addition makes the loss climb steadily.
- **Watching only the loss and not the parameters.** The loss may look flat while the parameters are already blowing up; watch the gradient norm as well.
- **Computing gradients on the full dataset at once.** GPU memory and time cannot afford it; mini-batches are the standard approach.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can explain which direction the gradient points and why the update subtracts the gradient;
- [ ] I can hand-calculate one step `w ← w − lr × dL/dw` and predict whether the loss will increase or decrease;
- [ ] I can describe the shape of the loss curve when the learning rate is too large and when it is too small;
- [ ] I can explain what problem Momentum and Adam each solve;
- [ ] I can run `labs/03_gradient.py` successfully and explain how trajectories differ under different learning rates.

<div class="think-box exercise-box" id="exercises-ch4">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>What happens when the learning rate is too large and when it is too small?</li>
            <li>The gradient points in the direction where the loss rises fastest, so why does the parameter update subtract the gradient?</li>
          <li>Run `labs/03_gradient.py`, change the objective function from y=x² to y=(x-2)² (moving the minimum to x=2), run the three experiment segments again, record where x finally settles, and explain what the gradient formula becomes.</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>Too large and the updates easily oscillate or even diverge; too small and convergence is very slow, so you may never reach the bottom.</li>
              <li>Because we want the loss to decrease, we move along the negative gradient direction: w ← w − lr × dL/dw.</li>
              <li>The gradient becomes dy/dx = 2(x-2), with the minimum at x=2; in all three runs x moves toward 2 (with a learning rate of 0.9, it oscillates around 2).</li></ol>
          </details>
        </div>
