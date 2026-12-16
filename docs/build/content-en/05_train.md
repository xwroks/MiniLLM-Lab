---
id: "05"
order: 5
title: Training core
subtitle: Replace the fake loss with real gradients
duration: 50
level: Beginner
objectives:
- Write one complete parameter update (zero → forward → loss → backward → clip → step)
- Prove that gradient accumulation is equivalent to one large batch, and explain why the loss must be divided by the number of accumulation steps
- Implement a warmup + cosine learning rate and explain what each phase solves
example: examples-en/step05_train.py
commands:
- uv run python docs/build/examples-en/step05_train.py
---

## What this step solves

Step 3 had a constant loss function; step 4 brought real data. Now connect the two: **real gradients**.

By the end of this step, you should have a minimal training core: given a batch, it computes the loss, updates parameters, and makes the loss fall steadily.

## Design: one update is seven small steps

```text
zero_grad → forward → loss → backward → clip → step → zero_grad
```

Skip any one and something breaks:

| Omitted | Symptom |
|---|---|
| `zero_grad` | Gradients accumulate across steps, the effective learning rate grows, and loss suddenly explodes |
| `backward` | Parameters never move; loss is a flat line |
| Gradient clipping | An occasional large gradient throws the parameters off and they never recover |
| `scheduler.step()` | The learning rate never decays, and training oscillates around the optimum in later steps |

<figure class="figure">
  <img src="../../diagrams/gradient-descent.svg" alt="Gradient descent moving along the loss surface toward the minimum; different step sizes trace different convergence paths">
  <figcaption>Gradient descent: walk along the loss surface toward the minimum. Too large a step oscillates around the bottom; too small a step converges slowly, which corresponds to the last row of the table above.</figcaption>
</figure>

## Gradient accumulation: equivalence can be proven

When GPU memory is short, split one large batch into several micro batches, accumulate gradients, and update once. The key is that **the loss must be divided by the number of accumulation steps**, or gradients are scaled up by N.

The math is simple: let the loss of each micro batch be `L_i`; then

```text
(Σ L_i) / N  ==  average loss of the large batch
```

So "divide each micro batch's loss by N, then backpropagate" and "backpropagate the large batch directly" produce the **same gradients**. The lab compares the two gradient sets directly with `torch.allclose`; the difference is under 1e-6.

Two boundaries that are easy to get wrong:

1. **The last incomplete accumulation group must still update**, or the tail micro batches' gradients are dropped;
2. **Clip after unscaling** (in the fp16 case), or you clip gradients that have been scaled up.

## Learning rate: warmup + cosine

```text
First W steps: lr rises linearly from 0 to base_lr     — avoid large steps while early gradients are unstable
After that   : lr decays by cosine from base_lr to 0.1×   — small steps for late convergence
```

<figure class="figure">
  <img src="../../diagrams/design-lr-warmup.svg" alt="Learning-rate curve: linear rise to the peak, then slow cosine decay; the first step's learning rate is 0">
  <figcaption>Learning-rate curve: rises linearly to base_lr over the first few steps, then decays by cosine. The chart marks the step=0, lr=0 pitfall: the caller must pass step+1 so the first update has a nonzero step size.</figcaption>
</figure>

Note one implementation detail: when `step` starts at 0, `lr` is also 0, so **the first update does nothing**. The caller must pass a 1-based step (`step + 1`), or change the formula to `(step + 1) / warmup`. This pitfall really occurred in this repository; only after the fix did the first update have a real step size.

## Implementation

```text
uv run python docs/build/examples-en/step05_train.py
```

The example does four things:

1. Train a small MLP on 128 synthetic samples and print the loss curve;
2. Compute gradients with "2 accumulation steps" and "one large batch" respectively, and compare the difference;
3. Print the warmup + cosine learning-rate curve (first value, peak, final value);
4. Verify that the final loss is clearly lower than the initial loss.

## Acceptance criteria

- [ ] After 200 steps, the final loss is less than half the initial loss;
- [ ] The difference between gradients from 2 accumulation steps and one large batch is below 1e-6;
- [ ] The learning-rate curve reaches `base_lr` at the end of warmup and ends at about `0.1 × base_lr`;
- [ ] The first parameter update has a nonzero learning rate.

## Common mistakes

- **Forgetting `zero_grad`.** Gradients accumulate across steps; loss falls and then suddenly explodes.
- **Forgetting to divide by the number of steps during accumulation.** This effectively multiplies the learning rate by N, and a small tuning change makes training diverge.
- **Updating only complete accumulation groups.** The last few micro batches' gradients are silently dropped, and the tail of the data is never learned.
- **Passing a 0-based step to warmup.** The first update has step size 0, effectively spinning for one step.

## Self-check

- [ ] I can write the seven steps of one parameter update from memory and state the symptom of omitting each;
- [ ] I can compute by hand the effective batch for "micro 2 × accumulation 4";
- [ ] I know what warmup and cosine each solve, and I can sketch the curve.

## Exercises

1. If the loss is not divided by the number of accumulation steps, what does the effective learning rate become? Why does it not error immediately, but instead "diverge suddenly after training for a while"?
2. Why must gradient clipping happen after `unscale`? If you do not unscale, what are you clipping?
3. Run `uv run python docs/build/examples-en/step05_train.py`, change `ACCUM` from `2` to `4`, observe whether the gradient-equivalence check and the loss curve still hold, and explain why a smaller micro batch requires correspondingly more steps.

<details>
<summary>Reference answer</summary>

1. Gradients are scaled up by N (N is the number of accumulation steps), equivalent to multiplying the learning rate by N. It does not error immediately because each single update is still numerically in range; but parameters move N times faster and cross past the optimum after a few steps, so loss starts oscillating and then diverges, appearing as "fine for the first few dozen steps, then suddenly bad."
2. During fp16 training, GradScaler scales up the loss before backpropagation, so gradients carry the scale factor too. Call `unscale_` first to recover the true gradients, and only then does the clipping threshold mean anything; without unscaling, you clip the scaled-up gradients as if they were real, which clips far too aggressively and the model cannot learn.
3. With accumulation set to 4, each micro batch is only 1/2 or 1/4 of its previous size, so per-step gradient noise is larger; as long as the loss is still averaged over groups and the last incomplete group also updates, equivalence still holds. But the same data is split into more chunks, so more steps are needed to cover one epoch; training steps must increase accordingly, or it will "seem to converge more slowly."

</details>
