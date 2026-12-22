---
id: ch17b
order: 20
number: '21'
section: Training and Inference
title: Data Engineering
nav_title: Data Engineering
subtitle: Model capability is often capped by the data
level: Advanced
path: Main track
math_level: 2
code_level: 3
visual_min: 3
practice_min: 3
archetype: concept
duration: 35
prereq:
- ch16
- ch17
objectives:
- Be able to list the four kinds of quality problems in pretraining data and give one executable check for each
- Be able to explain which part of training deduplication, quality filtering, decontamination, and mixing each affect
- Be able to write a minimal data acceptance checklist instead of looking only at file size
objective_exercises:
- [1]
- [2]
- [3]

labs:
- labs/34_data_pipeline.py
experiments:
- experiments/05_data_quality.py
commands:
- uv run python labs/34_data_pipeline.py
- uv run python experiments/05_data_quality.py
- uv run MiniLLM-Lab prepare --synthetic
format: markdown---

### Opening question

Two people run the same code, with the same random seed and the same hyperparameters, yet get different loss curves. The most common cause is not the model but the data: one uses the `text` field while the other uses `instruction` / `output`; one corpus is 3% duplicates while the other has been deduplicated; one mixes test questions into the training set.

A model only fits the distribution you give it. What is in the data, how much of it repeats, and how it is mixed all turn directly into model behavior. **Data engineering is not the chore of cleaning files; it sets the ceiling on model capability.**

### Minimal approach: train as long as there is text

The easiest approach is:

```python
records = [json.loads(line) for line in open("data/raw/pretrain.jsonl")]
tokens = [tokenizer(r["text"]) for r in records]
```

It assumes four things: the field name happens to be right, there are no duplicates, the lengths are similar, and the data will never change. In real projects, usually none of these four assumptions holds. A more robust approach treats data as a **verifiable pipeline**: normalize → deduplicate → shuffle → write to disk → bucket → fingerprint.

<div class="figure">
<svg style="max-width:1000px" viewBox="0 0 1000 280" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Six stages of the data pipeline: normalize fields and encoding, deduplicate repeats, shuffle to avoid order bias, write shards to disk, bucket by length, and fingerprint version and provenance">
  <title>Data is not read in and trained on; it is a six-stage pipeline</title>
  <text x="500" y="26" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">Six stages, and every stage must leave a checkable record</text>
  <g font-size="14">
    <rect x="20" y="60" width="145" height="92" rx="9" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/>
    <text x="92" y="86" text-anchor="middle" font-weight="700" fill="#1D4ED8">1 Normalize</text>
    <text x="92" y="110" text-anchor="middle" font-size="13" fill="#1A1F2E">Unify fields / encoding</text>
    <text x="92" y="130" text-anchor="middle" font-size="13" fill="#5A6172">text, instruction...</text>
    <rect x="185" y="60" width="145" height="92" rx="9" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/>
    <text x="257" y="86" text-anchor="middle" font-weight="700" fill="#0E7490">2 Dedupe</text>
    <text x="257" y="110" text-anchor="middle" font-size="13" fill="#1A1F2E">Exact + near</text>
    <text x="257" y="130" text-anchor="middle" font-size="13" fill="#5A6172">hash / MinHash</text>
    <rect x="350" y="60" width="145" height="92" rx="9" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/>
    <text x="422" y="86" text-anchor="middle" font-weight="700" fill="#6D28D9">3 Shuffle</text>
    <text x="422" y="110" text-anchor="middle" font-size="13" fill="#1A1F2E">Fixed-seed shuffle</text>
    <text x="422" y="130" text-anchor="middle" font-size="13" fill="#5A6172">Avoid order bias</text>
    <rect x="515" y="60" width="145" height="92" rx="9" fill="#FFF7ED" stroke="#EA580C" stroke-width="2"/>
    <text x="587" y="86" text-anchor="middle" font-weight="700" fill="#C2410C">4 Write</text>
    <text x="587" y="110" text-anchor="middle" font-size="13" fill="#1A1F2E">Shard to files</text>
    <text x="587" y="130" text-anchor="middle" font-size="13" fill="#5A6172">Reproducible shards</text>
    <rect x="680" y="60" width="145" height="92" rx="9" fill="#F0FDF4" stroke="#16A34A" stroke-width="2"/>
    <text x="752" y="86" text-anchor="middle" font-weight="700" fill="#15803D">5 Bucket</text>
    <text x="752" y="110" text-anchor="middle" font-size="13" fill="#1A1F2E">Organize by length</text>
    <text x="752" y="130" text-anchor="middle" font-size="13" fill="#5A6172">Less padding</text>
    <rect x="845" y="60" width="135" height="92" rx="9" fill="#FEF2F2" stroke="#DC2626" stroke-width="2"/>
    <text x="912" y="86" text-anchor="middle" font-weight="700" fill="#B91C1C">6 Fingerprint</text>
    <text x="912" y="110" text-anchor="middle" font-size="13" fill="#1A1F2E">Version / source</text>
    <text x="912" y="130" text-anchor="middle" font-size="13" fill="#5A6172">Data card</text>
  </g>
  <g stroke="#64748B" stroke-width="2" marker-end="url(#arrow20)">
    <defs><marker id="arrow20" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0, 8 3, 0 6" fill="#64748B"/></marker></defs>
    <line x1="165" y1="106" x2="181" y2="106"/>
    <line x1="330" y1="106" x2="346" y2="106"/>
    <line x1="495" y1="106" x2="511" y2="106"/>
    <line x1="660" y1="106" x2="676" y2="106"/>
    <line x1="825" y1="106" x2="841" y2="106"/>
  </g>
  <text x="500" y="190" text-anchor="middle" font-size="14" fill="#1A1F2E">Every stage yields checkable numbers: dedup rate, PII hits, benchmark coverage, shard count, fingerprint.</text>
  <text x="500" y="218" text-anchor="middle" font-size="13" fill="#B91C1C">Cleaning without records = no reproducibility; another machine or run can give different results.</text>
  <text x="500" y="252" text-anchor="middle" font-size="13" fill="#5A6172">Order matters: dedup must happen before the train/val split, or training data contaminates validation.</text>
