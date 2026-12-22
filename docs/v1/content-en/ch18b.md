---
id: ch18b
order: 22
number: '23'
section: Training and Inference
title: Scaling Laws
nav_title: Scaling Laws
subtitle: How to budget parameters, data, and compute
level: Advanced
path: Advanced track
math_level: 3
code_level: 1
visual_min: 3
practice_min: 3
archetype: concept
duration: 35
prereq:
- ch18
objectives:
- Can explain why parameter count and token count need to grow together instead of just stacking parameters
- Can estimate rough parameter and token budgets from a given compute budget, and explain the assumptions behind the formulas
- Can describe what scaling laws do not guarantee, and how they relate to MoE, LoRA, and quantization
objective_exercises:
- [1]
- [3]
- [2]

labs: []
experiments:
- experiments/04_scaling_laws.py
commands:
- uv run python experiments/04_scaling_laws.py
format: markdown---

### Opening question

"More parameters means a stronger model" sounds intuitive, but in practice you often see the opposite: a larger model trained on too few tokens performs worse than a smaller model that was trained more thoroughly; or two models with the same parameter count differ widely because one saw only 1 epoch and the other saw 10.

If compute is limited, should you spend the budget on parameters, tokens, or data quality? This is not a matter of gut feeling: scaling laws try to give testable quantitative relationships.

### Minimal approach: just make the model bigger

The simplest approach is "double the parameters, and the capability doubles." It ignores two constraints:

- **Training tokens**: As parameters grow, if the data is not enough, the model becomes "undertrained" and much of its capacity is never fed;
- **Training compute**: The cost of each forward and backward step rises with parameter count, so under a fixed compute budget the number of steps you can take falls.

So a "large model" is not free. With fixed compute, parameters, tokens, and steps compete for the same budget; you have to choose all three together.

### Empirical law: loss falls with scale

Kaplan et al. found that, over a sufficiently large range, cross-entropy loss falls approximately as a power law with parameter count, data volume, and compute; Chinchilla further showed that under a fixed training compute budget, parameter count and token count should grow together in proportion, with a common starting point of about **20 tokens per parameter**.

A common approximation is:

```text
Training compute C ≈ 6 × N × D
N = parameter count, D = number of training tokens
```

The factor 6 comes from roughly combining the forward and backward passes; different implementations, parallelism strategies, and precisions change it. Substituting `D ≈ 20N` gives `C ≈ 120N²`, so:

```text
N ≈ sqrt(C / 120)
D ≈ 20N
```

This gives an **order of magnitude**, not an exact answer. The right ratio has to be found through small-scale ablations on your own data, architecture, and hardware.

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 310" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Parameter and token trade-off at fixed compute: as parameter count rises, token count must fall; 20 tokens per parameter is the compute-optimal starting point">
  <title>Fixed compute C ≈ 6ND: parameters and tokens cannot both grow without limit</title>
  <line x1="90" y1="260" x2="840" y2="260" stroke="#94A3B8" stroke-width="2"/>
  <line x1="90" y1="260" x2="90" y2="40" stroke="#94A3B8" stroke-width="2"/>
  <text x="840" y="286" text-anchor="end" font-size="14" fill="#5A6172">Parameters N →</text>
<text x="92" y="40" text-anchor="end" font-size="14" fill="#5A6172">Tokens D →</text>
  <path d="M130,70 C220,150 300,205 420,230 C540,252 680,256 820,258" fill="none" stroke="#3B82F6" stroke-width="3"/>
  <text x="300" y="130" font-size="14" fill="#1D4ED8">Same C ≈ 6ND equal-compute line</text>
  <text x="300" y="152" font-size="13" fill="#5A6172">More parameters means fewer tokens</text>
  <line x1="120" y1="250" x2="620" y2="80" stroke="#EA580C" stroke-width="2" stroke-dasharray="6 5"/>
  <text x="560" y="74" font-size="14" fill="#C2410C">D ≈ 20N (compute-optimal start)</text>
  <circle cx="470" cy="160" r="7" fill="#16A34A" stroke="#FFFFFF" stroke-width="2"/>
  <text x="486" y="156" font-size="14" fill="#15803D">Near the recommended ratio</text>
  <text x="486" y="176" font-size="13" fill="#5A6172">Not the only answer; ablate on your own data</text>
  <text x="465" y="296" text-anchor="middle" font-size="13" fill="#B91C1C">Parameters without tokens cause undertraining; tokens with too few parameters leave too little capacity.</text>
