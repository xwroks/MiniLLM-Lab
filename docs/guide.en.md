# MiniLLM-Lab Study Guide

> 🌐 Language / 语言: [简体中文](guide.md) · **English**

This is a teaching project for learning large language models (LLMs) from scratch.
No deep learning background is required: follow this guide step by step, and you will understand how large language models are trained.

---

## 🚀 Quick Start

### Step 0: Set up the environment (5 minutes)

**Windows:**

```bat
.\setup.bat -WithData
```

**Linux:**

```bash
./setup-linux.sh --with-data
```

**macOS (Apple Silicon):**

```bash
./setup-macos.sh --with-data
```

Before starting training, run `uv run MiniLLM-Lab ready --stage pretrain`. For complete platform parameters, see `docs/deployment.en.md`.

This script automatically:
- Checks the Python version
- Installs dependencies
- Checks the GPU
- Prints the VRAM budget

### Step 1: Quick start (5 minutes)

```text
uv run python quickstart.py
```

You can also start the local web console to run environment checks, data preparation, training, evaluation, and monitoring visually:

```text
uv run MiniLLM-Lab console
```

For detailed operation, see [training-console.en.md](training-console.en.md).

In 5 minutes you will:
- Create a small model
- Train for 200 steps
- See the model generate a sentence

🎉 Congratulations! You have run through the whole pipeline!

---

## 📚 Learning Path

### Stage 1: Understand the concepts (1-2 days)

In this stage you do not train a model; you only run a few small experiments to understand the core concepts of large language models.

| Experiment | What you will learn | Run command |
|---|---|---|
| Lab 01 | Vectors and similarity | `uv run python labs/01_vector.py` |
| Lab 02 | Matrices and linear transformations | `uv run python labs/02_matrix.py` |
| Lab 03 | Gradients and gradient descent | `uv run python labs/03_gradient.py` |
| Lab 22 | Optimizer comparison (SGD/Momentum/Adam) | `uv run python labs/22_optimizers.py` |
| Lab 04 | Probability and cross-entropy | `uv run python labs/04_probability.py` |
| Lab 18 | Softmax and sampling | `uv run python labs/18_softmax.py` |
| Lab 05 | A single neuron | `uv run python labs/05_neuron.py` |
| Lab 06 | Activation functions | `uv run python labs/06_activation.py` |
| Lab 07 | Loss functions | `uv run python labs/07_loss_function.py` |
| Lab 08 | Backpropagation | `uv run python labs/08_backprop.py` |
| Lab 09 | Training a full neural network | `uv run python labs/09_neural_network.py` |
| Lab 10 | N-gram language model | `uv run python labs/10_ngram.py` |
| Lab 11 | Word vectors (Embedding) | `uv run python labs/11_word_embedding.py` |
| Lab 17 | Feed-forward network language model (N-gram → RNN transition) | `uv run python labs/17_ffnn_lm.py` |
| Lab 12 | RNN and LSTM | `uv run python labs/12_rnn_lstm.py` |
| Lab 13 | Attention mechanism | `uv run python labs/13_attention.py` |
| Lab 19 | Multi-head attention | `uv run python labs/19_multihead_attention.py` |
| Lab 14 | Transformer dissection | `uv run python labs/14_transformer.py` |
| Lab 20 | Residual connections and LayerNorm | `uv run python labs/20_residual_layernorm.py` |
| Lab 15 | Tokenizer and vocabulary | `uv run python labs/15_tokenizer.py` |
| Lab 16 | Encoder and decoder | `uv run python labs/16_encoder_decoder.py` |
| Lab 21 | Sparse attention and KV Cache | `uv run python labs/21_sparse_attention.py` |
| Lab 23 | Evaluation and metrics | `uv run python labs/23_evaluation.py` |
| Lab 24 | LoRA low-rank fine-tuning | `uv run python labs/24_lora.py` |
| Lab 25 | RAG and retrieval | `uv run python labs/25_rag.py` |
| Lab 26 | Agents and tool calling | `uv run python labs/26_tool_agent.py` |
| Lab 27 | Safety and guardrails | `uv run python labs/27_guardrails.py` |
| Lab 28 | Quantization and low-bit inference | `uv run python labs/28_quantization.py` |
| Lab 29 | Long context and positional encoding | `uv run python labs/29_long_context.py` |
| Lab 30 | Capstone domain assistant | `uv run python labs/30_capstone.py` |
| Comparison experiment 01 | With Attention vs. without Attention | `uv run python experiments/01_with_vs_without_attention.py` |
| Comparison experiment 02 | Performance optimization switches | `uv run python experiments/02_performance_optimization.py` |
| Comparison experiment 03 | MoE and model distillation | `uv run python experiments/03_moe_distillation.py` |
| Comparison experiment 04 | Rough scaling-law calculation | `uv run python experiments/04_scaling_laws.py` |
| Comparison experiment 05 | Minimal data-quality experiment | `uv run python experiments/05_data_quality.py` |

