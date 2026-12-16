---
id: "04"
order: 4
title: Data pipeline
subtitle: From raw JSONL to reproducible batches
duration: 50
level: Beginner
objectives:
- Normalize messy raw records, deduplicate them, and shuffle by seed, and explain the consequence when each step fails
- Design an on-disk layout of "memmap + index + manifest fingerprint" and compute its file size
- Use length bucketing to answer "how much compute does padding waste?"
example: examples-en/step04_data.py
commands:
- uv run python docs/build/examples-en/step04_data.py
---

## What this step solves

Once the skeleton runs, the first real component is **data**. It looks like the simplest one (read files, split tokens), but it is actually where the landmines are: inconsistent formats, duplicate samples, non-reproducible shuffles, and nobody knowing when the data was swapped.

By the end of this step, you should have a reproducible pipeline: **raw files in, trainable batches out, with fingerprints**.

## Design: a five-stage pipeline

```text
read → normalize → dedupe → shuffle (seed) → write (memmap + index) → bucket → fingerprint
```

| Stage | If skipped | Criterion |
|---|---|---|
| Normalize | Three schemas mixed together; the training script needs branches | Every record has the same shape |
| Dedupe | Duplicate samples are learned repeatedly and the distribution changes quietly | Count after dedupe = number of unique contents |
| Seed-based shuffle | Two prepare runs produce different orders, so "the same experiment" no longer holds | Same seed gives the same result twice |
| memmap write | Re-tokenize on every training run; slow and memory-hungry | File size = 4 bytes × token count |
| Bucketing | Padding eats a large share of compute | Padding ratio drops significantly |
| Fingerprint | Old checkpoints are reused with new data, so curves cannot be attributed | Changing one byte changes the fingerprint |

## On-disk format: why binary plus an index

A common approach is to store all samples in one huge JSON array. The problem is that **reading one record parses the whole file**. Worse is memory: a multi-GB JSON file is read fully into memory.

Switch to binary plus an index:

```text
tokens.bin     all tokens stored contiguously (int32)
index.json     list of [offset, length]: where record i's tokens start and how long they are
manifest.json  version, record count, seq_len, tokenizer fingerprint, file list
```

Reading record i only requires `seek` to `offset` and reading `length` int32 values. Memory use is decoupled from total data size, which is why real training frameworks commonly use this layout.

**One number to remember**: `int32` takes 4 bytes per token. File size is a direct check: `size == 4 × total tokens`; if it does not match, the file was written wrong.

## Bucketing: not a faster algorithm, less waste

When variable-length sequences are batched, they are padded to the longest in the batch. With random grouping, one long sample drags a dozen short samples into zero padding:

```text
random sampling:  padding about 40%
length bucketing: padding about 6%
```

Bucketing changes neither the model nor the data; it only **puts samples of similar length in the same batch**. For the same compute, there are more valid tokens.

## Manifest and fingerprints

The manifest records "what this data is": record count, `seq_len`, file list, and `tokenizer` fingerprint. Write it into the checkpoint's compatibility info before training starts, and you get:

- Different GPU or precision: resuming is allowed (a runtime difference);
- Different tokenizer or data: loading is refused (a semantic difference).

## Implementation

```text
uv run python docs/build/examples-en/step04_data.py
```

The example runs the full five-stage pipeline in a temporary directory and verifies four criteria: dedupe count, same-seed consistency, file size, and the bucketed padding ratio. It cleans up automatically, leaving no data in the repository.

## Acceptance criteria

- [ ] Inputs in all three schemas are normalized to the same shape;
- [ ] Two shuffles with the same seed have identical first 5 records;
- [ ] `tokens.bin` size = 4 × token count;
- [ ] The bucketed padding ratio is less than half the random-sampling ratio.


<figure class="figure">
  <img src="../../diagrams/train-dataflow.svg" alt="Training data flow: JSONL → tokenize and pack → memmap + offsets → bucketed batches">
  <figcaption>Training data flow: three tools each handle one stage, and the training loop reads only the manifest; file size = 4 × total valid tokens.</figcaption>
</figure>

## Common mistakes

- **Shuffling before deduplicating.** Deduplicating first and then shuffling is more stable; the reverse makes which copy is kept depend on the seed.
- **Writing shuffle without a seed.** Even the same prepare can yield two different orders.
- **Reading the whole JSON file directly.** Memory fills up as data grows, and every read re-parses it.
- **Not writing a manifest.** Nobody knows when the tokenizer changes, and loss drifts mysteriously when a checkpoint is reused.
- **Treating padding as "no big deal."** It directly eats compute; random grouping can waste nearly half of it.

## Self-check

- [ ] I can state the failure consequence of each stage in the five-stage pipeline;
- [ ] I can explain what memmap + index saves compared with "one big JSON";
- [ ] I can verify on-disk correctness from file size.

## Exercises

1. Why is "normalize before dedupe" more reliable than "dedupe before normalize"? Give an example of a duplicate that would be missed.
2. A dataset has 12,000 sequences averaging 40 tokens each. About how large is it on disk as int32? What risk comes with switching to int16?
3. Run `uv run python docs/build/examples-en/step04_data.py`, change `SEQ_BATCH` from `8` to `2`, record the random and bucketed padding ratios, and explain why the gap between them changes.

<details>
<summary>Reference answer</summary>

1. Dedupe depends on "what counts as the same record," which normalization defines. If you dedupe first, `{"text": "a b"}` and `{"text": "a  b"}` (two spaces) are treated as two records; normalize whitespace and fields first, then dedupe, and you can recognize them as the same. Normalizing first also makes the "which copy is kept" rule more stable.
2. 12,000 × 40 × 4 bytes ≈ 1.92 MB. Switching to int16 halves the file, but int16 represents only 65,536 distinct values; a vocabulary larger than that overflows (different tokens map to the same value). You must trade off vocabulary size against precision and add bounds checks.
3. With a smaller batch, random grouping more often pairs one long sample with one short sample, so the padding ratio usually rises; bucketing still groups similar lengths, so its ratio changes little. The gap can therefore widen. This shows that the benefit of bucketing depends on both batch size and the length distribution.

</details>
