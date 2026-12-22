---
id: ch8
order: 8
number: '09'
section: Neural Networks
title: Loss Functions
nav_title: Loss Functions
subtitle: Turning "how wrong is it?" into a single number
level: Core
path: Main track
math_level: 3
code_level: 2
visual_min: 3
practice_min: 3
archetype: concept
duration: 20
prereq:
- ch7
objectives:
- Choose the right loss for each task, using mean squared error (MSE) for regression and cross-entropy for classification
- Explain why "confident and wrong" is punished heavily
- Explain what label smoothing changes and what it costs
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
<div class="callout-title">Stuck?</div>
          <p style="margin:0">First read <a href="basics.html#basic8">Basics 8: Loss and Backpropagation</a> to understand how the error travels back through the network.</p>
        </div>

        
### Opening question

        
A neural network predicts a result, and there is a gap between that prediction and the true answer. But "gap" is vague: how large is acceptable? How do you tell the model, "You were badly wrong this time; fix it next time"? We need a definite number to measure how good a prediction is, and that number must be able to guide gradient descent as it optimizes the parameters.

        
### Minimal approach: just compute the difference

        
The simplest idea: subtract the true value from the prediction and take the absolute value. For example, if the predicted price is 105 yuan and the true price is 100 yuan, the difference is 5 yuan. This is the **absolute error of a single sample**; averaging over multiple samples gives MAE (mean absolute error).

        
### Finding the gap: a sharp corner is not differentiable, and large errors are punished too lightly

        
MAE has two problems. First, the absolute value is not differentiable at 0. In practice you can keep optimizing with a **subgradient** (for example, taking the derivative at 0 to be 0), but updates near the sharp corner are less stable than with a smooth loss. Second, it does not punish large errors enough: an error of 10 versus an error of 100 is only a 10x difference for MAE, while the real-world impact may be far more than 10x. We want the model to receive a strong signal when it is badly wrong.

        
### Iteration: mean squared error (MSE)

        
Square the difference and then average: `MSE = mean of (prediction - target)²`. Squaring has two benefits. First, it is differentiable everywhere (including 0), which is friendly to gradient descent. Second, large errors are amplified: an error of 10 becomes 100, and an error of 100 becomes 10000, so the penalty grows with the square. Regression tasks (predicting a number) commonly use MSE.

        
### Classification tasks: cross-entropy loss

        
But large language models (LLMs) are classification tasks: pick one word from the vocabulary. As <a href="ch5.html">Chapter 6</a> explained, the model outputs a probability for each word, and we use the **cross-entropy loss**: loss = -log(probability of the correct answer).

<div class="callout callout-tip">
<div class="callout-title">Why classification does not use MSE</div>
          <p style="margin:0">MSE assumes the errors follow a Gaussian distribution, which suits regression. A classification task outputs a probability distribution, its errors follow a multinomial distribution, and cross-entropy is the corresponding maximum likelihood estimate. Training a classification model with MSE gives very small gradients and converges slowly.</p>
        </div>

<figure class="chart-figure" data-chart="loss-curves" data-fallback="../diagrams/loss-curves.svg">
  <div class="chart-stage" role="img" aria-label="Cross-entropy, MAE, and MSE as a function of the correct-class probability p"></div>
  <noscript><img src="../diagrams/loss-curves.svg" alt="Comparison curves of cross-entropy, MAE, and MSE as the correct-class probability changes"></noscript>
  <figcaption>Figure 9-1 Losses as a function of the probability p of the correct class. At p=0.01, cross-entropy is 4.61, MAE is 0.99, and MSE is 0.98: being confident and wrong is punished heavily.</figcaption>
</figure>
        

        
### Common loss functions at a glance

<div class="table-wrap">
<table>
            <colgroup><col style="width:25%"><col style="width:35%"><col style="width:40%"></colgroup>
            <thead><tr><th>Loss function</th><th>Use case</th><th>Characteristics</th></tr></thead>
            <tbody>
              <tr><td>MSE (mean squared error)</td><td>Regression (predicting a number)</td><td>Heavily penalizes large errors; differentiable everywhere</td></tr>
              <tr><td>MAE (mean absolute error)</td><td>Regression; robust to outliers</td><td>Not differentiable at 0 (a subgradient works); penalizes large errors linearly</td></tr>
              <tr><td>Cross-entropy</td><td>Classification (the mainstream choice for LLMs)</td><td>A natural distance between probability distributions; simple gradient form</td></tr>
              <tr><td>Contrastive loss</td><td>Embedding learning</td><td>Pulls similar items closer and pushes dissimilar items apart</td></tr>
              <tr><td>DPO loss</td><td>Preference alignment</td><td>Optimizes directly on preference pairs without training a reward model</td></tr>
            </tbody>
          </table>
        </div>

        
