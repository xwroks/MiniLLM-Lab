# MiniLLM-Lab: Learn Large Language Models from Scratch

> 🌐 Language / 语言: [简体中文](README.md) · **English**

> **🚀 Live tutorial**: [https://minillm.playdemo.cn](https://minillm.playdemo.cn)

> Training corpus downloads:<br>
> &nbsp;&nbsp;&nbsp;&nbsp;ModelScope https://www.modelscope.cn/datasets/pengtao188/minillm-lab<br>
> &nbsp;&nbsp;&nbsp;&nbsp;Hugging Face https://huggingface.co/datasets/pengtao188/minillm-lab

> A large language model learning project for students starting from zero.
> No deep learning background is required: follow the steps and you will understand how large language models are trained.

---

> **🌐 Switch freely between Chinese and English**: the tutorial site, engineering-course site, and training console all switch between 中文 / English with one click; reader-facing repository docs also have English `.en.md` siblings.
>
> **🌗 Light / dark themes**: the tutorial site and engineering-course site both switch between light and dark themes with one click (the preference is stored locally in the browser and shared across both sites; scrollbars use a unified 8px dark track with a theme-gradient thumb); the training console also supports light / dark themes.
> - Tutorial: Chinese `docs/v1/site/index.html`, English `docs/v1/site/en/index.html`
> - Engineering course: Chinese `docs/build/site/index.html`, English `docs/build/site/en/index.html`
> - Training console: the `English` / `中文` button in the top bar
> - Repository docs: each Chinese original and its English `<name>.en.md` version live side by side in the same directory, with a `简体中文 / English` switch link under the title (for example `docs/architecture.md` ↔ `docs/architecture.en.md`); figures use the English assets (`docs/diagrams-en/`, `docs/build/favicon-en.svg`)
> - Chinese is the default; after switching, the preference is saved in browser `localStorage` (`llm-lab.lang`), survives refreshes and page navigation, and visiting a Chinese page follows the saved English preference to the corresponding English page
> - Still Chinese-only: CLI, lab, and experiment output; generated tables (`docs/exercises.md`, `docs/v1/CHAPTER_LAB_MAP.md`, `docs/v1/MODULE_MAP.md`); release history (`CHANGELOG.md`, `docs/v1/HISTORY.md`). `LICENSE` is the official English legal text.

## ✨ Features

- **Zero-background friendly**: every step has detailed comments and explanations
- **Fast feedback**: the teaching stage runs an experiment in 3 minutes
- **Controlled comparisons**: see the effect of each technique directly (including the "performance-optimization toggle comparison" experiment)
- **Hardware-adaptive**: startup automatically probes your actual GPU (VRAM / bf16 / TF32 / FlashAttention).
  8 GB is only the minimum baseline, not a ceiling — 12/16/24 GB cards automatically enlarge the batch for speed, while 4/6 GB cards shrink it and enable memory-saving mode; with no GPU, it falls back to CPU + fp32 and prints a prominent warning (an NVIDIA GPU is strongly recommended)
- **Modern training acceleration**: mixed-precision AMP (bf16 preferred / fp16 fallback), SDPA/Flash attention,
  zero-copy GQA, inference KV Cache, gradient accumulation, gradient checkpointing, fused AdamW, and TF32, all toggleable in the config
- **No OOM**: theoretical estimation + real GPU forward/backward calibration of the batch; if an OOM still happens, the forward chunk shrinks automatically and training rolls back to retry
- **Recorded experiments**: every training run automatically saves the config, data manifest, run plan, metrics, and summary (`runs/<run-id>/`)
- **Complete training engineering**: warmup + cosine learning rate, gradient clipping, and end-of-stage checkpoints (`*_best.pth`)
- **Verifiable**: V1's 49-chapter zero-background tutorial + 40 runnable labs (22 basic labs + 18 hands-on labs),
  with "exercises + collapsible answers" at the end of every chapter
  ([exercise index](docs/v1/site/en/exercises.html)), and "change one thing" tasks for the 40 labs
  ([docs/exercises.md](docs/exercises.md)); tutorial commands and links have automated consistency tests
- **Visualizations**: 197 SVGs (tutorial inline 93 + resources 0 + diagram library 104; mostly animated with static fallback figures, and unified line-width/font-size/
  arrow/corner-radius rules; all chart text and math formulas are enlarged by 2 sizes while figure frames stay the same) + 11 interactive demos (light/dark themes consistent with the main text: Softmax temperature,
  gradient descent, tokenization, attention heatmap, multi-head switching, residual toggle, quantization grid, context memory,
  recall reranking, 3D word vectors, XOR line), self-contained with pure SVG/CSS/JS and no external dependencies ([tutorial home](docs/v1/site/en/index.html))
- **Quick reference**: a glossary, formula reference, command reference, and troubleshooting index condense the high-frequency conclusions of V1's 49 chapters into four searchable tables ([Quick Reference](docs/v1/site/en/reference.html)); there is also an [objective–exercise matrix](docs/v1/site/en/matrix.html)
- **Six learning checkpoints**: each checkpoint has self-test questions + runnable tasks + pass criteria, turning "having read" into "can restate and can run" ([Learning Checkpoints](docs/v1/site/en/checkpoints.html); [Elective Topics](docs/v1/site/en/advanced.html))
- **Elective simulation labs**: 3 CPU toys (gradient averaging, synthetic multimodal alignment, verifier/pass@k), explicitly marked synthetic and not production features ([Elective Topics](docs/v1/site/en/advanced.html))
- **Three-stage real training**: pretraining → SFT (learns only assistant replies) → DPO (true preference alignment)
- **Local training console**: tasks, training, checkpoints, evaluation, generation, serving, full-featured monitoring, and alerts managed in one web UI; the model is not loaded while idle

> **Evaluation scope**: the built-in `MiniLLM-Lab evaluate` produces training-process metrics (loss, perplexity,
> DPO preference accuracy, and reward margin); it does not include task-level capability evaluations such as math or code.
> Three-stage quality acceptance on the full real dataset remains an open item.

---

## 🚀 Quick Start

### 1. One-command deployment (Windows / Linux / macOS)

```bat
.\setup.bat -WithData        # Windows: environment, dependencies, data, and training-readiness checks
.\setup.bat -WithData -WithMonitoring
.\setup.bat -SkipPythonInstall  # do not install Python automatically; only report an error if missing
.\setup.bat -Help            # show all parameters
```

```bash
./setup-linux.sh --with-data        # Linux
./setup-linux.sh --with-data --with-monitoring
./setup-macos.sh --with-data        # macOS (Apple Silicon, CPU)
```

The scripts **detect what is missing and configure it automatically**; the whole process is idempotent and can be rerun safely (the Windows batch version requires `uv` to be installed already and prints the official install URL if it is missing):
- **Python 3.10–3.14**: uv installs and manages Python 3.12 by default
- **uv package manager**: the Linux/macOS setup scripts install it automatically when missing; the Windows batch script points you to <https://astral.sh/uv> for a one-time install
- **Project dependencies**: `uv sync`; Windows/Linux default to **CUDA 12.8 / cu128** PyTorch (covering RTX 50-series Blackwell sm_120), while macOS switches to the CPU wheels on PyPI automatically
- **GPU / driver check**: detects the NVIDIA GPU and driver version (>=570) and confirms PyTorch is a CUDA build; if a GPU is present but the CPU build was installed, it forcibly reinstalls the cu128 build
- **Data**: by default reads `data/raw/pretrain.jsonl`, `sft.jsonl`, and `dpo.jsonl`; file names and directories can be changed in the `data` section of `user_config.yaml`; missing files are downloaded automatically after benchmarking ModelScope / Hugging Face and choosing the faster site (`data.auto_download` can disable this); `-WithData` / `--with-data` triggers `MiniLLM-Lab prepare`. For data formats, acquisition, and conversion, see [docs/data-guide.en.md](docs/data-guide.en.md)
- **Integrity + checkup**: runs the shippable `MiniLLM-Lab doctor` and the strict `MiniLLM-Lab ready`

> **Hardware recommendation**: an NVIDIA discrete GPU is strongly recommended (8 GB VRAM is the minimum baseline; 12/16/24 GB is better).
> Without a GPU, the program falls back to CPU + fp32 as a **safety net** and prints a prominent warning, but three-stage training will be very slow and only suitable for running through the concepts;
> to get the GPU build back, simply run `uv sync` in the project directory (see question 2 in [docs/faq.en.md](docs/faq.en.md)).
>
> **macOS note**: Apple Silicon (arm64) + macOS 11 or later only; PyTorch is installed from PyPI as CPU wheels, and the project's training kernel does not use MPS, so it actually runs on the CPU. Intel Macs are outside the current PyTorch wheel support.

### Platform scripts

| Platform | Entry points | Notes |
|---|---|---|
| Windows 10/11 | `setup.bat`, `scripts/windows/*.bat`, `scripts/*.bat` | Native cmd batch; **no PowerShell required** |
| Linux | `setup-linux.sh`, `scripts/linux/*.sh` | Bash 3.2+; does not include macOS logic |
| macOS | `setup-macos.sh`, `scripts/macos/*.sh` | Bash 3.2+; Apple Silicon + macOS 11+, runs on CPU |
| All platforms | `uv run MiniLLM-Lab ...` | Core logic lives in the Python CLI and depends on no PowerShell modules |

> Old file names such as `setup.sh` and `scripts/check.sh` remain as **compatibility dispatchers**: `setup.sh` forwards to
> `setup-linux.sh` / `setup-macos.sh`, and the rest forward to the same-named scripts under `scripts/linux|macos/`.
> For new scripts, use the platform-specific files directly.
> Byte-for-byte consistency of chart data snapshots is enforced by the Windows/Linux gates; macOS only verifies the build and structure.
> BAT is a Windows-only format, and PowerShell is not a runtime dependency.
> Old CHANGELOG entries may still mention `.ps1` names; those are historical records, not current run steps.

### Local quality gates

After changing code or tutorial content, run one command to confirm nothing broke:

```bat
scripts\check.bat
```

Linux:

```bash
bash scripts/linux/check.sh
```

macOS:

```bash
bash scripts/macos/check.sh
```

It runs, in order: ruff lint, format check, the full test suite, chart-runtime unit tests, link/anchor audit,
command audit, read-only HISTORY anchor verification, exercise table generation, site rebuild, consistency validation, and
a workspace check that the tests did not dirty the repository. Chart-runtime unit tests and the frontend build need Node 22+
(development/gates only; running the project and training do not need Node). To run only the checks affected by your
change, use `uv run python scripts\check_changed.py` (only documentation changes take the partial test path);
see [docs/v1/README.en.md](docs/v1/README.en.md) for details.

### 2. Quick start (5 minutes)

```text
uv run python quickstart.py
```

In 5 minutes you will:
- Create a small model
- Train for 200 steps
- See the model generate a sentence

🎉 Congratulations! You have run through the whole pipeline!

### 2.5 Run all three stages without downloading 4 GB of data

Real training data is about 4 GB, so a first try often gets stuck at "download the data first". Synthetic corpus mode generates
a few hundred KB of toy corpus on the fly (a weather-broadcast mini-world) and runs
`pretrain → SFT → DPO` in minutes:

```bat
uv run MiniLLM-Lab prepare --synthetic
uv run MiniLLM-Lab train pretrain
uv run MiniLLM-Lab train sft
uv run MiniLLM-Lab train dpo
```

- Corpus generation is deterministic (default seed 42): the same arguments always produce the same files;
- The corpus is written to `data/raw/synthetic/` and never overwrites your real data;
- To see training results on real data, switch to `uv run MiniLLM-Lab prepare`.

> **Tutorial version**: [V1's 49 chapters (Tutorial v1.0.40 · Code v1.26.135)](docs/v1/site/en/index.html).
>
> The default entry `docs/index.html` points to V1; see [docs/v1/COMPATIBILITY.en.md](docs/v1/COMPATIBILITY.en.md) for compatibility.
> The tutorial version (`docs/v1/VERSION`) and the shared code version (`pyproject.toml`) evolve independently.

> **Engineering course (independent)**: [docs/build/site/en/index.html](docs/build/site/en/index.html).
> A project-based course that builds the same system from scratch (requirements → architecture → development → testing → release),
> separate from the AI tutorial above and sharing no chapter content with it.

### 3. Start systematic learning

See [docs/guide.en.md](docs/guide.en.md) and follow the learning path step by step.

### 4. Unified command line

```text
uv run MiniLLM-Lab doctor
uv run MiniLLM-Lab prepare
uv run MiniLLM-Lab ready --stage pretrain
uv run MiniLLM-Lab train pretrain
uv run MiniLLM-Lab train sft
uv run MiniLLM-Lab train dpo
uv run MiniLLM-Lab evaluate sft --output-dir runs/evaluation
uv run MiniLLM-Lab generate --prompt "Hello" --max-tokens 64
uv run MiniLLM-Lab serve
uv run MiniLLM-Lab benchmark --profile minimal --steps 5
uv run MiniLLM-Lab console
```

On Windows, formal training can follow the numbered 01–06 scripts in [scripts/windows](scripts/windows/README.en.md); each training stage runs strict gates first, and the first run does not resume old state by default.
For the complete order of first deployment, console startup, and three-stage training, see [First Run and Full Training Order](docs/first-run-guide.en.md).
For data formats, public-data conversion, and `--stages` usage, see the [Training Data Guide](docs/data-guide.en.md).

Training resumes from the full-state checkpoint automatically by default; pass `--no-resume` to start over. The service listens only on
`127.0.0.1:8998` by default and allows only one generation task to occupy the model. After startup, open `http://127.0.0.1:8998/` in a browser to use the built-in lightweight chat UI (session management, rename/delete, token usage, streaming, light/dark theme, and sampling settings). The `python -m pipeline.train.*` compatibility entry points remain available.

Resource profiles: `minimal` prioritizes the lowest peak, `balanced` balances speed and capacity, and `throughput` prioritizes throughput when VRAM is plentiful.
Explicit settings always override the profile; `auto` means letting the profile or hardware decide. For architecture and measured results, see
[docs/architecture.en.md](docs/architecture.en.md).
For the training console's security boundary, pause/resume behavior, monitoring, and build steps, see [docs/training-console.en.md](docs/training-console.en.md).
For cross-platform deployment, offline mode, and formal training preparation, see [docs/deployment.en.md](docs/deployment.en.md).

---

## 📚 Learning Path

```
Stage 1: Understand the concepts (1-2 days)
├── Lab 01: Vectors and similarity
├── Lab 02: Matrices and linear transformations
├── Lab 03: Gradients and gradient descent
├── Comparison experiment 01: With Attention vs. without Attention
└── Comparison experiment 02: Performance optimization switches (AMP / Flash attention / checkpointing / KV Cache)

Stage 2: Run the full pipeline (2-3 days)
├── Data preprocessing
├── Pretraining
├── Supervised fine-tuning (SFT)
└── Preference alignment (DPO)

Stage 3: Run your own experiments (ongoing)
├── Change the learning rate / model size / data size
├── Toggle optimizations in user_config.yaml and compare VRAM and speed
└── Start the inference service
```

For the detailed path, see [docs/guide.en.md](docs/guide.en.md). For how source-file numbering, displayed chapter numbers, and lab teaching order map to each other, see
[docs/v1/CHAPTER_LAB_MAP.md](docs/v1/CHAPTER_LAB_MAP.md).

---

## ⚙️ Configuration

All settings live in `user_config.yaml`; this is the only file you need to edit. **Everything defaults to `auto`/`null`;
the program probes your actual GPU and chooses the best overall configuration, so usually no manual change is needed.**

```yaml
hardware:
  vram_limit_gb: null        # null=use 0.92× physical VRAM automatically; a number=manual cap (GB)
  device: "auto"             # auto / cuda / cpu
  precision: "auto"          # auto / bf16 / fp16 / fp32
  gradient_checkpointing: "auto"   # auto / true / false (trade recomputation for VRAM)
  auto_tune: true            # calibrate the safest batch with real forward+backward before training
  target_effective_batch_size: 32  # micro_batch × gradient-accumulation steps fills automatically to around this value

model:
  size_preset: "small"       # tiny(~4.5M) / small(~26M) / standard(~80M)

training:
  dataset_size: "miniature"  # miniature (10k rows) / standard (full dataset)
```

Adaptive logic at a glance:

| Your hardware | Automatic decision |
| --- | --- |
| 12/16/24 GB and above | bf16, larger micro_batch, checkpointing off; use the full VRAM for speed |
| 8 GB (baseline) | bf16, moderate batch; most stages run smoothly |
| 4/6 GB small cards | smaller batch, gradient checkpointing on automatically, gradient accumulation maintains the equivalent large batch |
| No NVIDIA GPU | fallback to CPU + fp32 (very slow, concepts only) with a prominent warning |

> Each optimization can be toggled manually, which itself makes the best teaching comparison (see comparison experiment 02).
> If an OOM still occurs, the forward chunk is halved automatically, and training rolls back to the latest checkpoint to retry.

---

## 📁 Project Structure

```
MiniLLM-Lab/
├── quickstart.py          # 5-minute quick start
├── check_env.py           # environment checkup (compatibility entry; delegates to MiniLLM-Lab doctor)
├── user_config.yaml       # user config (hardware adaptation / model / training)
├── setup.bat / setup-linux.sh / setup-macos.sh   # independent deployment entries for the three platforms
├── pyproject.toml         # dependencies and cu128 source config (managed by uv)
│
├── llm_lab/               # engineering implementation package (unified CLI + training console)
│   ├── cli.py             #   unified CLI: doctor/prepare/ready/train/evaluate/generate/serve/benchmark/console
│   ├── config/            #   re-exports of typed config (defined in core/config_schema.py)
│   ├── model/             #   Transformer architecture + tokenizer resources (single implementation)
│   ├── training/          #   training kernel, stage strategies, resumable trainer, versioned checkpoints, DPO reference cache
│   ├── data/              #   memmap datasets, length-bucketed sampler, data preprocessing
│   ├── inference/         #   unified generation engine (including KV-cache streaming generation)
│   ├── evaluation/        #   evaluators and repeatable benchmarks
│   ├── readiness/         #   doctor environment diagnostics + ready training-readiness gate
│   ├── runtime/           #   resource profiles (minimal/balanced/throughput)
│   ├── console/           #   local training console (FastAPI + SQLite + WebSocket + frontend SPA)
│   └── api/               #   OpenAI-compatible inference API and service
│
├── core/                  # foundation layer: every other layer depends on it
│   ├── config_schema.py   #   typed config and constraints (single source of truth)
│   ├── config_loader.py   #   config file loading
│   ├── config.py          #   config reading + VRAM budget estimation
│   ├── hardware.py        #   GPU probing, AMP/precision, measured batch calibration
│   └── output.py          #   console output compatibility
│
├── pipeline/              # script layer: training entry points only
│   └── train/             #   pretrain / sft / dpo entry points
│
├── console/               # frontend console source (React + Vite + Vitest)
│
├── labs/                  # 40 runnable labs (22 concept + 18 hands-on, 01–40)
├── experiments/           # 5 comparison experiments (attention / performance / MoE / scaling laws / data quality)
│   └── electives/         #   3 elective CPU toys (distributed / multimodal / reasoning)
├── tests/                 # full test suite (900+ cases covering training/console/data/inference/evaluation)
├── scripts/               # independent scripts for the three platforms (windows/, linux/, macos/ + entry files)
│
├── runs/                  # experiment records (generated automatically)
├── data/                  # training data
├── checkpoints/           # model weights
│
└── docs/
    ├── index.html          # tutorial entry (redirects to the v1 tutorial)
    ├── exercises.md        # consolidated chapter-exercise review
    ├── guide.md            # study guide
    ├── faq.md              # FAQ
    ├── architecture.md     # architecture notes
    ├── deployment.md       # cross-platform deployment and offline mode
    ├── training-console.md # using the training console
    ├── first-run-guide.md  # first run and full training order
    ├── data-guide.md       # data acquisition, conversion, and preprocessing
    ├── ACKNOWLEDGEMENTS.md # open-source projects used directly in the code and acknowledgements
    ├── THIRD_PARTY_NOTICES.md # full license texts of third-party front-end components distributed with the wheel
    ├── diagrams/           # shared animated SVG diagram library
    ├── v1/                 # V1 main tutorial (content sources + generated site + Three.js chart runtime)
    └── build/              # independent engineering course "Building MiniLLM-Lab from Scratch" (content sources + generated site)
```

---

## 🎯 What You Will Be Able to Do

- ✅ Explain how large language models work (Token, Embedding, Attention, Transformer)
- ✅ Train your own small model (pretraining → SFT → DPO)
- ✅ Change the config, run experiments, and observe the impact of different parameters
- ✅ Start an OpenAI-compatible inference service

---

## ❓ Having Trouble?

See [docs/faq.en.md](docs/faq.en.md) for solutions to the most common problems.

> The current checkpoint includes the model, optimizer, scheduler, mixed precision, training position, and random state, and
> validates the config, tokenizer, data, and stage fingerprints when loading.

---

## 📄 License

This project is licensed under **MITNC-1.1** (SPDX: `LicenseRef-MITNC-1.1`); the full terms are in [LICENSE](LICENSE) at the repository root; license homepage: [github.com/the-shop/mitnc](https://github.com/the-shop/mitnc).

- **MIT-style permissive grant**: subject to the license conditions, any non-Excluded Party may use, copy, modify, merge, publish, distribute, sublicense, and sell the project and derivative works free of charge; redistributions must retain the copyright, full license, SPDX identifier, and other required notices, and continue to apply Section 2 restrictions.
- **Conduct-based exclusions (No Capture)**: Section 2 grants no license or rights to Controlled Groups that train general-purpose or foundation models on publicly available third-party works while imposing asymmetric research restrictions or VIP gating on the public, nor to their acting personnel or covered services, and reserves all rights including text-and-data-mining rights; prospective rights resume after 30 consecutive days of publicly verifiable cure.
- **Nature of the license**: MITNC-1.1 is an MIT-derived source-available license; because it excludes parties based on conduct, it is not an OSI-approved open-source license.

Third-party components and acknowledgements:

- [docs/ACKNOWLEDGEMENTS.en.md](docs/ACKNOWLEDGEMENTS.en.md): the list of open-source projects used directly in the code
- [docs/THIRD_PARTY_NOTICES.en.md](docs/THIRD_PARTY_NOTICES.en.md): full license texts and copyright notices for third-party front-end components distributed with the wheel

---

Happy learning! 🚀