</svg>
<p class="figure-caption"><strong>Figure 21-1</strong> The six stages of the data pipeline: normalize, deduplicate, shuffle, write to disk, bucket, and fingerprint. Every stage has to leave checkable numbers so results can be reproduced and traced.</p>
</div>


### Data sources: first ask whether it may be used

Pretraining corpora usually come from web pages, books, code, encyclopedias, papers, and synthetic data. The first task is not to download but to record **source, license, and purpose**:

- Web crawls must respect site terms and robots conventions, and keep the URL, crawl time, and license;
- For books, papers, and code, confirm the scope of authorization, and do not treat "readable" as "trainable";
- User data must first go through PII scanning and anonymization; delete it when possible, and record the risk when it cannot be deleted;
- Synthetic data must tag the generating model, prompt, and filtering rules, so the model's errors are not fed back into the model.

Source records are not formalism. When something goes wrong, you must be able to answer: where did this sample come from, why was it kept, and who approved it.

For field formats, dataset conversion, the `prepare` command, and data card templates, see <a href="../../data-guide.en.md">docs/data-guide.en.md (shared operations manual, common to pretraining / SFT / DPO)</a>. This chapter covers only data engineering judgment and does not repeat the manual.

### Quality filtering: keep noise out before training

Low-quality samples do not make training fail; they only teach the model bad habits. Common checks include:

- **Length**: too short lacks context; too long may be a whole page of boilerplate or logs;
- **Language**: use a language identifier to filter fragments outside the target language, and do not mistake gibberish for multilingual data;
- **Repetition**: paragraph-level repeats, template sentences, navigation bars, copyright notices;
- **Symbol ratio**: lots of punctuation, HTML tags, or control characters usually means junk;
- **Safety**: adult content, hate, malicious code, personal privacy.

Rule-based filtering is cheap but has limited coverage; classifiers generalize better but can cause false positives. In practice: "rules screen out obvious junk first, a classifier scores what remains, and human spot checks calibrate the threshold," while keeping the samples caught by each rule so they can be reviewed later.

### Deduplication: repeated samples change the distribution

Duplication is not just "training a few more times." It makes some passages get learned repeatedly, changes the effective data mix, and can also let benchmark questions enter the training set through duplicates. At minimum, separate two layers:

1. **Exact deduplication**: hash the normalized content and keep only one copy of exact matches;
2. **Near deduplication**: use MinHash / SimHash to find copies that "changed only a few characters."

