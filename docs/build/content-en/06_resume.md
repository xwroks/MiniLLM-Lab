---
id: "06"
order: 6
title: Resumability
subtitle: Keep going after a power loss
duration: 50
level: Beginner
objectives:
- List the five things resumable training must save and explain the symptom when each is missing
- Implement atomic writes and fingerprint checks to avoid a half-written checkpoint and "resuming with the wrong data"
- Prove the recovery logic is correct with a bit-for-bit "resume vs continuous training" comparison
example: examples-en/step06_resume.py
commands:
- uv run python docs/build/examples-en/step06_resume.py
---

## What this step solves

Training may run for hours and get interrupted by a power loss, Ctrl+C, or OOM. If loss jumps after recovery, or training simply starts over, the earlier work is wasted.

The goal of this step is concrete: **make "run 12 steps" and "run 6 steps → save → load → run 6 more" produce the same loss sequence.**

## Design: the five-piece set, none optional

| Saved state | Symptom when missing |
|---|---|
| Model parameters | Start completely over |
| Optimizer state | Momentum/second moments reset to zero; direction changes abruptly at the resume point |
| Scheduler state | Learning rate jumps back to its initial value, effectively suddenly increasing |
| Random state (RNG) | Dropout masks and data shuffling differ, so gradients differ |
| Data position | Samples are read repeatedly; epoch counts go wrong |

There is also a "half piece": the fp16 `GradScaler` state. In fp16 it maintains a dynamic scale factor; without saving it, the gradient scale changes for the first few steps after recovery.

## Atomic writes: temporary file first, then replace

```python
tmp = path.with_name(path.name + ".tmp")
torch.save(payload, tmp)
tmp.replace(path)  # atomic within the same filesystem
```

The risk of writing the target file directly is a power loss mid-write, leaving a **corrupted checkpoint** that may have overwritten the only usable one. `replace` guarantees that readers see either the old file or the new file.

Real projects also perform a **read-back check** after writing (format version, whether it loads) to confirm the file is actually usable.

## Fingerprints: resume on a different machine, not a different experiment

Store another fingerprint in the checkpoint and compare before loading:

- **Semantic fingerprint**: model architecture, learning rate, `seq_len`, data size, seed. If any changes, it is a different experiment and must be refused;
- **Runtime fingerprint**: device, precision, GPU-memory strategy. If these change, it is just a different machine, and resuming is allowed.

The example in this step implements only the minimal version (a data fingerprint), but remember this distinction.

## Implementation

```text
uv run python docs/build/examples-en/step06_resume.py
```

The example will:

1. Run 12 steps continuously and record each step's loss (the baseline);
2. On a second timeline, run 6 steps, save, then resume from the checkpoint and finish;
3. Compare the two loss sequences bit for bit (the difference should be 0);
4. Run one counterexample: restore only the model weights and watch the run diverge immediately after the resume point.

## Acceptance criteria

- [ ] Resumed and continuous training match step by step (difference below 1e-8);
- [ ] Restoring only model weights produces an obvious deviation on the first step after resuming;
- [ ] Checkpoint writes use "temporary file + replace," so a failure midway cannot corrupt the old file;
- [ ] Loading detects a fingerprint mismatch and refuses.


<figure class="figure">
  <img src="../../diagrams/checkpoint-resume.svg" alt="Checkpoints and recovery: five-piece set, atomic writes, semantic and runtime fingerprints">
  <figcaption>Checkpoint five-piece set + atomic writes + dual fingerprints: a different machine may resume, a different experiment is refused; the acceptance criterion is step-by-step identical loss (difference &lt; 1e-6).</figcaption>
</figure>

## Common mistakes

- **Saving only `model.state_dict()`.** Weights match, but momentum and learning rate do not, so the curve still diverges.
- **Overwriting the target file directly.** A half-finished write is a half file, and the next start may not be able to read it.
- **Calling `manual_seed` again after resuming.** That overwrites the random state in the checkpoint, and every Dropout mask changes.
- **Not checking fingerprints.** Training continues on swapped data, loss curves cannot be attributed, and data errors may be hidden.

## Self-check

- [ ] I can name the five-piece set and give a "what happens if it is missing" example for each;
- [ ] I know why a temporary file + `replace` is required;
- [ ] I can design a test for "is recovery equivalent?" instead of eyeballing the curve.

## Exercises

1. Why must `torch.manual_seed(0)` not be called again after resuming? If it is, which state is broken?
2. If a checkpoint has only model weights and no data position, what happens after resuming? Explain in terms of "samples are learned again."
3. Run `uv run python docs/build/examples-en/step06_resume.py`, change `INTERRUPT_AT` from `6` to `3`, and observe whether the "max difference" is still 0; then delete the saved `rng` field and record at which step the run diverges.

<details>
<summary>Reference answer</summary>

1. `manual_seed` resets the global random number generator and overwrites the RNG state restored from the checkpoint. Dropout masks and data shuffle order then change, gradients differ from the run that "never stopped," and loss diverges immediately. The right move is to restore the RNG state, not to reseed.
2. The data loader restarts from record 0, and the model learns already-seen samples again: loss drops quickly after resuming and then plateaus; epoch counts also go wrong, so 3 intended epochs may actually run 4. It looks like "faster convergence," but the distribution is effectively reweighted by repetition.
3. With a smaller interrupt point, both timelines are shorter, but "step-by-step agreement" is a local property, so the max difference should still be 0. After deleting `rng`, the Dropout masks after resuming cannot be reproduced; divergence usually starts at the first step after resuming (on the order of 1e-2) and grows from there.

</details>