</svg>
<p class="figure-caption"><strong>Figure 23-1</strong> Parameter–token trade-off at fixed compute: C ≈ 6ND is an equal-compute curve, so as the parameter count rises the token count must fall; D ≈ 20N is the compute-optimal starting point, not the inference-cost optimum.</p>
</div>


### Doing the arithmetic

Suppose you have a training budget of `1e20` FLOPs. Using the rough calculation above:

- Parameters: about `sqrt(1e20 / 120) ≈ 9.1×10^8`, or roughly 910 million parameters;
- Tokens: about `20 × 9.1×10^8 ≈ 1.8×10^10`, or roughly 18 billion tokens.

If you raise the budget to `1e22`, the parameter count is about 9.1 billion and the token count about 182 billion. Note: **when compute grows 100×, the parameter count grows only 10×, and the token count also grows 10×**; neither item can absorb the whole increase on its own.

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 260" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Parameter and token counts at three training-compute tiers: 1e18 ≈ 91M parameters and 1.8B tokens; 1e20 ≈ 910M parameters and 18B tokens; 1e22 ≈ 9.1B parameters and 182B tokens; ×100 compute means ×10 parameters and ×10 tokens">
  <title>Compute ×100, parameters and tokens each ×10</title>
  <text x="450" y="26" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">Three budgets: compute ×100 → parameters ×10, tokens ×10</text>
  <g font-size="14">
    <rect x="30" y="55" width="260" height="55" rx="8" fill="#EFF6FF" stroke="#3B82F6"/>
    <text x="160" y="78" text-anchor="middle" font-weight="700" fill="#1D4ED8">C = 1e18</text>
    <text x="160" y="98" text-anchor="middle" font-size="13" fill="#5A6172">N ≈ 91M, D ≈ 1.8B</text>
    <rect x="320" y="55" width="260" height="55" rx="8" fill="#ECFEFF" stroke="#0891B2"/>
    <text x="450" y="78" text-anchor="middle" font-weight="700" fill="#0E7490">C = 1e20</text>
    <text x="450" y="98" text-anchor="middle" font-size="13" fill="#5A6172">N ≈ 910M, D ≈ 18B</text>
    <rect x="610" y="55" width="260" height="55" rx="8" fill="#F0FDF4" stroke="#16A34A"/>
    <text x="740" y="78" text-anchor="middle" font-weight="700" fill="#15803D">C = 1e22</text>
    <text x="740" y="98" text-anchor="middle" font-size="13" fill="#5A6172">N ≈ 9.1B, D ≈ 182B</text>
  </g>
  <g stroke="#64748B" stroke-width="2" marker-end="url(#arrow22b)">
    <defs><marker id="arrow22b" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0, 8 3, 0 6" fill="#64748B"/></marker></defs>
    <line x1="290" y1="82" x2="316" y2="82"/>
    <line x1="580" y1="82" x2="606" y2="82"/>
  </g>
  <text x="450" y="140" text-anchor="middle" font-size="14" fill="#B91C1C">Compute ×100 → N and D each ×10; the square-root relation makes one-sided scaling lose balance fast.</text>
  <g font-size="13" fill="#5A6172">
    <text x="450" y="174" text-anchor="middle">N ≈ sqrt(C / 120), D ≈ 20N; the factor 6 is a rough merge of forward and backward.</text>
    <text x="450" y="198" text-anchor="middle">Order-of-magnitude estimate; excludes MoE, inference cost, and data-quality differences.</text>
  </g>
  <text x="450" y="232" text-anchor="middle" font-size="13" fill="#15803D">Tune the ratio with small-scale ablations on your own data, architecture, and hardware; do not blindly copy 20 tokens/param.</text>
</svg>
<p class="figure-caption"><strong>Figure 23-2</strong> Orders of magnitude for three compute budgets: from C = 1e18 to C = 1e22, compute grows 10,000× and N and D each grow 100×; between adjacent tiers that differ by 100× in compute, N and D each grow 10×.</p>
</div>


Also, `20 token/param` is the compute-optimal starting point for training, not the inference optimum. Later models often deliberately "overtrain" (tens to hundreds of tokens per parameter) to trade a smaller model for lower inference cost; in that case you compare total cost of ownership rather than training loss alone.