> The 3 elective CPU toys (distributed / multimodal / reasoning) are covered in V1's
> [Elective Topics](v1/site/en/advanced.html).

> Chapter exercises, reference answers, and the "change one thing" tasks for the 40 labs:
> [docs/exercises.md](exercises.md).

**What you should be able to do by now:**
- Explain the mathematical foundations: vectors, matrices, gradients, and probability
- Explain neurons, activation functions, loss functions, and backpropagation
- Explain what tokens and embeddings are
- Explain the history and limitations of N-grams and RNN/LSTM
- Explain the attention mechanism and the Transformer architecture
- Explain the difference between encoders and decoders
- Describe what mixed precision, Flash/SDPA attention, gradient checkpointing, and KV Cache each save in memory and how much faster they are
- Understand the basic ideas of MoE and model distillation

---

### Stage 2: Run the full pipeline (2-3 days)

In this stage you will train a small model on real data and understand the complete training pipeline.

| Step | Content | Run command |
|---|---|---|
| 1 | Data preprocessing | `uv run MiniLLM-Lab prepare --stages pretrain,sft,dpo` |
| 2 | Pretraining | `uv run python -m pipeline.train.pretrain` |
| 3 | Supervised fine-tuning (SFT) | `uv run python -m pipeline.train.sft` |
| 4 | Preference alignment (DPO) | `uv run python -m pipeline.train.dpo` |
| 5 | Start the inference service | `uv run MiniLLM-Lab serve` |

> **Inference service tip**: on startup it **automatically** loads the latest checkpoint in the
> `dpo_best → sft_best → pretrain_best` order, or you can specify one manually with `--checkpoint <path>`. The service port is 8998, and the API is OpenAI-compatible.
> After startup, open `http://127.0.0.1:8998/` in a browser to use the built-in lightweight chat UI (session history and management, token usage, streaming, theme switch, and sampling settings).
> Inference also uses the same chat template encoding to keep the input format consistent with training, so the model "understands" it.

**What you should be able to do by now:**
- Understand what pretraining does
- Understand what SFT does
- Understand what DPO does
- Explain the differences among the three
- Start the trained model as an API service

#### Engineering details you will observe during training

These are standard industry practices for training large models, and all are implemented in the code:

