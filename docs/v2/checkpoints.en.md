> 🌐 Language / 语言: [简体中文](checkpoints.md) · **English**

> This is not an exam, but six review sessions. Each checkpoint takes 10–15 minutes: close the book and answer first, then run a task; move on once you get 4/5 right, otherwise go back to the matching chapters.

## Checkpoint 0: Find your starting point

- Can't yet explain dot products, gradients, and softmax clearly: first read the [Basics volume](site/en/basics.html#basic0) or Chapters 3–11.
- Can explain attention and Q/K/V: you can start at Chapter 17 and skip the earlier catch-up.
- Can independently write a CLI, configuration, and tests: after Chapter 22, you can enter the systems track in Chapters 39–48; before you start, read Chapter 31 on evaluation methodology.
- Want to start with applications: after completing Chapters 25–26, read Chapter 31 on evaluation first, then go to Chapters 32–35 (LoRA / RAG / Agent / safety), and finish with the Chapter 38 domain assistant capstone. The Chapter 48 engineering delivery capstone belongs to the systems track and requires completing Chapters 39–48 first.

## Checkpoint 1: Foundations and neural networks

**Covers**: [Chapters 3–11](site/en/ch2.html#ch2), [Basics volume](site/en/basics.html#basic0).

1. Why is cosine similarity unaffected when a vector is scaled up as a whole?
2. How many parameters does `nn.Linear(4, 3)` have? Give the shapes.
3. Does the gradient point toward rising or falling loss? Why do we take a negative sign when updating?
4. Why do we subtract the maximum value before computing softmax?
5. Why can't a single-layer perceptron separate XOR?

<details>
<summary>Reference points</summary>
<ol>
<li>Cosine compares only the angle; scaling a vector changes only its magnitude, not its direction.</li>
<li>A 4×3 weight matrix plus 3 biases, 15 in total; input [B,4], output [B,3].</li>
<li>The gradient points in the direction of increasing loss; parameter updates move along the negative gradient so that the loss decreases.</li>
<li>It prevents exponential overflow without changing the softmax result.</li>
<li>XOR is not linearly separable; a single-layer perceptron can only draw one straight line.</li>
</ol>
</details>

**Task**: Run `uv run python labs/05_neuron.py`, work through `z = w·x + b` by hand, then compare with the script output.  
**Pass**: Get at least 4 of the 5 questions right; explain how `z`, the activation, and the output relate to each other.

## Checkpoint 2: Language models

**Covers**: [Chapters 13–16](site/en/ch11.html#ch11).

1. How do you count the bigram probability `P(eating | like)`?
2. What problem does add-one smoothing solve, and what does it cost?
3. Why can't perplexity be compared directly across vocabularies?
4. What does an embedding layer actually do? Why does the same token id always map to the same vector?
5. Why is RNN training hard to parallelize?

<details>
<summary>Reference points</summary>
<ol>
<li>Count how many times "eating" follows "like" in the corpus, then divide by how many times "like" appears.</li>
<li>It keeps unseen combinations from having probability 0; the cost is that probability is assigned to unobserved combinations, and the smoothing term gets diluted when the vocabulary is large.</li>
<li>PPL depends on the vocabulary and tokenization; with different vocabularies, both the denominator and the sequence length differ.</li>
<li>It looks up a table by token id; the same id points to the same row of parameters, and training updates that row.</li>
<li>Step t depends on the hidden state from step t−1, so the time steps must run serially.</li>
</ol>
</details>

**Task**: Run `uv run python labs/10_ngram.py` and `uv run python labs/11_word_embedding.py`, and record one probability and one vector update.  
**Pass**: Can name the limitation of each stage in counting → continuous representation → sequence models.

## Checkpoint 3: Transformers and tokenization

**Covers**: [Chapters 17–20](site/en/ch14.html#ch14).

1. What question do Q, K, and V each answer?
2. Why must the causal mask be applied before softmax?
3. What capability does multi-head attention add over a single head? What is the cost?
4. How does BPE handle both common and rare words?
5. How do the attention masks of the encoder and decoder differ?

<details>
<summary>Reference points</summary>
<ol>
<li>Q is what the current position is looking for, K is what index the other positions provide, and V is the content that gets aggregated.</li>
<li>The mask sets future-position scores to −∞ so their weights become 0 after softmax; zeroing them after softmax would break normalization.</li>
<li>Multiple subspaces observe different relationships in parallel; the cost is extra projection, GPU memory, and multi-head scheduling overhead.</li>
<li>Frequent pieces merge into one token, while rare words fall back to smaller units, avoiding a vocabulary explosion.</li>
<li>The encoder can see the whole sequence; the decoder can see only the generated prefix and uses a causal mask.</li>
</ol>
</details>

**Task**: Run `uv run python labs/13_attention.py`, increase the sequence length, and observe how the attention matrix and the amount of computation change.  
**Pass**: Can draw one data flow through attention and explain where O(n²) comes from.

## Checkpoint 4: Data, pretraining, and alignment

**Covers**: [Chapters 21–25](site/en/ch17b.html#ch17b).

1. Why must deduplication happen before the train/val split?
2. Why does pretraining use `tokens[:-1]` as input and `tokens[1:]` as labels?
3. Why does SFT compute loss only on the assistant segment?
4. What do the scaling-law formula `C ≈ 6ND` and "about 20 tokens per parameter" each mean?
5. Why does the DPO margin involve both the policy model and the reference model?

<details>
<summary>Reference points</summary>
<ol>
<li>Splitting first and deduplicating later lets the same content enter both training and validation, causing validation leakage.</li>
<li>It is next-token prediction: the input at position i predicts the label at position i+1.</li>
<li>The model needs to learn how to answer, not to repeat the question; labels in the prompt segment are set to −100.</li>
<li>`C ≈ 6ND` is a rough estimate of training compute; about 20 tokens per parameter is an empirical compute-optimal ratio, not an exact law.</li>
<li>DPO compares probability gains relative to the reference model; only with the reference model present can "relatively better" be defined.</li>
</ol>
</details>

**Task**: Run `uv run python labs/34_data_pipeline.py`, change the shuffle seed once, and observe whether the training-sample order, padding ratio, and data fingerprint change. The validation split is decided by `MiniLLM-Lab prepare` from content hashes; you need to inspect the manifest, and this lab does not demonstrate that step.  
**Pass**: Can explain what distribution each of data engineering, pretraining, SFT, and DPO changes.

## Checkpoint 5: Inference, evaluation, and applications

**Covers**: [Chapters 26–28 and 31–37](site/en/ch21.html#ch21).

1. Which part of the computation does the KV cache save? Why can't it turn prefill's O(n²) into O(n)?
2. Why does 4-bit quantization push ordinary weights onto the same grid point?
3. Which models do recall and reranking use in RAG, and why can reranking only pick from the candidates?
4. What are the three termination conditions for an Agent?
5. Why can't benchmark scores directly represent usability?

<details>
<summary>Reference points</summary>
<ol>
<li>It saves the repeated K/V computation for past tokens; prefill still has to compute pairwise attention over the current sequence.</li>
<li>Outliers stretch the scale, and 4-bit has only 16 grid points, so ordinary weights land on the same point.</li>
<li>Recall usually uses a two-tower model or vector similarity, and reranking uses a cross-encoder; reranking has no new candidates, so anything recall misses cannot be recovered.</li>
<li>max_steps, duplicate detection, and timeout; stop when any one holds.</li>
<li>Leaderboards can be contaminated and overfit to format, and they differ from real tasks in distribution, latency, cost, and safety.</li>
</ol>
</details>

**Task**: Run `uv run python labs/25_rag.py`, deliberately remove the correct document, and observe whether reranking can still recover it.  
**Pass**: Can trace a failing sample through "retrieval → reranking → generation → guardrails".

## Checkpoint 6: Systems engineering and release

**Covers**: [Chapters 39–48](site/en/ch34.html#ch34).

1. Why must dependencies go in only one direction? What concrete problems does a reverse import cause?
2. Why does the "minimum runnable" version use fake training first? What can it verify, and what can't it verify?
3. What are the five pieces of state a resumable checkpoint must contain at minimum?
4. Why should an inference service distinguish 422, 429, and 500?
5. What does "three things must happen at the same time" mean at release?

<details>
<summary>Reference points</summary>
<ol>
<li>A reverse dependency creates a cycle: lower layers cannot be imported on their own, and unit tests are forced to load the entire training stack.</li>
<li>It first verifies arguments, configuration, logging, exit codes, and failure paths; it cannot verify gradients, GPU memory, or numerical correctness.</li>
<li>Model parameters, optimizer state, scheduler, RNG, and data position; plus a fingerprint and atomic writes.</li>
<li>422 is a request/parameter error, 429 is admission/capacity, and 500 is a service fault; different errors need different retry policies.</li>
<li>Tests pass, gates pass, and the version and tag are applied together; if any one is missing, the history no longer lines up.</li>
</ol>
</details>

**Task**: Run `uv run python docs/build/examples/step03_cli.py train --steps 5` and check the exit code and output.  
**Pass**: Can attribute a failure to the entry point / application / lower layer and write a reproducible criterion.

## How to use these six checkpoints

- **Do one checkpoint at a time**: close the book and answer first, then expand the reference points; do not nod along while reading the answers.
- **Run the task**: every checkpoint has a runnable task; its output is more reliable evidence than "I understood it."
- **Space your review**: after Checkpoint 3, revisit Checkpoint 1; after Checkpoint 6, revisit Checkpoints 3 and 5.
- **If you do not pass, go back**: if you miss 2 or more questions, return to the matching chapter's "Common Mistakes" and exercises; do not just keep piling up progress.

Checkpoints are a self-check tool, not a score ranking. The real goal is that, some time later, you can still explain the causal chain clearly.

## My six-checkpoint score

<div class="checkpoint-dashboard" id="checkpointDashboard">
<p style="margin:0 0 10px">Each checkpoint is scored 0–5; scores are stored only in your local browser and are never uploaded. We recommend reaching a total of 24/30 before starting the Chapter 38 domain assistant capstone; the Chapter 48 engineering delivery capstone also requires completing the systems track.</p>
<div style="display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:10px;margin:12px 0">
  <label>Checkpoint 1: Basics <input type="number" min="0" max="5" id="gateScore1" data-gate="1" style="width:64px;margin-left:6px"></label>
  <label>Checkpoint 2: Language models <input type="number" min="0" max="5" id="gateScore2" data-gate="2" style="width:64px;margin-left:6px"></label>
  <label>Checkpoint 3: Transformers <input type="number" min="0" max="5" id="gateScore3" data-gate="3" style="width:64px;margin-left:6px"></label>
  <label>Checkpoint 4: Training and alignment <input type="number" min="0" max="5" id="gateScore4" data-gate="4" style="width:64px;margin-left:6px"></label>
  <label>Checkpoint 5: Inference and applications <input type="number" min="0" max="5" id="gateScore5" data-gate="5" style="width:64px;margin-left:6px"></label>
  <label>Checkpoint 6: Systems engineering <input type="number" min="0" max="5" id="gateScore6" data-gate="6" style="width:64px;margin-left:6px"></label>
</div>
<button type="button" id="saveCheckpointScores" style="padding:6px 12px;border-radius:8px;border:1px solid #8B5CF6;background:#EDE9FE;color:#4F46E5;cursor:pointer">Save scores locally</button>
<span id="checkpointTotal" style="margin-left:12px;font-weight:700">Total 0 / 30</span>
<p id="checkpointAdvice" class="tut-note" style="margin-top:10px"></p>
</div>
<script>
(function () {
  var key = 'miniLLM-v2-gates';
  var inputs = Array.prototype.slice.call(document.querySelectorAll('#checkpointDashboard input[data-gate]'));
  var totalEl = document.getElementById('checkpointTotal');
  var adviceEl = document.getElementById('checkpointAdvice');
  function values() {
    return inputs.map(function (input) { return Math.max(0, Math.min(5, Number(input.value) || 0)); });
  }
  function render() {
    var vals = values();
    var total = vals.reduce(function (a, b) { return a + b; }, 0);
    totalEl.textContent = 'Total ' + total + ' / 30';
    var weak = [];
    vals.forEach(function (v, i) { if (v < 4) weak.push(i + 1); });
    adviceEl.textContent = weak.length
      ? 'Review the chapters for Checkpoints ' + weak.join(', ') + ', then continue to the Chapter 38 capstone.'
      : 'All six checkpoints are at 4 or above; you can move on to the Chapter 38 capstone. Chapter 48 also requires the systems track.';
  }
  try {
    var saved = JSON.parse(localStorage.getItem(key) || '[]');
    inputs.forEach(function (input, i) { if (saved[i] != null) input.value = saved[i]; });
  } catch (e) {}
  inputs.forEach(function (input) { input.addEventListener('input', render); });
  document.getElementById('saveCheckpointScores').addEventListener('click', function () {
    try { localStorage.setItem(key, JSON.stringify(values())); } catch (e) {}
    render();
  });
  render();
})();
</script>
