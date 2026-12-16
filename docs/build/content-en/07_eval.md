---
id: "07"
order: 7
title: Evaluation
subtitle: Metric conventions matter more than the model
duration: 45
level: Beginner
objectives:
- Explain the difference between "averaging over batches" and "weighting by valid tokens," and work through an example by hand
- Compute perplexity correctly and explain why the exponent needs a cap
- Compute preference accuracy and write a reproducible report from a set of metrics
example: examples-en/step07_eval.py
commands:
- uv run python docs/build/examples-en/step07_eval.py
---

## What this step solves

Training runs; next you must answer "is the model good?" Here the easiest thing to get wrong is not the model but the **accounting convention**: with the same model, changing how you average can change loss by 0.8, enough to make two experiment curves look completely different.

By the end of this step, you should have a metric computation and report that **someone else can reproduce**.

## Design: three metrics, two traps

| Metric | Definition | Trap |
|---|---|---|
| loss | mean cross-entropy | batch average vs token-weighted |
| perplexity | `exp(loss)` | applying `exp` to an abnormally large loss overflows |
| preference accuracy | share of pairs where the chosen score is strictly higher than rejected | computing the two sides' scores with different reference models |

### Trap 1: what is the denominator

Suppose two batches: one with 100 valid tokens and loss 1.0; the other with 10 tokens and loss 3.0.

```text
batch average: (1.0 + 3.0) / 2            = 2.00
token-weighted: (1.0×100 + 3.0×10) / 110   = 1.18
```

Only the latter is "the model's average performance per token." A batch average gives a 10-token batch half the weight even though it accounts for only 8% of the data.

**Valid tokens** are positions where `labels != -100`. In SFT, only the assistant reply contributes to the loss; padding and question tokens are set to -100, so `batch_size × seq_len` cannot be the denominator.

### Trap 2: the perplexity exponent

```python
perplexity = exp(loss)
```

Loss is an average and in theory should not be huge; but if the model breaks or data is misaligned, loss can reach tens. `exp(30)` already exceeds 1e13, and anything larger overflows to `inf`, breaking the report. Cap the exponent (for example, at 20) and note "truncated" in the report.

## Preference accuracy: compare, do not subtract

In DPO, each sample has two sequences, chosen and rejected, and the model scores both. Accuracy is defined as **the share of samples where chosen is strictly higher than rejected**:

```text
accuracy = count(chosen > rejected) / N
```

Note "strictly": a tie means not learned and does not count. Do not use the mean score gap either; its scale changes with beta, while accuracy is stable.

## Reports: make metrics reproducible

A minimal report includes at least: stage, sample count, valid token count, each metric, generation time, and schema version. It is an **artifact**, not a log: the same input should produce the same numbers, not "roughly this range."

## Implementation

```text
uv run python docs/build/examples-en/step07_eval.py
```

The example will: compare the two averaging methods on two batches of different sizes; compute perplexity (including truncation); compute a set of preference accuracies; write the result as JSON and read it back to verify.

## Acceptance criteria

- [ ] Work out both averaging results by hand for the "100 token / 10 token" batches;
- [ ] The relationship between loss and perplexity is correct (`ppl == exp(loss)`);
- [ ] Preference accuracy uses strict greater-than and the denominator is the number of sample pairs;
- [ ] The report JSON can be read back and has all fields.

## Common mistakes

- **Using `batch_size × seq_len` as the denominator.** Padding and question tokens are counted, so loss is systematically too low.
- **Applying `exp` directly to compute perplexity.** When loss is abnormal it overflows and the report becomes `inf`.
- **Using `>=` for preference accuracy.** Ties count as "learned," inflating the metric.
- **Writing reports only to logs, not files.** You cannot later reproduce "which number it actually was."

## Self-check

- [ ] I can explain why token weighting is closer to "average performance per token";
- [ ] I know which positions are valid tokens in SFT;
- [ ] I can name at least four required report fields.

## Exercises

1. A batch has 8 samples of 128 tokens each, half of which are padding. Does using `batch×seq` as the denominator overestimate or underestimate loss?
2. Model loss falls from 2.0 to 1.0. What does perplexity fall from and to, and what does that change mean?
3. Run `uv run python docs/build/examples-en/step07_eval.py`, change `TOKENS` from `[100, 10]` to `[10, 100]` (losses unchanged), observe whether the weighted result changes, and explain why.

<details>
<summary>Reference answer</summary>

1. It underestimates. Padding positions usually have loss 0 (ignored), and counting them in the denominator dilutes errors with a pile of "free correct" predictions, so loss looks smaller. The right approach is to count only positions where `labels != -100`.
2. `exp(2.0) ≈ 7.39`, `exp(1.0) ≈ 2.72`. Perplexity can be read as "how many candidates the model hesitates among on average at each step"; falling from 7.4 to 2.7 means prediction uncertainty drops significantly.
3. The result does not change. The weighted average is `(l1×t1 + l2×t2)/(t1+t2)`; swapping the two groups only swaps the order of addition, leaving the sum and denominator unchanged. What does change is the "batch average," which was never the right convention.

</details>
