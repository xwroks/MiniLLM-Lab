---
id: ch5
order: 5
number: '06'
section: Math Foundations
title: Probability and Cross-Entropy
nav_title: Cross-Entropy & Softmax
subtitle: Why model outputs can be treated as probabilities
level: Beginner
path: Main track
math_level: 3
code_level: 1
visual_min: 3
practice_min: 3
archetype: concept
duration: 25
prereq:
- ch4
objectives:
- Write the softmax and cross-entropy formulas, and explain why the loss grows as the probability of the correct class falls
- Know why softmax subtracts the maximum value first
- Explain how temperature T changes the probability distribution
objective_exercises:
- [1]
- [2]
- [2]

labs:
- labs/04_probability.py
- labs/18_softmax.py
commands:
- uv run python labs/04_probability.py
- uv run python labs/18_softmax.py
format: markdown---

<div class="callout callout-tip">
<div class="callout-title">Stuck?</div>
          <p style="margin:0">First read <a href="basics.html#basic5">Basics 5: Probability and Entropy</a> and <a href="basics.html#basic6">Basics 6: Softmax</a> to build up your probability intuition, then come back.</p>
        </div>

        
<figure class="chart-figure" data-chart="softmax-crossentropy" data-fallback="../diagrams/softmax-crossentropy.svg">
  <div class="chart-stage" role="img" aria-label="Scores become probabilities through Softmax, and then the probability of the correct answer gives the cross-entropy loss"></div>
  <noscript><img src="../diagrams/softmax-crossentropy.svg" alt="Scores become probabilities through Softmax, and then the probability of the correct answer gives the cross-entropy loss"></noscript>
  <figcaption>Figure 6-1 Logits become probabilities summing to 1 through softmax, and then the probability of the correct class gives the cross-entropy −log p: 0.6381 corresponds to a loss of 0.4493. This figure uses the four-token logits=[2.0, 1.0, 0.1, −1.0] from labs/18_softmax.py; the code walkthrough below uses a different set of five-token logits from labs/04_probability.py, with different numbers but the same computation.</figcaption>
</figure>
        
### Opening question

        
When a large language model predicts the next word, it does not output "a word"; it outputs a score for every word in the vocabulary. These scores vary in size, can be negative, and do not sum to 1. Yet we often say "the model thinks the next word is 'apple' with 30% probability." How do scores become probabilities? And how does "the prediction was wrong" become a number we can optimize?

        
### Minimal approach: the highest score wins

        
The simplest idea: predict whichever word has the highest score. During training, if the highest-scoring word is the correct answer, count it as right; otherwise, count it as wrong.

        
### Finding the gap: only right or wrong, with no sense of how wrong

        
This approach has two problems. First, there are only two states, right and wrong, so it cannot distinguish "almost right" from "completely off": the model has no idea which way to adjust. Second, it is not differentiable: the operation "pick the highest score" cannot be optimized with gradient descent (the gradient is zero or does not exist). We need a smooth, differentiable measure of how good a prediction is.

        
### Iteration step 1: Softmax turns scores into probabilities

        
**Softmax** turns arbitrary scores into probabilities that sum to 1. The formula is simple: exponentiate each score, then divide by the sum of all the exponentials.

<div class="callout callout-tip">
<div class="callout-title">Hand-calculating Softmax</div>
          <p style="margin:0 0 8px">Suppose three words have scores [2.0, 1.0, 0.0]</p>
          <p style="margin:0 0 8px">Exponentiate: [e², e¹, e⁰] = [7.39, 2.72, 1.00]</p>
          <p style="margin:0 0 8px">Sum: 7.39+2.72+1.00 = 11.11</p>
          <p style="margin:0">Probabilities: [7.39/11.11, 2.72/11.11, 1.00/11.11] = [66.5%, 24.5%, 9.0%]</p>
        </div>
        
The intuition behind Softmax: words with higher scores get higher probabilities, and words with lower scores get lower probabilities, but every word has a chance. The exponential function also amplifies differences: a small gap in scores can produce a large gap in probabilities. This lets the model pick the correct answer more "confidently."

**Numerical stability: subtract the maximum first.** If you compute `exp(z)` directly, a moderately large logit (say 1000) overflows to `inf`. Softmax has a useful property: subtracting the same constant from every logit leaves the probabilities unchanged, because both numerator and denominator are multiplied by the same `exp(-c)`. Implementations usually subtract the maximum `m = max(z)`, giving `softmax(z) = exp(z−m) / Σexp(z−m)`: the probabilities are identical, but the largest exponential becomes `exp(0)=1` and cannot overflow. PyTorch's `F.softmax` already does this internally.

**Temperature: `softmax(z/T)`.** Divide the logits by a temperature T before applying softmax. When T < 1, the distribution is sharper and probability concentrates on the highest score; when T > 1, the distribution is flatter and lower-scoring options also have a chance; as T → 0, softmax degenerates to argmax (greedy decoding), and as T → ∞, it approaches the uniform distribution. Adjusting temperature during text generation is adjusting exactly this sharpness: low temperature is conservative, high temperature is random.

        
### Iteration step 2: cross-entropy measures how good a prediction is

        
Now that we have probabilities, how do we measure how good a prediction is? The **cross-entropy loss** has a simple formula: `loss = -log(probability of the correct answer)`.