Run `uv run python experiments/04_scaling_laws.py` to see the estimates for the three budget tiers; the script states the formula's assumptions and caveats in its docstring and output.

<figure class="chart-figure" data-chart="scaling-budget" data-fallback="../diagrams/scaling-budget.svg">
  <div class="chart-stage" role="img" aria-label="Animated bar chart: training compute 1e18, 1e20, and 1e22 correspond to parameter and token budgets of 1, 10, and 100 times, with tokens per parameter held at 20"></div>
  <noscript><img src="../diagrams/scaling-budget.svg" alt="Animated bar chart: training compute 1e18, 1e20, and 1e22 correspond to parameter and token budgets of 1, 10, and 100 times, with tokens per parameter held at 20"></noscript>
  <figcaption>Figure 23-3 Three compute-budget tiers: when adjacent tiers differ by 100× in compute, parameters and tokens each grow 10×; from 1e18 to 1e22, total compute grows 10,000×, parameters and tokens each grow 100×, and tokens/param stays at 20. Based on the order-of-magnitude estimate C ≈ 6ND, D ≈ 20N; excludes MoE and inference cost. Tune the actual ratio on your own data and architecture.</figcaption>
</figure>

### What scaling laws do not guarantee

Scaling laws describe only "roughly how loss changes with scale under comparable data and architecture." They do not guarantee:

- that scaling up will still learn the right behavior when data quality is poor;
- that alignment, safety, citation, and tool use automatically improve with more parameters;
- that long context, multimodality, and reasoning emerge naturally;
- that leaderboard scores represent your real task.

So they are suitable for **budget allocation and baseline judgments**, not for marketing claims that "bigger is always better."

### How scaling laws relate to MoE, LoRA, and quantization

- **MoE**: Total parameters can be very large, but each token activates only a subset; scaling laws describe the activated parameters and tokens on the compute path, not the total parameter count.
- **LoRA**: Freeze the base model and train only low-rank increments; it changes the trainable parameters and optimizer state, not the base model's forward compute.
- **Quantization**: Mainly reduces inference GPU memory and bandwidth; it does not automatically reduce training FLOPs, nor does it change the token budget.

In one sentence: scaling laws answer "how much compute training takes"; MoE/LoRA/quantization answer "how to spend the same compute or GPU memory more wisely." They are complementary, not substitutes.

### What this means for this project

MiniLLM-Lab targets single-GPU and small models; it cannot reproduce 7B-level pretraining. But scaling laws are still useful:

- Use `doctor` and a GPU memory budget to decide model width, layer count, and batch size;
- Use total token count and epoch count to judge "undertrained" versus "overfitting";
- Compare configurations with a fixed tokenizer and fixed validation set, so you do not mistake tokenization differences for model differences;
- Record each run's parameter count, token count, compute, and data fingerprint in the experiment log.

Validating "whether the ratio is reasonable" at small scale is more reliable than blindly scaling up.

## Knowledge Cards

### Card 1: Why do power laws put a ceiling on "bigger"?

- **Question**: Why do power laws put a ceiling on "bigger"?
- **30-second intuition**: Like adding sugar to a cup: the first few spoonfuls taste very sweet, but later you can barely taste the difference.
- **Look at the figure**: Figure 23-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Compute 10 to the power of −0.3 to feel the rate of decline when the exponent is negative.
- **One-sentence definition**: Loss falls as a power law with parameters, data, and compute, so marginal returns diminish.
- **Common misconception**: Stacking parameters without watching the token count.
- **Check question**: Can you write `C ≈ 6ND` and `D ≈ 20N`, and explain their assumptions and limitations?

### Card 2: How do you read a slope on a log-log plot?

- **Question**: How do you read a slope on a log-log plot?
- **30-second intuition**: Pull a multiplicative relationship straight into a line; the slope is the power-law exponent.
- **Look at the figure**: Figure 23-2. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Given two pairs of (log x, log y), estimate the slope of a line.
- **One-sentence definition**: Taking log on both sides of a power law gives a straight line, with the exponent as the slope and the constant as the intercept.
- **Common misconception**: Directly comparing loss across different tokenizers.
- **Check question**: Can you roughly estimate parameter and token counts from a given compute budget, and note that this is an order-of-magnitude estimate?

### Card 3: How do you split the budget across parameters, data, and compute?