Deduplication must happen **before the train/validation split**. Dedupe first and then split, and the same passage cannot appear on both sides; split first and then dedupe, and the validation set is contaminated by the training set. The dedup rate is itself an acceptance metric: if a web corpus has an unusually low dedup rate, the crawl or normalization is usually broken.

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 270" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Deduplication versus split order: dedupe first then split keeps validation clean; split first then dedupe lets the same content appear on both sides, causing leakage">
  <title>Wrong order contaminates the validation set</title>
  <text x="230" y="28" text-anchor="middle" font-size="16" font-weight="700" fill="#15803D">Correct: dedupe, then split</text>
  <text x="670" y="28" text-anchor="middle" font-size="16" font-weight="700" fill="#B91C1C">Wrong: split, then dedupe</text>
  <g font-size="13">
    <rect x="40" y="52" width="360" height="50" rx="8" fill="#F0FDF4" stroke="#16A34A"/>
    <text x="220" y="82" text-anchor="middle" fill="#166534">Full corpus → exact/near dedupe</text>
    <rect x="40" y="120" width="170" height="50" rx="8" fill="#EFF6FF" stroke="#3B82F6"/>
    <text x="125" y="150" text-anchor="middle" fill="#1D4ED8">Training set</text>
    <rect x="230" y="120" width="170" height="50" rx="8" fill="#FFF7ED" stroke="#EA580C"/>
    <text x="315" y="150" text-anchor="middle" fill="#C2410C">Validation set</text>
    <line x1="220" y1="102" x2="125" y2="116" stroke="#64748B" stroke-width="1.5"/>
    <line x1="220" y1="102" x2="315" y2="116" stroke="#64748B" stroke-width="1.5"/>
    <text x="220" y="196" text-anchor="middle" fill="#15803D">A passage lands on one side only</text>
    <rect x="480" y="52" width="360" height="50" rx="8" fill="#FEF2F2" stroke="#DC2626"/>
    <text x="660" y="82" text-anchor="middle" fill="#991B1B">Full corpus → split train/val first</text>
    <rect x="480" y="120" width="170" height="50" rx="8" fill="#EFF6FF" stroke="#3B82F6"/>
    <text x="565" y="150" text-anchor="middle" fill="#1D4ED8">Training set</text>
    <rect x="670" y="120" width="170" height="50" rx="8" fill="#FFF7ED" stroke="#EA580C"/>
    <text x="755" y="150" text-anchor="middle" fill="#C2410C">Validation set</text>
    <line x1="660" y1="102" x2="565" y2="116" stroke="#64748B" stroke-width="1.5"/>
    <line x1="660" y1="102" x2="755" y2="116" stroke="#64748B" stroke-width="1.5"/>
    <rect x="540" y="128" width="100" height="34" rx="6" fill="#FEE2E2" stroke="#DC2626" stroke-dasharray="4 3"/>
    <text x="590" y="150" text-anchor="middle" fill="#B91C1C">same copy</text>
    <rect x="700" y="128" width="100" height="34" rx="6" fill="#FEE2E2" stroke="#DC2626" stroke-dasharray="4 3"/>
    <text x="750" y="150" text-anchor="middle" fill="#B91C1C">same copy</text>
    <text x="660" y="196" text-anchor="middle" fill="#B91C1C">Validation leakage: inflated scores</text>
  </g>
  <text x="450" y="240" text-anchor="middle" font-size="13" fill="#5A6172">Dedupe before splitting so validation truly represents unseen data; this ordering is easier to overlook than the dedup algorithm itself.</text>
</svg>
<p class="figure-caption"><strong>Figure 21-2</strong> Deduplication versus split order: dedupe first and then split keeps the validation set clean; split first and then dedupe lets the same content land on both sides, causing validation leakage and inflated scores.</p>
</div>


### Decontamination: benchmarks must not enter the training set

Data contamination means that test questions, answers, or text highly similar to test questions appear in the training corpus. It inflates leaderboard scores and is hard to rule out completely. At minimum:

- Check n-gram overlap against common benchmarks;
- Remove matching samples from the training set and record how many were removed;
- State in the report "which benchmarks were used, what decontamination was done, and how much risk remains."

Decontamination is not one-time. Whenever the data, benchmark, or split changes, rerun it.

<figure class="chart-figure" data-chart="data-quality-funnel" data-fallback="../diagrams/data-quality-funnel.svg">
  <div class="chart-stage" role="img" aria-label="Animated bar chart: 7 raw samples become 5 after exact deduplication, then 4 after benchmark decontamination; 2 PII hits and a 28.6% dedup rate"></div>
  <noscript><img src="../diagrams/data-quality-funnel.svg" alt="Animated bar chart: 7 raw samples become 5 after exact deduplication, then 4 after benchmark decontamination; 2 PII hits and a 28.6% dedup rate"></noscript>
  <figcaption>Figure 21-3 Throughput of the three gates: 7 raw samples become 5 after exact deduplication and 4 after benchmark decontamination; the dedup rate is 28.6%, there are 2 PII hits, and benchmark 5-gram coverage reaches 100%. This is a minimal synthetic experiment; a real project must still examine data scale and distribution.</figcaption>