<div class="callout callout-tip">
<div class="callout-title">Get a feel for the numbers</div>
          <p style="margin:0 0 8px">Correct-answer probability 1.0 → loss = -log(1.0) = 0 (perfect prediction, no loss)</p>
          <p style="margin:0 0 8px">Correct-answer probability 0.5 → loss = -log(0.5) = 0.69 (so-so, room to improve)</p>
          <p style="margin:0 0 8px">Correct-answer probability 0.1 → loss = -log(0.1) = 2.30 (rather poor)</p>
          <p style="margin:0">Correct-answer probability 0.01 → loss = -log(0.01) = 4.61 (very poor, needs a major adjustment)</p>
        </div>
        
The intuition behind cross-entropy: the more confident the model is about the correct answer (the higher the probability), the smaller the loss; the less confident it is, the larger the loss. Moreover, -log grows sharply as the probability approaches 0, giving the model a strong signal: "you are badly wrong, fix it now."

        
### Why cross-entropy instead of other metrics

        
Cross-entropy is not an arbitrary choice; it has a deep foundation in probability theory. Starting from maximum likelihood estimation: we want the model to assign the highest possible probability to the correct answer, which is equivalent to minimizing -log(probability of the correct answer). That is cross-entropy. It fits classification problems naturally, and its gradient has a simple form (predicted probability - true probability), making it efficient to compute.

        
### From frequency to probability: a historical arc

        
Originally, people estimated probability from "frequency": flip a coin 100 times and get 60 heads, and you say the probability of heads is 0.6. But a language model cannot count every sentence (there are too many combinations), so it uses a model to "estimate" probabilities. Softmax turns model outputs into a valid probability distribution, and cross-entropy measures the gap between that distribution and the true distribution. Training is the process of shrinking that gap.

        
## Knowledge Cards

### Card 1: How does softmax turn scores into probabilities?

- **Question**: How does softmax turn scores into probabilities?
- **30-second intuition**: It is like converting three contestants' raw scores into vote shares that always total 100%.
- **Look at the figure**: Figure 6-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: For scores (2,1,0), compute e², e¹, and e⁰, then divide each by their sum.
- **One-sentence definition**: Softmax exponentiates each score and divides by the sum of all exponentials, producing nonnegative outputs that sum to 1.
- **Common misconception**: Forgetting to subtract the maximum first when writing softmax by hand.
- **Check question**: Can you write the softmax formula and explain why the maximum is subtracted?

### Card 2: Why is log like a "surprise scale"?

- **Question**: Why is log like a "surprise scale"?
- **30-second intuition**: A probability of 1 is no surprise; a probability of 0.01 is a big surprise; log turns a tiny probability into a large negative number.
- **Look at the figure**: Figure 6-2. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Compute −ln(0.5)=0.693 and −ln(0.1)=2.303, and compare how surprising each is.
- **One-sentence definition**: Log turns multiplicative relationships into additive ones; the closer a probability is to 0, the larger its negative log.
- **Common misconception**: Treating softmax outputs as absolute confidence.
- **Check question**: Can you hand-compute the softmax of three scores and explain how temperature T changes the shape of the distribution?

### Card 3: What does cross-entropy penalize?

- **Question**: What does cross-entropy penalize?
- **30-second intuition**: The lower the probability assigned to the correct answer, the heavier the penalty, and the penalty is not linear.
- **Look at the figure**: Figure 6-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: When the correct-class probability is 0.9, the loss is 0.105; at 0.1, the loss is 2.303. Compare the gap.
- **One-sentence definition**: Cross-entropy is the negative log probability of the correct class, measuring the gap between the predicted and true distributions.
- **Common misconception**: Using the wrong label format.
- **Check question**: Can you write the cross-entropy `−log p(correct class)` and explain why a lower p gives a larger loss?

## Terminology Cards