- **Question**: How do you split the budget across parameters, data, and compute?
- **30-second intuition**: Like cooking: balance heat, water, and time; if any one is too small, it holds the others back.
- **Look at the figure**: Figure 23-3. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Given 100 units of budget, write one consequence each for a 1:1 split and a 10:1 split.
- **One-sentence definition**: The Chinchilla conclusion: under fixed compute, parameters and data should grow together in proportion.
- **Common misconception**: Treating total parameters as the compute cost of MoE.
- **Check question**: Can you distinguish total parameters, active parameters, trainable parameters, and stored parameters after quantization?

## Terminology Cards

- **Scaling Law**: Empirical power-law relationships describing how Loss falls as parameters, data, and compute grow. Role: Guides how to allocate parameters, Tokens, and training budget under fixed compute. [Glossary](../site/en/glossary.html#term-scaling-law)
- **Token**: The smallest unit of text the model reads and writes, such as a character, word, or subword piece. Role: Turns raw text into the integer sequence the model processes. [Glossary](../site/en/glossary.html#term-token)
- **Pretraining**: The stage that trains general language ability on large text corpora with next-Token prediction. Role: Builds the general foundation for later SFT and Alignment. [Glossary](../site/en/glossary.html#term-pretraining)
- **Gradient Checkpointing**: Recomputing intermediate activations during the backward pass instead of storing all of them. Role: Trades extra computation for lower GPU memory use. [Glossary](../site/en/glossary.html#term-gradient-checkpointing)
- **Batch**: A group of samples used for one parameter update. Role: Improves throughput through parallel computation and affects Gradient noise and memory use. [Glossary](../site/en/glossary.html#term-batch)

## Summary

Scaling laws turn "bigger is better" into a computable budgeting problem: under fixed compute, parameter count and token count should grow together, with a common starting point of about 20 tokens per parameter; training compute can be estimated roughly as `C ≈ 6ND`. They guarantee only loss trends under comparable conditions, not data quality, alignment, safety, or real-task performance. MoE, LoRA, and quantization change how compute and GPU memory are used; they do not replace scaling laws.

## Common Mistakes

- **Stacking parameters without watching the token count.** If you double the parameters but keep the data fixed, the model is undertrained and much of its capacity is wasted.
- **Directly comparing loss across different tokenizers.** Change the tokenization, and both the sequence length and the denominator change.
- **Treating total parameters as the compute cost of MoE.** Each token in MoE goes through only some experts; it is the active parameters that lie on the compute path.
- **Believing quantization reduces training compute.** Quantization mainly saves inference GPU memory and bandwidth; it does not change training FLOPs.
- **Using scaling laws to predict scores on a specific task.** They describe loss trends and do not guarantee alignment, safety, or business metrics.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can write `C ≈ 6ND` and `D ≈ 20N`, and explain their assumptions and limitations;
- [ ] I can roughly estimate parameter and token counts from a given compute budget, and note that this is an order-of-magnitude estimate;
- [ ] I can distinguish total parameters, active parameters, trainable parameters, and stored parameters after quantization;
- [ ] I can name three things scaling laws do not guarantee.

<div class="think-box exercise-box" id="exercises-ch18b">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>Why, at fixed compute, can doubling the parameters not be understood simply as "doubling the capability"?</li>
            <li>MoE can have a very large total parameter count, but why does the training cost per token not necessarily grow with the total parameter count?</li>
          <li>Run `uv run python experiments/04_scaling_laws.py`, change the three budget tiers in the script to `1e19`, `1e21`, `1e23`, and run it again; record how many times the parameter count and token count change, and explain why the two do not grow independently.</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>At fixed compute, parameters, tokens, and steps compete with one another. Doubling the parameters makes each step more expensive and lowers the number of tokens you can train on; when data is insufficient, the model is undertrained and its capacity is not fed.</li>
              <li>Each token in MoE activates only the top-k experts, so the compute path uses only the active parameters; total parameters determine capacity and storage, not the FLOPs per token.</li>
              <li>By `N ≈ sqrt(C/120)`, when compute grows 100× the parameter count grows only 10×, and the token count also grows about 10×; both are jointly constrained by the same compute budget and cannot be scaled arbitrarily on their own. Real results are also affected by data quality, architecture, and the parallelism strategy.</li></ol>
          </details>
        </div>