</figure>

### Mixing and curriculum: more is not always better

Data mixing determines what the model is good at. More web pages make the model better at writing web pages; less code makes it weaker at code; less math data puts it at a disadvantage on reasoning problems. There is no universal answer for mixing; rely on small-scale ablation experiments:

- First set a **base mix** that guarantees general language ability;
- Then weight target domains, but do not let a single source exceed half;
- Record each source's sampling weight, token count, and epoch count;
- After validating on a small model, scale up to formal training.

Curriculum learning (easy first, hard later; short first, long later) can be tried, but it is not a panacea. For most projects, doing deduplication, decontamination, and mixing cleanly yields more benefit than a complicated curriculum.

### Tokenization, packing, and splitting

Before data enters the model, it also has to pass through the tokenizer:

- **Fertility**: the same passage can produce very different token counts under different tokenizers; both the context window and cost are counted in tokens;
- **Truncation**: overlong samples must be truncated, with the ratio recorded, not silently dropped;
- **Packing**: pack multiple short samples into one sequence, using attention boundaries or document boundaries to prevent cross-sample attention;
- **Splitting**: make a deterministic train/val split by content hash so the same seed is reproducible;
- **Fingerprints**: record fingerprints of the tokenizer, data files, split, and meta so a data change can be detected.

These details become code in Chapter 42; for now, remember: **the data pipeline must be able to answer "what is this data, where did it come from, how was it cut, and how was it split?"**

### Minimal acceptance checklist

Before starting training, answer at least these six questions:

1. Is the structure of every record consistent?
2. How many records are there before and after deduplication, and what is the dedup rate?
3. How many PII hits did the scan find, and how were they handled?
4. How many samples did benchmark decontamination remove?
5. What are the token count and sampling weight of each source?
6. Are the train/val split and tokenizer fingerprints recorded?

Only when all six questions have numbers is the data "trainable"; looking only at file size is not acceptance at all.

### Data cards and model cards

When training and releasing, leave at least one "card" for each, so people later do not have to guess from the code:

- **Dataset card**: source, license, time range, languages, sample count and token count, dedup rate, PII handling, benchmark decontamination, known biases;
- **Model card**: base model, training data, training stages, hyperparameters, evaluation results, known failure cases, intended and prohibited uses, hardware and inference cost.

A card is not a marketing page. It should let others reproduce your evaluation and know "what this data or this model must not be used for." When the data or license changes, update the card first, then release a new version; a checkpoint without a card should not be treated as a deliverable.

## Knowledge Cards

### Card 1: What source selection and cleaning clean

- **Question**: What do data source selection and cleaning clean?
- **30-second intuition**: Like picking vegetables, washing off mud, and removing rotten leaves before cooking; if the ingredients are unclean, everything downstream is wasted.
- **Look at the figure**: Figure 21-1. First find the inputs, outputs, and conclusion, then read the caption.
- **By hand / demo**: Given 5 dirty records, write one cleaning action for each.
- **One-sentence definition**: Data sources determine coverage; cleaning removes gibberish, ads, duplicates, and harmful content.
- **Common misconception**: Looking only at file size, not token count and dedup rate.
- **Check question**: Can you state what quality filtering, deduplication, decontamination, and mixing each solve?

### Card 2: Why deduplication and mixing affect training

- **Question**: Why do deduplication and mixing affect training?
- **30-second intuition**: The same dish repeated ten times overpowers every other flavor; the mix is the menu ratio.
- **Look at the figure**: Figure 21-2. First find the inputs, outputs, and conclusion, then read the caption.
- **By hand / demo**: In 100 records, 60 are duplicates; how many remain after deduplication?
- **One-sentence definition**: Deduplication keeps the model from memorizing samples; mixing controls the share of code, Chinese, English, and other data.
- **Common misconception**: Splitting first and then deduplicating.
- **Check question**: Can you explain why deduplication must happen before splitting?

### Card 3: Why data contamination distorts evaluation

- **Question**: Why does data contamination distort evaluation?
- **30-second intuition**: Slipping the answers into the workbook before the exam; a high score no longer means you can solve the problems.
- **Look at the figure**: Figure 21-3. First find the inputs, outputs, and conclusion, then read the caption.
- **By hand / demo**: Name two ways to check contamination: n-gram overlap and a time-based test-set split.
- **One-sentence definition**: Test questions enter the training corpus, so the model may memorize answers instead of learning to reason.
- **Common misconception**: Mixing a benchmark into the pretraining corpus.
- **Check question**: Can you give an acceptance checklist covering token count, dedup rate, PII, contamination, and fingerprints?