| Mechanism | What it does | Where |
|---|---|---|
| **Hardware adaptation** | Probes the GPU at startup and chooses device/precision/batch/checkpointing automatically | `core/hardware.py`, `build_stage_plan()` in `llm_lab/training/engine.py` |
| **Mixed-precision AMP** | bf16/fp16 forward pass usually cuts activation memory significantly; whether it speeds things up depends on the GPU and tensor shapes | `autocast_context()` in `core/hardware.py` + `llm_lab/training/trainer.py` |
| **SDPA/Flash attention** | Does not materialize the seq×seq score matrix, so long sequences are faster and use less memory | `flash_self_attention()` in `llm_lab/model/architecture.py` |
| **Zero-copy GQA** | Fewer KV heads are passed straight to the operator without physically copying K/V | `llm_lab/model/architecture.py` (`enable_gqa`/expand fallback) |
| **Gradient accumulation** | Accumulates several small micro-batches to approximate an equivalent large batch (matches a true large batch when each micro-batch has a similar number of effective tokens) | `llm_lab/training/trainer.py`, `compute_accumulation_steps()` |
| **Gradient checkpointing** | Saves no full activations and recomputes them in the backward pass, trading time for memory | `gradient_checkpointing_enable()` in `llm_lab/model/architecture.py` |
| **Measured batch calibration** | Probes the safest batch step by step with real GPU forward+backward passes | `calibrate_micro_batch()` in `core/hardware.py` |
| **Inference KV Cache** | Reuses past K/V during generation, several times faster on long texts | `llm_lab/inference/generation.py` (`use_cache=True`) |
| **Warmup** | Starts with a small learning rate and ramps it up to avoid unstable early gradients | `get_lr()` in `llm_lab/training/engine.py` (callers pass a 1-based start index) |
| **Cosine decay** | Smoothly lowers the learning rate over training for steadier convergence late on | `get_lr()` in `llm_lab/training/engine.py` |
| **Gradient clipping** | Caps gradient magnitude to prevent exploding gradients | `llm_lab/training/trainer.py` (`grad_clip=1.0`) |
| **End-of-stage checkpoint** | Saves the final weights at stage end as `*_best.pth` | `llm_lab/training/runner.py`, `CheckpointManager` |
| **SFT loss mask** | SFT computes loss only on assistant replies, not on questions | `preprocess_sft()` in `llm_lab/data/prepare.py` |
| **DPO reference cache** | Scores with the frozen reference model on the first run, then keeps only the policy resident | `llm_lab/training/reference_cache.py`, `strategies.py` |
| **Automatic OOM degradation** | Retries from the latest recovery point and shrinks the physical compute chunk step by step while keeping the logical batch unchanged | `llm_lab/training/trainer.py` |
| **Sample records** | The teaching loop generates text every few steps and stores it in `runs/.../samples.txt`; the unified training entry point saves metrics and summaries | `train_loop()` in `llm_lab/training/engine.py` |

---

### Stage 3: Run your own experiments (ongoing)

In this stage you can change the config and run experiments to deepen your understanding.

#### Common experiments

1. **Change the learning rate**: change lr from 5e-4 to 1e-3 and watch how the loss curve changes
2. **Change the model size**: switch `size_preset` from `small` to `tiny` and see how much faster training gets
3. **Change the dataset size**: switch `dataset_size` from `miniature` to `standard` and see how much the results differ
4. **Change the batch size**: set `micro_batch_size` manually and watch how VRAM usage changes
5. **Toggle performance optimizations (recommended)**:
   - change `precision` from `auto` to `fp32` and compare memory and speed (noticeably slower and uses more memory)
   - change `gradient_checkpointing` from `auto` to `true`/`false` and compare time and memory
   - run `experiments/02_performance_optimization.py` directly to see the gains of all four optimizations at once

#### How do I change the config?

Open `user_config.yaml` and edit the corresponding parameters. All hardware-related options default to `auto`/`null`:
- `vram_limit_gb: null` uses 0.92× your card's physical VRAM automatically; set a number to cap usage
- `precision / gradient_checkpointing / device` can all be set to `auto` to let the program decide
- `target_effective_batch_size` is the equivalent large batch you want; the program fills it automatically with "micro_batch × accumulation steps" (rounded up, so the actual value may slightly exceed the target, and the run plan prints the true effective batch)
- each stage can also set `micro_batch_size` and `gradient_accumulation_steps` separately (leave empty for automatic)

---

### Stage 4: Understand the engineering implementation (1-2 days)

Chapters 39–48 are a second track that runs **in parallel** with the concept main line: starting from requirements and boundaries, they turn the attention, training, and evaluation you learned earlier into a runnable training platform. It is an engineering-implementation course whose only starting prerequisites are chapters 2 and 22; the second half rises in difficulty to the delivery capstone in chapter 48, and references chapters 26 and 30 as needed along the way. If you want to build engineering background first, start with those chapters.

| Experiment | What you will learn | Run command |
|---|---|---|
| Lab 31 | Requirements and boundaries | `uv run python labs/31_requirements.py` |
| Lab 32 | Architecture and layering | `uv run python labs/32_architecture.py` |
| Lab 33 | Minimal runnable system | `uv run python labs/33_minimal_runnable.py` |
| Lab 34 | Data pipeline | `uv run python labs/34_data_pipeline.py` |
| Lab 35 | Training core | `uv run python labs/35_training_core.py` |
| Lab 36 | Resumable training | `uv run python labs/36_recovery.py` |
| Lab 37 | Evaluation | `uv run python labs/37_evaluation.py` |
| Lab 38 | Serving layer | `uv run python labs/38_serving.py` |
| Lab 39 | Control plane | `uv run python labs/39_control_plane.py` |
| Lab 40 | Testing, gates, and release | `uv run python labs/40_release.py` |