- **Softmax**: A function that turns a set of real scores into a probability distribution summing to 1. Role: Turns Logits or Attention scores into interpretable probabilities or weights. [Glossary](../site/en/glossary.html#term-softmax)
- **Cross-Entropy**: A Loss measuring the gap between a predicted probability distribution and the true target. Role: The standard objective for classification and next-Token language modeling. [Glossary](../site/en/glossary.html#term-cross-entropy)
- **Logits**: Unnormalized scores from the final model layer, usually one per Vocabulary entry. Role: They become a comparable probability distribution after Softmax. [Glossary](../site/en/glossary.html#term-logits)
- **Loss**: A scalar measuring the gap between a model's prediction and the target. Role: Gives training an optimizable quantity to reduce. [Glossary](../site/en/glossary.html#term-loss)
- **Perplexity**: The exponential of average Cross-Entropy, exp(L); roughly how many candidates the model hesitates among. Role: Tracks language-model prediction quality on a comparable scale. [Glossary](../site/en/glossary.html#term-perplexity)

## Summary

        
Starting from "how do scores become probabilities?" and "how do we measure whether a prediction is good?", we arrived at Softmax (which turns scores into probabilities) and cross-entropy (which measures the gap between prediction and truth). The training objective of a large language model is to minimize cross-entropy: to make the model assign as high a probability as possible to the correct answer.

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
             Run it: hand-calculate Softmax and cross-entropy
          </div>
```text
uv run python labs/04_probability.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">Hand-calculate Softmax and cross-entropy, and compare the losses of a good prediction and a poor one.</p>
        </div>
        
        
### Code walkthrough: the core of 04_probability.py

```python
logits = torch.tensor([2.5, 1.0, 0.5, 3.0, -1.0])  # model's raw outputs
probs = F.softmax(logits, dim=0)  # scores to probabilities, summing to 1

target = torch.tensor(3)  # index of the correct answer, "eat"
loss = F.cross_entropy(logits.unsqueeze(0), target.unsqueeze(0))
```
        
`F.softmax` turns arbitrary scores into probabilities (between 0 and 1, summing to 1); `F.cross_entropy` expects inputs shaped `(batch, number of classes)`, so a single sample needs `unsqueeze(0)` to add a batch dimension. It applies softmax to the logits, then takes `-log p` of the correct answer: the lower the probability of the correct answer, the larger the loss.

<div class="code-ref">Corresponding code: labs/04_probability.py</div>
      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">Run it (corresponding lab)</div>
```text
uv run python labs/04_probability.py
uv run python labs/18_softmax.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">See how entropy and cross-entropy change with temperature in the temperature table, then compare the results of greedy and sampling decoding.</p>
        </div>
<figure class="chart-figure" data-chart="softmax-temperature" data-fallback="../diagrams/softmax-temperature.svg">
  <div class="chart-stage" role="img" aria-label="Effect of temperature T on the softmax distribution: T=0.5 is sharper, T=1.0 is moderate, T=2.0 is flatter"></div>
  <noscript><img src="../diagrams/softmax-temperature.svg" alt="Effect of temperature T on the softmax distribution: T=0.5 is sharper, T=1.0 is moderate, T=2.0 is flatter"></noscript>
  <figcaption>Figure 6-2 Effect of temperature on the distribution: T=0.1 puts almost all the weight on the highest score (entropy 0.0005), while T=2.0 flattens it (entropy 1.2495, upper bound 1.3863).</figcaption>
</figure>

## Common Mistakes

- **Forgetting to subtract the maximum when writing softmax by hand.** If you write `exp(x)/sum(exp(x))` yourself, large scores overflow to inf; PyTorch's `F.softmax` already applies this shift internally, so you do not need to subtract it manually.
- **Treating softmax outputs as absolute confidence.** With different temperatures, the same logits produce completely different probabilities, so values are not comparable across settings.
- **Using the wrong label format.** Cross-entropy expects a class index or one-hot labels; passing probabilities as labels yields a meaningless number.
- **Mixing sigmoid into multiclass problems.** Sigmoid makes each class probability independent, so they do not sum to 1; multiclass problems need softmax.
- **Watching only the loss and not the distribution.** A normal-looking loss with outputs all in one class means the model has collapsed.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can write the softmax formula and explain why subtracting the maximum is necessary;
- [ ] I can hand-compute the softmax of three scores and explain how temperature T changes the shape of the distribution;
- [ ] I can write the cross-entropy `−log p(correct class)` and explain why a lower p gives a larger loss;
- [ ] I can explain the relationship among cross-entropy, entropy, and KL divergence;
- [ ] I can run `labs/04_probability.py` successfully and explain why the loss grows as the probability of the correct class falls.

<div class="think-box exercise-box" id="exercises-ch5">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>What is the relationship among cross-entropy, entropy, and KL divergence? Why does a lower correct-class probability produce a larger loss?</li>
            <li>Why does Softmax subtract the maximum first? What happens when temperature T increases or decreases?</li>
          <li>Run `labs/04_probability.py`, change the correct class's logit from the highest to the lowest, run it again, record how the cross-entropy changes, and explain what role `-log p` plays here.</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>Cross-entropy = entropy + KL divergence; the lower the correct-class probability p, the larger −log p, and therefore the larger the loss.</li>
              <li>Subtracting the maximum prevents exp from overflowing and makes the computation more numerically stable; smaller T makes the distribution sharper (more certain), and larger T makes it flatter (more random).</li>
              <li>The correct-class probability drops from near 1 to near 0, and the cross-entropy rises from near 0 to a large positive number; `-log p` tends to infinity as p→0, so a "confident and wrong" prediction is penalized heavily. This is exactly the behavior a classification task needs: the more confident the mistake, the stronger the correction signal.</li></ol>
          </details>
        </div>