## Terminology Cards

- **Data Cleaning**: Processing steps that remove garbled text, ads, boilerplate, duplicates, and harmful content. Role: Improves corpus quality and reduces wasted Tokens and noise. [Glossary](../site/en/glossary.html#term-data-cleaning)
- **Deduplication**: Removing identical or near-duplicate training samples. Role: Prevents memorization, distribution skew, and validation leakage. [Glossary](../site/en/glossary.html#term-deduplication)
- **Data Mixture**: The sampling proportions of data from different sources, languages, and domains during training. Role: Shapes the distribution and balance of model capabilities. [Glossary](../site/en/glossary.html#term-data-mixture)
- **Data Contamination**: When evaluation questions or answers appear in training data, inflating scores and distorting evaluation. Role: Reminds learners to verify separation between training and evaluation data. [Glossary](../site/en/glossary.html#term-data-contamination)
- **Token**: The smallest unit of text the model reads and writes, such as a character, word, or subword piece. Role: Turns raw text into the integer sequence the model processes. [Glossary](../site/en/glossary.html#term-token)

## Summary

The core of data engineering is not washing files clean; it is making "the distribution the model sees" explainable, reproducible, and verifiable. Source and license are the bottom line; quality filtering and deduplication determine the signal-to-noise ratio; decontamination protects evaluation; mixing determines capability bias; tokenization, packing, and fingerprints keep training reproducible. Model capability is often capped by the data, so get the data right before talking about models and compute.

## Common Mistakes

- **Looking only at file size, not token count and dedup rate.** A large file does not mean more effective tokens; duplicates and junk dilute the training signal.
- **Splitting before deduplicating.** The same content can enter both the training set and the validation set, making validation loss artificially low.
- **Mixing a benchmark into the pretraining corpus.** Scores become inflated, and post-processing cannot fix it.
- **Ignoring source licenses and PII.** Being downloadable does not mean being trainable, and being trainable does not mean personal information may be kept.
- **Comparing loss/PPL directly across different tokenizers.** When tokenization changes, both the denominator and sequence length change, so the numbers are not comparable.

## Self-Check

> If you get one wrong, revisit this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, revisit "By hand / demo".

- [ ] Can state what quality filtering, deduplication, decontamination, and mixing each solve;
- [ ] Can explain why deduplication must happen before splitting;
- [ ] Can give an acceptance checklist covering token count, dedup rate, PII, contamination, and fingerprints;
- [ ] Can explain which metrics are not directly comparable after changing the tokenizer.

<div class="think-box exercise-box" id="exercises-ch17b">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>Why does data quality set the ceiling on model capability? Answer from the angles of "distribution" and "effective tokens."</li>
            <li>What do exact deduplication and near deduplication each solve? Why must deduplication happen before the train/val split?</li>
          <li>Run `uv run python labs/34_data_pipeline.py`, change only `SHUFFLE_SEED` in the script from 7 to 8 (do not touch `CORPUS_SEED`), and run it again; then run `uv run python experiments/05_data_quality.py`, record the dedup rate, PII hits, and benchmark overlap, and compare which layer of the data pipeline each script verifies.</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>The model fits the distribution of the training data; duplicates, junk, and contamination change the effective mix and make the model treat noise as signal. Effective tokens determine how much real content each gradient step comes from; file size is not the effective token count.</li>
              <li>Exact deduplication removes identical content; near deduplication removes copies with only a few characters changed. Splitting first and then deduplicating lets the same content land in both the training set and the validation set, causing validation leakage; deduplicating first and then splitting keeps the two sides independent.</li>
              <li>The script separates "the seed that generates the synthetic corpus" and "the seed that shuffles the order" into `CORPUS_SEED` and `SHUFFLE_SEED`. When only `SHUFFLE_SEED` changes, the text content, the deduplicated count (122 raw records minus 2 duplicates leaves 120), and the total token count all stay the same; what changes are the shuffle order, the composition of each batch, the padding ratio of random sampling, and the fingerprint of `tokens.bin` (the token order changed). Bucket padding is determined only by length sorting and does not change with the shuffle; changing to a different batch of synthetic text requires changing `CORPUS_SEED`. The same holds in real projects: the data content version and the sampling order version must be recorded separately, or you cannot tell whether a metric change came from the data or from the order.</li></ol>
          </details>
        </div>