**What you should be able to do by now:**
- Turn "stable, fast, easy to use" into acceptance criteria others can reproduce
- Read a layered architecture and explain why each layer exists
- Explain what problems the training core, checkpoint recovery, serving layer, and control plane each solve
- Design a three-layer test strategy and turn results into gates through exit codes

---

## 🎯 Learning Objectives

After completing this project, you should be able to:

1. **Explain how large language models work**
   - Token, Embedding, Attention, Transformer
   - Differences between pretraining, SFT, and DPO

2. **Train your own small model**
   - Run data preprocessing
   - Run pretraining
   - Run SFT
   - Start the inference service

3. **Run experiments and tune parameters**
   - Change the learning rate, batch size, and model size
   - Observe loss curves
   - Compare the effects of different configurations

---

## 📁 Project Structure

```
MiniLLM-Lab/
├── quickstart.py          # 5-minute quick start
├── check_env.py           # environment checkup (compatibility entry; delegates to MiniLLM-Lab doctor)
├── user_config.yaml       # user config (edit here)
├── setup.bat / setup-linux.sh / setup-macos.sh   # independent deployment entries for the three platforms
│
├── llm_lab/               # engineering package (unified CLI + training console)
│   ├── cli.py             #   unified CLI: doctor/prepare/ready/train/evaluate/...
│   ├── config/            #   typed config
│   ├── training/          #   resumable trainer, versioned checkpoints, teaching train_loop
│   ├── data/              #   memmap datasets, length-bucketed sampling
│   ├── inference/         #   unified generation engine (KV-cache streaming generation)
│   ├── evaluation/        #   evaluators and benchmarks
│   ├── readiness/         #   doctor environment diagnostics + ready training-readiness gate
│   ├── runtime/           #   resource profiles (minimal/balanced/throughput)
│   ├── console/           #   local training console (Web UI)
│   └── api/               #   OpenAI-compatible inference API
│
├── core/                   # foundation: config and hardware adaptation (core ← llm_lab ← pipeline)
│   ├── config_schema.py    #   single source of truth for typed config
│   ├── config_loader.py    #   config file loading
│   ├── config.py           #   config reading + VRAM budget estimation
│   ├── output.py           #   unified console output handling
│   └── hardware.py         #   GPU probing, AMP/precision, measured batch calibration
│
├── labs/                   # 40 concept experiments (01–40)
│
├── experiments/            # comparison experiments
│   ├── 01_with_vs_without_attention.py
│   ├── 02_performance_optimization.py
│   ├── 03_moe_distillation.py
│   ├── 04_scaling_laws.py
│   ├── 05_data_quality.py
│   └── electives/          # 3 elective CPU toys (06–08)
│
├── pipeline/               # script layer: only "parse arguments + call", no training logic
│   └── train/
│       ├── pretrain.py     # pretraining entry (python -m pipeline.train.pretrain)
│       ├── sft.py          # supervised fine-tuning entry
│       └── dpo.py          # preference alignment entry
│
├── console/                # frontend console source (React + Vite + Vitest)
│
├── tests/                  # full test suite (900+ cases)
├── scripts/                # independent scripts for three platforms (windows/, linux/, macos/ + entry files)
│
├── runs/                   # experiment records (generated automatically)
├── data/                   # training data
├── checkpoints/            # model weights
│
└── docs/
    ├── guide.md            # this file
    ├── exercises.md        # consolidated chapter-exercise review
    ├── faq.md              # FAQ
    ├── architecture.md     # architecture notes
    ├── deployment.md       # cross-platform deployment
    ├── training-console.md # using the training console
    ├── first-run-guide.md  # first run and full training order
    ├── index.html          # tutorial entry (redirects to the v1 tutorial)
    ├── v1/                 # V1 main tutorial (single content source + generated site)
    └── build/              # independent engineering course "Building MiniLLM-Lab from Scratch" (content sources + generated site)
```