### How loss functions relate to gradient descent

        
The loss function is the "goal": we want to minimize it. Gradient descent is the "method": compute the gradient of the loss with respect to each parameter and step in the opposite direction. The two work together: forward propagation computes the loss, backpropagation computes the gradients, and the optimizer updates the parameters. Choosing a good loss function directly determines whether the model can learn well.

### Why the loss function must be differentiable

Gradient descent follows derivatives, so the loss function must be differentiable with respect to the parameters. That is why classification does not use a discrete count such as "how many predictions were right": each prediction is either right or wrong, the derivative is 0 everywhere, and the model has no idea which way to change. Cross-entropy smoothly maps the probability of the correct class to a continuous value: as soon as the probability moves a little away from the right direction, the loss grows a little, which gives the gradient a direction. MSE is differentiable everywhere; MAE is differentiable everywhere except at 0 (a subgradient can be used at 0). Both are differentiable stand-ins for "how wrong is it?", not the final business metric itself.

        
### Label smoothing: don't let the model get too confident

        
Cross-entropy encourages the model to push the probability of the correct class toward 1: train long enough and the model goes "all in" on every sample. But real data contains label noise, and overconfidence makes the model fail badly on hard samples while its output distribution becomes overly sharp. **Label smoothing** no longer sets the correct-class target to 1 and the rest to 0; instead it sets them to `1-ε` and `ε/(number of classes - 1)`. For example, with 5 classes and ε=0.1, the correct-class target is 0.9 and each of the other four classes gets 0.025. The loss then no longer forces the model to output 100% certainty, and generalization is usually more stable. The cost is that the model's output probabilities are systematically pushed down, so keep this in mind when calibrating probabilities.

## Knowledge Cards

### Card 1: What kind of error does MSE punish?

- **Question**: What kind of error does MSE punish?
- **30-second intuition**: Whatever the prediction is off by, square it; the farther off it is, the heavier the penalty.
- **Look at the figure**: Figure 9-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Prediction 3, target 5, squared error 4; prediction 4.5, squared error 0.25.
- **One-sentence definition**: MSE is the average of the squared difference between prediction and target, commonly used for regression.
- **Common misconception**: Using cross-entropy for regression and MSE for classification.
- **Check question**: Can you state which tasks MSE and cross-entropy suit, and why?

### Card 2: How do cross-entropy and MSE treat classification errors differently?

- **Question**: How do cross-entropy and MSE treat classification errors differently?
- **30-second intuition**: When a classification is confidently wrong, cross-entropy punishes it like catching someone who is both wrong and stubborn.
- **Look at the figure**: Figure 9-2. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: With correct-class probability 0.1, compute CE and MSE separately and compare their sizes.
- **One-sentence definition**: Cross-entropy directly punishes a low correct-class probability; MSE penalizes probability error more flatly.
- **Common misconception**: Forgetting to average over the batch.
- **Check question**: Can you explain why "confident and wrong" is punished heavily?

### Card 3: What are the loss landscape and "taking the average" good for?

- **Question**: What are the loss landscape and "taking the average" good for?
- **30-second intuition**: A terrain map shows you where the pits are; averaging gives each sample roughly the same say.
- **Look at the figure**: Figure 9-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Two samples have losses of 0.2 and 1.8; compute the average, 1.0, and explain why you cannot look only at the total.
- **One-sentence definition**: The loss landscape is the shape of the loss as parameters change; averaging keeps the batch size from changing the scale.
- **Common misconception**: Looking only at accuracy when classes are imbalanced.
- **Check question**: Can you compute cross-entropy for a small batch by hand and average it?

## Terminology Cards

