# Building MiniLLM-Lab from Scratch

> 🌐 Language / 语言: [简体中文](README.md) · **English**

> **🚀 Live tutorial**: [https://minillm.playdemo.cn](https://minillm.playdemo.cn)

> **Training corpus downloads**: ModelScope [https://www.modelscope.cn/datasets/pengtao188/minillm-lab](https://www.modelscope.cn/datasets/pengtao188/minillm-lab) · Hugging Face [https://huggingface.co/datasets/pengtao188/minillm-lab](https://huggingface.co/datasets/pengtao188/minillm-lab)

> A project-based course: starting from requirements, build a runnable, testable, releasable local training platform step by step.
> **Companion to, but separate from**, [`docs/v1`](../v1/README.en.md) (the AI tutorial) and its [Glossary](../v1/GLOSSARY.en.md):
> the AI tutorial explains "how large language models are trained"; this course explains "how a training platform is built". V1 chapters 39–48 cover the design judgments; this course covers the line-by-line implementation.

## Course positioning

| Dimension | This course | AI tutorial (V1 chapters 39–48) |
|---|---|---|
| Goal | Design and build a training platform | Understand LLM principles and run training |
| Prerequisites | Python + pytest + git basics | No deep learning background required |
| Main line | Requirements → architecture → increments → acceptance | Concepts → experiments → real implementation |
| Output | A mini system that runs, tests, and releases | Can train and can infer |

## Chapters

| Step | Title | Output |
|---|---|---|
| 01 | Requirements and boundaries | A one-page verifiable requirements card |
| 02 | Architecture and layering | One-way dependencies + layering checks |
| 03 | Minimal runnable | Command + config + fake training + exit codes |
| 04 | Data pipeline | JSONL → memmap + manifest + bucketing |
| 05 | Training core | Real gradients + gradient accumulation + warmup/cosine |
| 06 | Resumability | The five-piece set + atomic writes + fingerprints |
| 07 | Evaluation | Token weighting + perplexity + preference accuracy |
| 08 | Serving | Contracts + 422/429 + health checks |
| 09 | Control plane | State machine + idempotency + reconciliation + event cursor |
| 10 | Testing, gates, and release | Three-layer tests + exit codes + version/tag |

All ten steps are complete: every step has a runnable example, acceptance criteria, and exercises.

## How to learn

1. Read a chapter and run the corresponding example once:
   ```bat
   uv run python docs\build\examples-en\step03_cli.py train --steps 5
   ```
   The English course examples are under `docs/build/examples-en/` (the Chinese course README uses the matching script under `docs/build/examples/`).
2. Check off each item against the "acceptance criteria" one by one;
3. Do the end-of-chapter exercises—they ask you to break one thing and observe the result, so you can see the boundary.

## Build the site

```bat
uv run python docs\build\build.py
```

The same build script generates both the Chinese site `docs/build/site/` and the English site `docs/build/site/en/`; you can open `site/index.html` or `site/en/index.html` directly.
The English course content source is `docs/build/content-en/`, the English examples are in `docs/build/examples-en/`, and the English diagram set is `docs/diagrams-en/` (paired with the Chinese shared diagram set `docs/diagrams/`, 104 each); Chinese course pages, README, and examples remain in Chinese.
This course's site is generated independently by `docs/build/build.py` and does not read `docs/v1` content or templates.
Both the Chinese and English engineering-course sites support switching between light and dark themes (sharing the V1 tutorial site's `localStorage["minillm-theme"]` preference and `?theme=dark|light` parameter); under the dark theme external SVG diagrams are inverted automatically, and scrollbars use a unified 8px dark track with a theme-gradient rounded thumb.

## Relationship to the rest of the repository

- Chinese course example code is in `docs/build/examples/` and English course example code is in `docs/build/examples-en/`; neither goes into `labs/`, so they do not affect the AI tutorial's exercise table or numerical contracts;
- Course tests are in `tests/test_build_tutorial.py`, independent of the `docs/v1` tests;
- The version number reuses the shared code version (`pyproject.toml`) and is not maintained separately.
