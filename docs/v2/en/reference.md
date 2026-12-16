> A quick reference does not replace the chapters. It only helps you find things; every conclusion must be verified against the matching chapter and lab.

## 1. Glossary

| Term | English term | One-sentence explanation | Chapter |
|---|---|---|---|
| Token | token | The smallest unit the model reads and writes; it may be a character, a word, or a subword | [Chapter 19](../site/en/ch16.html#ch16) |
| Tokenizer | tokenizer | Splits text into tokens and maps tokens to integer ids | [Chapter 19](../site/en/ch16.html#ch16) |
| Embedding | embedding | A vector representation obtained by looking up a token id in a table | [Chapter 14](../site/en/ch12.html#ch12) |
| Logits | logits | Unnormalized scores output by the model's last layer | [Chapter 22](../site/en/ch18.html#ch18) |
| Softmax | softmax | Turns logits into a probability distribution that sums to 1 | [Chapter 6](../site/en/ch5.html#ch5) |
| Cross-entropy | cross-entropy | The negative log probability of the target token; the main loss for language models | [Chapter 6](../site/en/ch5.html#ch5) |
| Perplexity | perplexity | exp(average cross-entropy); depends on the vocabulary, so it cannot be compared across vocabularies | [Chapter 13](../site/en/ch11.html#ch11) |
| Attention | attention | Uses Q/K/V to weight and aggregate context across all positions | [Chapter 17](../site/en/ch14.html#ch14) |
| Causal mask | causal mask | During generation, prevents position i from seeing future positions j>i | [Chapter 17](../site/en/ch14.html#ch14) |
| KV Cache | KV cache | Caches past K/V so the prefix is not recomputed when generating a new token | [Chapter 26](../site/en/ch21.html#ch21) |
| Pretraining | pretrain | Next-token prediction on massive amounts of text | [Chapter 22](../site/en/ch18.html#ch18) |
| Supervised fine-tuning | SFT | Trains on instruction–answer pairs, computing loss only on the assistant segment | [Chapter 24](../site/en/ch19.html#ch19) |
| Preference pair | preference pair | For the same prompt, the chosen and rejected responses | [Chapter 25](../site/en/ch20.html#ch20) |
| DPO | direct preference optimization | Builds a margin and loss directly from preference pairs, with no reward model | [Chapter 25](../site/en/ch20.html#ch20) |
| RLHF | RLHF | Preference alignment via a reward model plus PPO | [Chapter 25](../site/en/ch20.html#ch20) |
| LoRA | low-rank adaptation | Freezes W and trains only low-rank matrices A and B | [Chapter 32](../site/en/ch27.html#ch27) |
| Quantization | quantization | Represents weights or activations with lower bit width to save GPU memory and bandwidth | [Chapter 36](../site/en/ch31.html#ch31) |
| MoE | mixture of experts | Each token activates only some experts, so total parameters are large but active parameters are few | [Chapter 28](../site/en/ch23.html#ch23) |
| Distillation | distillation | Teaches a small model with a large model's soft labels or outputs | [Chapter 28](../site/en/ch23.html#ch23) |
| RAG | retrieval-augmented generation | Retrieves evidence first, then lets the model generate with that evidence | [Chapter 33](../site/en/ch28.html#ch28) |
| Chunking | chunking | Splits documents into the smallest retrievable passages | [Chapter 33](../site/en/ch28.html#ch28) |
| Rerank | rerank | Uses a more expensive model to reorder the recall candidates | [Chapter 33](../site/en/ch28.html#ch28) |
| Agent | agent | A controlled loop of observe → decide → tool → observe again | [Chapter 34](../site/en/ch29.html#ch29) |
| Tool schema | tool schema | The type, enum, and required-field contract for tool parameters | [Chapter 34](../site/en/ch29.html#ch29) |
| Guardrail | guardrail | A three-layer safety defense for input, execution, and output | [Chapter 35](../site/en/ch30.html#ch30) |
| Checkpoint | checkpoint | Parameters + optimizer state + RNG + data position | [Chapter 44](../site/en/ch39.html#ch39) |
| memmap | memory-mapped file | Binary token files + an index, reading samples on demand | [Chapter 42](../site/en/ch37.html#ch37) |
| Benchmark | benchmark | Public leaderboards; good for coarse screening, not the same as usability | [Chapter 31](../site/en/ch26.html#ch26) |
| Data contamination | contamination | Test questions or answers appear in the training corpus, inflating scores | [Chapter 31](../site/en/ch26.html#ch26) |
| Deduplication | deduplication | Removes exact or near-duplicate samples to avoid distribution shift and validation leakage | [Chapter 21](../site/en/ch17b.html#ch17b) |
| Data mixture | mixture | Sampling weights for each source, determining which capabilities the model leans toward | [Chapter 21](../site/en/ch17b.html#ch17b) |
| Scaling law | scaling law | The empirical ratio of parameters to tokens under a fixed compute budget | [Chapter 23](../site/en/ch18b.html#ch18b) |

## 2. Formula reference

| Topic | Formula | Notes | Chapter |
|---|---|---|---|
| Linear layer | y = Wx + b | Parameter count d_in × d_out + d_out | [Chapter 4](../site/en/ch3.html#ch3) |
| Cosine similarity | cos(a,b) = a·b / (‖a‖‖b‖) | Looks only at direction, not magnitude | [Chapter 3](../site/en/ch2.html#ch2) |
| Softmax | softmax(z_i) = e^{z_i} / Σ_j e^{z_j} | The numerical implementation subtracts the maximum first to prevent overflow | [Chapter 6](../site/en/ch5.html#ch5) |
| Cross-entropy | L = −Σ_i y_i log p_i | Reduces to −log p_target for one-hot labels | [Chapter 6](../site/en/ch5.html#ch5) |
| Perplexity | PPL = exp(L) | L is the average cross-entropy; vocabularies must match when comparing | [Chapter 13](../site/en/ch11.html#ch11) |
| Scaled dot-product attention | softmax(QKᵀ / √d_k) V | Softmax saturates when the dot product is too large | [Chapter 17](../site/en/ch14.html#ch14) |
| Multi-head attention | Concat(head_1…head_h) W_O | Each head projects Q/K/V independently, then concatenates | [Chapter 18](../site/en/ch15.html#ch15) |
| LoRA parameter count | r(d_in + d_out) | When d_in = d_out = d, this is 2rd; scale α/r | [Chapter 32](../site/en/ch27.html#ch27) |
| DPO margin | β[(log π_c − log π_r) − (log π_ref,c − log π_ref,r)] | chosen minus rejected, then aligned against the reference model | [Chapter 25](../site/en/ch20.html#ch20) |
| DPO loss | −log σ(margin) | The larger the margin, the smaller the loss | [Chapter 25](../site/en/ch20.html#ch20) |
| KV cache size | 2 × L × H_kv × d_head × T × B × bytes | One copy each for K and V; GQA uses H_kv rather than the total head count | [Chapter 26](../site/en/ch21.html#ch21) |
| 7B full SFT GPU memory | weights 14 + gradients 14 + Adam m/v 28+28 = 84GB | BF16 weights/gradients, FP32 optimizer states; activations not counted | [Chapter 32](../site/en/ch27.html#ch27) |
| Rough training compute estimate | C ≈ 6ND; D ≈ 20N ⇒ N ≈ sqrt(C/120) | Order-of-magnitude estimate for a dense Transformer; does not replace ablation experiments | [Chapter 23](../site/en/ch18b.html#ch18b) |

## 3. Command reference

| Purpose | Command | Notes |
|---|---|---|
| Run the minimal pipeline | `uv run python quickstart.py` | No real data; complete one training + generation run first |
| Environment checkup | `uv run MiniLLM-Lab doctor` | Python, PyTorch, GPU, and GPU memory budget |
| Data readiness | `uv run MiniLLM-Lab ready --stage pretrain` | Checks pretraining data and the tokenizer |
| Prepare data | `uv run MiniLLM-Lab prepare` | Normalize, split into sequences, write to disk, and create the train/validation split |
| Pretraining | `uv run MiniLLM-Lab train pretrain` | Next-token prediction |
| Supervised fine-tuning | `uv run MiniLLM-Lab train sft` | Computes loss only on the assistant segment |
| Preference alignment | `uv run MiniLLM-Lab train dpo` | Builds the margin from preference pairs |
| Evaluation | `uv run MiniLLM-Lab evaluate sft --output-dir runs/evaluation` | Loss, perplexity, and preference accuracy |
| Generation | `uv run MiniLLM-Lab generate --prompt "Hello" --max-tokens 64` | Command-line sampling |
| Start the service | `uv run MiniLLM-Lab serve` | HTTP / Chat Completions |
| Resource benchmark | `uv run MiniLLM-Lab benchmark --profile minimal --steps 5` | Reproducible GPU memory/speed baseline |
| Rough scaling estimate | `uv run python experiments/04_scaling_laws.py` | Estimates parameter count and token budget from compute |
| Console | `uv run MiniLLM-Lab console` | Local training management UI |
| Single lab | `uv run python labs/14_transformer.py` | Replace the number with the matching lab; see the exercise index for all commands |
| Full quality gate | `scripts\check.bat` (Windows), `scripts/linux/check.sh` (Linux), or `scripts/macos/check.sh` (macOS) | Links, commands, figures, tests, and builds |

## 4. Troubleshooting index

| Symptom | Check first | Action | Chapter |
|---|---|---|---|
| loss is NaN / Inf | Numerical stability | Lower the learning rate, check mixed precision and gradient clipping, and find the first bad batch | [Chapter 22](../site/en/ch18.html#ch18) |
| loss does not decrease at all | Data and labels | Check whether tokens[:-1] / tokens[1:] are misaligned, whether labels are all -100, and whether the learning rate is reasonable | [Chapter 22](../site/en/ch18.html#ch18) |
| GPU memory OOM | Capacity and lifecycle | First lower micro-batch / seq_len, then consider gradient accumulation, gradient checkpointing, and activation recomputation | [Chapter 27](../site/en/ch22.html#ch22) |
| Generation is very slow | KV cache and batching | Check whether the prefix is recomputed every step, whether the KV cache is enabled, and whether batches are idling | [Chapter 26](../site/en/ch21.html#ch21) |
| Answers get worse after training | Template consistency | Check whether training and inference reuse the same chat template and whether special tokens match | [Chapter 24](../site/en/ch19.html#ch19) |
| loss does not match after resume | Checkpoint five-piece state | Check whether the fingerprint, RNG, optimizer state, and data position are restored together | [Chapter 44](../site/en/ch39.html#ch39) |
| RAG answers off-topic | Retrieval chain | Walk through chunking → recall → rerank → context assembly, checking candidates and citations at each layer | [Chapter 33](../site/en/ch28.html#ch28) |
| Agent does not stop | Termination conditions | Check whether max_steps, duplicate detection, and timeout are all checked on every round | [Chapter 34](../site/en/ch29.html#ch29) |
| Output contains PII / leaks | Output guardrail | Check whether sensitive-information scanning, citation validation, and refusal are enabled | [Chapter 35](../site/en/ch30.html#ch30) |
| Evaluation scores are untrustworthy | Methodology and contamination | Check whether the denominator counts valid tokens, whether the test set entered training, and whether the sample size is large enough | [Chapter 31](../site/en/ch26.html#ch26) |
| 429 / 500 | Admission and contract | Concurrency limits, request validation, health checks, and error codes | [Chapter 46](../site/en/ch41.html#ch41) |
| Curves are not comparable after changing data | Data fingerprint | Check whether the meta / split / tokenizer fingerprints changed | [Chapter 42](../site/en/ch37.html#ch37) |
| Capabilities become lopsided after changing the data mixture | Data engineering | Check each source's token count, sampling weight, and deduplication rate | [Chapter 21](../site/en/ch17b.html#ch17b) |
| Environment will not run | Hardware and profile | Run doctor first, then choose a runtime profile based on GPU memory | [Chapter 1](../site/en/ch0.html#ch0) |