- **Loss**: A scalar measuring the gap between a model's prediction and the target. Role: Gives training an optimizable quantity to reduce. [Glossary](../site/en/glossary.html#term-loss)
- **MSE**: Mean squared error: the average squared difference between predictions and targets. Role: The most common differentiable Loss for regression tasks. [Glossary](../site/en/glossary.html#term-mse)
- **Cross-Entropy**: A Loss measuring the gap between a predicted probability distribution and the true target. Role: The standard objective for classification and next-Token language modeling. [Glossary](../site/en/glossary.html#term-cross-entropy)
- **Softmax**: A function that turns a set of real scores into a probability distribution summing to 1. Role: Turns Logits or Attention scores into interpretable probabilities or weights. [Glossary](../site/en/glossary.html#term-softmax)
- **Perplexity**: The exponential of average Cross-Entropy, exp(L); roughly how many candidates the model hesitates among. Role: Tracks language-model prediction quality on a comparable scale. [Glossary](../site/en/glossary.html#term-perplexity)

## Summary

        
Starting from "how do we measure how good a prediction is?", we began with a simple difference, found that it is not differentiable and is insensitive to large errors, and iterated to MSE (regression) and cross-entropy (classification). The loss function turns "how wrong is it?" into an optimizable number and is the baton that directs training.

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            Run it: compare different loss functions
          </div>
```text
uv run python labs/07_loss_function.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">Compare MSE, MAE, and cross-entropy on the same batch of predictions to understand how the loss functions behave differently.</p>
        </div>
        
        
### Code walkthrough: the core of 07_loss_function.py

```python
import torch.nn.functional as F

# MSE: for predicting numbers (regression tasks)
mse = F.mse_loss(pred, target)  # equivalent to mean((pred - target)²)
# MAE: also a regression loss, more robust to outliers
mae = F.l1_loss(pred, target)  # equivalent to mean(|pred - target|)
# Cross-entropy: for classification tasks (predicting the next word is classification)
ce_loss = F.cross_entropy(logits, target)  # internally applies softmax + negative log-likelihood
# During training: loss.backward() computes each parameter's gradient with respect to the loss
```
        
MSE measures how far the prediction is from the true value; MAE measures the same gap with an absolute value; cross-entropy measures how far the predicted probabilities are from the true distribution. The lab calls `F.mse_loss`, `F.l1_loss`, and `F.cross_entropy` directly, so there is no need to write the formulas by hand. LLMs use cross-entropy: predicting the next word is fundamentally a classification problem.

<div class="code-ref">Corresponding code: labs/07_loss_function.py</div>
      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">Run it (corresponding lab)</div>
```text
uv run python labs/07_loss_function.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">Compare MSE, MAE, and cross-entropy on the same batch of predictions to see which one punishes harder.</p>
        </div>
<figure class="chart-figure" data-chart="loss-logits-vs-prob" data-fallback="../diagrams/loss-logits-vs-prob.svg">
  <div class="chart-stage" role="img" aria-label="Gradient difference between cross-entropy and MSE on a classification task: the cross-entropy gradient is p−y, while the MSE gradient is flattened by the sigmoid"></div>
  <noscript><img src="../diagrams/loss-logits-vs-prob.svg" alt="Gradient difference between cross-entropy and MSE on a classification task: the cross-entropy gradient is p−y, while the MSE gradient is flattened by the sigmoid"></noscript>
  <figcaption>Figure 9-2 For the same error, which gradient is larger? The cross-entropy gradient is |p−y|; the MSE gradient is compressed by the sigmoid derivative to a peak of about 0.296.</figcaption>
</figure>

## Common Mistakes

- **Using cross-entropy for regression and MSE for classification.** The loss and the output layer do not match, so gradients become very small or even point in the wrong direction.
- **Forgetting to average over the batch.** The loss scales linearly with batch size, and the effective learning rate drifts along with it.
- **Looking only at accuracy when classes are imbalanced.** Predicting the majority class every time can still give 95% accuracy while the minority class is completely wrong.
- **Applying label smoothing where it does not belong.** In settings that need exact probabilities or calibration, smoothing systematically pushes confidence down.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can state which tasks MSE and cross-entropy suit, and why;
- [ ] I can explain why "confident and wrong" is punished heavily;
- [ ] I can compute cross-entropy for a small batch by hand and average it;
- [ ] I can explain what label smoothing changes and what it costs;
- [ ] I can run `labs/07_loss_function.py` and explain the loss differences under different predictions.

<div class="think-box exercise-box" id="exercises-ch8">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>What tasks are MSE and cross-entropy suited to? Why is cross-entropy usually used for classification?</li>
            <li>The model confidently predicts 0.99 for the wrong class. Why is the loss so large?</li>
            <li>With 5 classes and ε=0.1, what target probabilities does label smoothing assign to the correct class and to the remaining classes? Why does it curb overconfidence, and what is the cost?</li>
          <li>Run `labs/07_loss_function.py`, change the first row of the first sample's logits to `[0.1, 5.0, 4.0, 3.0, 2.0]` (the correct answer is still class 0), record the changes in that sample's probability, single-sample loss, and total loss, and explain why "confident and wrong" is worse than "uncertain."</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>MSE suits regression; cross-entropy suits classification and probability outputs. It punishes "confident and wrong" more strongly, and its gradient is better suited to softmax.</li>
              <li>Cross-entropy is −log(probability of the correct class); as the correct-class probability approaches 0, −log p grows sharply.</li>
              <li>The correct-class target is 0.9, and each of the other four classes gets 0.025. Hard 0/1 targets force the model to push probabilities to the extremes; smoothed targets are flatter and more robust to label noise. The cost is that output probabilities are systematically pushed down, so use it with care in settings that need exact probabilities or calibration.</li>
            <li>For sample 1, the probability assigned to the correct class drops from about 0.520 to about 0.0048, the single-sample loss rises from about 0.654 to about 5.345, and the total loss rises from about 0.576 to about 2.140. The more confidently the model bets wrong, the stronger the penalty and the first-order correction signal. If it gave the correct class 0.5, the loss would be about 0.69, in between, which shows that the cost of being "uncertain" is far smaller than the cost of being "confidently wrong."</li></ol>
          </details>
        </div>
