> 🌐 Language / 语言: [简体中文](reference.md) · **English**

> A quick reference does not replace the chapters. It only helps you find things; every conclusion must be verified against the matching chapter and lab.

## 1. Glossary

- Full 151-term bilingual glossary (definition, role, common pitfall, related terms, and chapter links): [site glossary](site/en/glossary.html); repository source: [GLOSSARY.en.md](https://github.com/xwroks/MiniLLM-Lab/blob/main/docs/v1/GLOSSARY.en.md).
- The tutorial body, figures, and terminology cards use canonical English main terms, such as `Token`, `Loss`, `Cross-Entropy`, `Transformer`, `MoE`, `LoRA` / `QLoRA`, `Quantization`, `RAG`, and `Agent`.
- In the Chinese edition, chapter and section titles are Chinese-first (bilingual titles are allowed when useful) and avoid bare noun-only headings, so beginners can understand the topic at a glance.
- Eight groups: Foundations & Neural Networks, Token & Sequence Models, Transformer & Attention, Training & Alignment, MoE, LoRA / QLoRA & Compression, Inference & Deployment, Data, Evaluation & Engineering, RAG, Agent & Safety.

## 2. Formula reference

| Topic | Formula | Notes | Chapter |
|---|---|---|---|
| Linear layer | y = Wx + b | Parameter count d_in × d_out + d_out | [Chapter 4](site/en/ch3.html#ch3) |
| Cosine Similarity | cos(a,b) = a·b / (‖a‖‖b‖) | Looks only at direction, not magnitude | [Chapter 3](site/en/ch2.html#ch2) |
| Softmax | softmax(z_i) = e^{z_i} / Σ_j e^{z_j} | The numerical implementation subtracts the maximum first to prevent overflow | [Chapter 6](site/en/ch5.html#ch5) |
| Cross-Entropy | L = −Σ_i y_i log p_i | Reduces to −log p_target for one-hot labels | [Chapter 6](site/en/ch5.html#ch5) |
| Perplexity | PPL = exp(L) | L is the average Cross-Entropy; Vocabularies must match when comparing | [Chapter 13](site/en/ch11.html#ch11) |
| Scaled dot-product Attention | softmax(QKᵀ / √d_k) V | Softmax saturates when the dot product is too large | [Chapter 17](site/en/ch14.html#ch14) |
| Multi-Head Attention | Concat(head_1…head_h) W_O | Each head projects Q/K/V independently, then concatenates | [Chapter 18](site/en/ch15.html#ch15) |
| LoRA parameter count | r(d_in + d_out) | When d_in = d_out = d, this is 2rd; scale α/r | [Chapter 32](site/en/ch27.html#ch27) |
| DPO margin | β[(log π_c − log π_r) − (log π_ref,c − log π_ref,r)] | chosen minus rejected, then compared with the reference model | [Chapter 25](site/en/ch20.html#ch20) |
| DPO Loss | −log σ(margin) | The larger the margin, the smaller the Loss | [Chapter 25](site/en/ch20.html#ch20) |
| KV Cache size | 2 × L × H_kv × d_head × T × B × bytes | One copy each for K and V; GQA uses H_kv rather than the total head count | [Chapter 26](site/en/ch21.html#ch21) |
| 7B full SFT GPU memory | weights 14 + gradients 14 + Adam m/v 28+28 = 84GB | BF16 weights/gradients, FP32 optimizer states; activations not counted | [Chapter 32](site/en/ch27.html#ch27) |
| Rough training compute estimate | C ≈ 6ND; D ≈ 20N ⇒ N ≈ sqrt(C/120) | Order-of-magnitude estimate for a dense Transformer; does not replace ablation experiments | [Chapter 23](site/en/ch18b.html#ch18b) |

## 3. Command reference

| Purpose | Command | Notes |
|---|---|---|
| Run the minimal pipeline | `uv run python quickstart.py` | No real data; complete one training + generation run first |
| Environment checkup | `uv run MiniLLM-Lab doctor` | Python, PyTorch, GPU, and GPU memory budget |
| Data readiness | `uv run MiniLLM-Lab ready --stage pretrain` | Checks Pretraining data and the Tokenizer |
| Prepare data | `uv run MiniLLM-Lab prepare` | Normalize, split into sequences, write to disk, and create the train/validation split |
| Pretraining | `uv run MiniLLM-Lab train pretrain` | Next-Token prediction |
| SFT | `uv run MiniLLM-Lab train sft` | Computes Loss only on the assistant segment |
| DPO | `uv run MiniLLM-Lab train dpo` | Builds the margin from Preference Pairs |
| Evaluation | `uv run MiniLLM-Lab evaluate sft --output-dir runs/evaluation` | Loss, Perplexity, and preference accuracy |
| Generation | `uv run MiniLLM-Lab generate --prompt "Hello" --max-tokens 64` | Command-line sampling |
| Start the service | `uv run MiniLLM-Lab serve` | HTTP / Chat Completions |
| Resource benchmark | `uv run MiniLLM-Lab benchmark --profile minimal --steps 5` | Reproducible GPU memory/speed baseline |
| Rough scaling estimate | `uv run python experiments/04_scaling_laws.py` | Estimates parameter count and Token budget from compute |
| Console | `uv run MiniLLM-Lab console` | Local training management UI |
| Single lab | `uv run python labs/14_transformer.py` | Replace the number with the matching lab; see the exercise index for all commands |
| Full quality gate | `scripts\check.bat` (Windows), `scripts/linux/check.sh` (Linux), or `scripts/macos/check.sh` (macOS) | Links, commands, figures, tests, and builds |

## 4. Troubleshooting index

| Symptom | Check first | Action | Chapter |
|---|---|---|---|
| Loss is NaN / Inf | Numerical stability | Lower the Learning Rate, check Mixed Precision and Gradient Clipping, and find the first bad batch | [Chapter 22](site/en/ch18.html#ch18) |
| Loss does not decrease at all | Data and labels | Check whether tokens[:-1] / tokens[1:] are misaligned, whether labels are all -100, and whether the Learning Rate is reasonable | [Chapter 22](site/en/ch18.html#ch18) |
| GPU memory OOM | Capacity and lifecycle | First lower micro-batch / seq_len, then consider Gradient Accumulation, Gradient Checkpointing, and activation recomputation | [Chapter 27](site/en/ch22.html#ch22) |
| Generation is very slow | KV Cache and batching | Check whether the prefix is recomputed every step, whether KV Cache is enabled, and whether batches are idling | [Chapter 26](site/en/ch21.html#ch21) |
| Answers get worse after training | Chat Template consistency | Check whether training and Inference reuse the same Chat Template and whether Special Tokens match | [Chapter 24](site/en/ch19.html#ch19) |
| Loss does not match after resume | Checkpoint five-piece state | Check whether the fingerprint, RNG, optimizer state, and data position are restored together | [Chapter 44](site/en/ch39.html#ch39) |
| RAG answers off-topic | Retrieval chain | Walk through Chunking → Retrieval → Rerank → context assembly, checking candidates and Citations at each layer | [Chapter 33](site/en/ch28.html#ch28) |
| Agent does not stop | Termination conditions | Check whether max_steps, duplicate detection, and timeout are all checked on every round | [Chapter 34](site/en/ch29.html#ch29) |
| Output contains PII / leaks | Output Guardrail | Check whether sensitive-information scanning, Citation validation, and refusal are enabled | [Chapter 35](site/en/ch30.html#ch30) |
| Evaluation scores are untrustworthy | Methodology and Data Contamination | Check whether the denominator counts valid Tokens, whether the test set entered training, and whether the sample size is large enough | [Chapter 31](site/en/ch26.html#ch26) |
| 429 / 500 | Admission and contract | Concurrency limits, request validation, Health Checks, and error codes | [Chapter 46](site/en/ch41.html#ch41) |
| Curves are not comparable after changing data | Data fingerprint | Check whether the meta / split / Tokenizer fingerprints changed | [Chapter 42](site/en/ch37.html#ch37) |
| Capabilities become lopsided after changing the Data Mixture | Data engineering | Check each source's Token count, sampling weight, and Deduplication rate | [Chapter 21](site/en/ch17b.html#ch17b) |
| Environment will not run | Hardware and profile | Run doctor first, then choose a runtime profile based on GPU memory | [Chapter 1](site/en/ch0.html#ch0) |