> **Layering note**: the dependency direction is fixed as `core ← llm_lab ← pipeline` (guarded by `tests/test_package_layers.py`).
> `core/` holds config types and hardware adaptation; `llm_lab/` is the only engineering implementation (model, trainer, inference,
> evaluation, console, API); `pipeline/` holds only three script entry points (`pretrain`/`sft`/`dpo`),
> which parse arguments and call `llm_lab.training.runner`.
> To read the training internals line by line, see `llm_lab/training/trainer.py` (production path) and
> `train_loop()` in `llm_lab/training/engine.py` (teaching loop with AMP, gradient accumulation,
> gradient clipping, learning-rate scheduling, and checkpoints). Formal training uses `MiniLLM-Lab train <stage>`.

---

## ❓ Having Trouble?

See [faq.en.md](faq.en.md) for solutions to the most common problems.

## 🧪 Unified Evaluation and Inference

`MiniLLM-Lab evaluate` aggregates metrics by effective token (by effective sample for DPO) and writes both
`metrics.json` and `metrics.txt`. By default it loads the stage's own `checkpoints/<stage>_best.pth`
(or `<stage>_state/latest.pth`) and never borrows weights from another stage; DPO evaluation uses
`checkpoints/sft_best.pth` as the frozen reference model by default, which `--reference-checkpoint` can override.
`perplexity_truncated` in the report indicates whether perplexity hit the exponential cap;
if the loss is non-finite (NaN/Inf), evaluation fails outright and produces no report.
`MiniLLM-Lab generate`, the quick-start script, and the HTTP service share the same
`GenerationEngine`, so context trimming, sampling ranges, EOS, stop reasons, and token usage stay consistent.

The HTTP service implements `/health` and a controlled subset of `/v1/chat/completions`, supporting both non-streaming and SSE.
Requests over the default concurrency limit queue; `--reject-on-full` changes that to an immediate 429 when all slots are full, and `--queue-timeout N`
changes it to waiting up to N seconds and returning 429 on timeout.

```text
uv run MiniLLM-Lab serve --reject-on-full
uv run MiniLLM-Lab serve --max-concurrency 2 --queue-timeout 3
```

Unsupported optional fields in requests (such as `frequency_penalty`) are ignored for compatibility with real clients;
structural problems such as empty messages, unknown roles, or out-of-range sampling parameters return 422. The console's internal task API still strictly rejects unknown fields.
By default the service listens on the loopback address; if you explicitly bind a public address, the program prints a warning about the lack of authentication.

When resources are limited, use `MiniLLM-Lab train pretrain --profile minimal`; on a typical single GPU use `balanced`;
when VRAM is plentiful and speed matters most, use `throughput`. You can first run
`MiniLLM-Lab benchmark --profile minimal --steps 5`; the result records hardware, software, switches, throughput, and peak memory,
and unmeasurable CUDA metrics are marked unavailable rather than written as 0.

---

## 🚀 Release and Versioning

The shared code version is maintained in `pyproject.toml`; `scripts/bump_code_version.py` syncs it to
`llm_lab/__init__.py`, `console/package.json`, `console/package-lock.json`, and `uv.lock`,
and records it in CHANGELOG and HISTORY. The V1 tutorial version lives separately in `docs/v1/VERSION` and does not change automatically with code releases.

For a complete release, the recommended script (requires a clean working tree) is:

```text
uv run python scripts/release.py patch --note "one-line change"
```

The script performs these steps in order: bump the version → generate the exercise table/module map → rebuild both sites →
ruff / pytest / link and command audits → commit → tag → sync HISTORY →
amend and retag → verify the tag. Add `--dry-run` to only inspect the steps.

---

## 🎓 Next Steps

After finishing this project, you can:

1. **Read deeper theory**:
   - The original "Attention Is All You Need" paper
   - The "LLaMA" paper
   - Karpathy's YouTube videos

2. **Use a larger model**:
   - Change `size_preset` to `standard`
   - Train with more data

3. **Run more complex experiments**:
   - LoRA fine-tuning
   - Inference optimization
   - Deployment to production

---

Happy learning! 🚀
