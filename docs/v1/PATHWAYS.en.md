# V1 Learning Pathways

> 🌐 Language / 语言: [简体中文](PATHWAYS.md) · **English**

All three paths share the same chapters; you do not have to grind through 01–49 in order. Pick a goal first, then follow a path;
each path lists its prerequisites, estimated time, and "what you can do after finishing."

## Path A: Understand LLMs (31 chapters)

**Best for**: complete beginners who want to understand what LLMs are, how they are trained, how to use them, and how to evaluate them.
**Estimated**: 31 chapters, about 955 minutes; 30 minutes a day for six to seven weeks.
**Prerequisites**: you can add, subtract, multiply, and divide, and can type commands as written; no calculus needed.

| Segment | Chapters | What you can do after finishing |
|---|---|---|
| Getting started | 01–02 | Explain how AI/ML/DL/LLMs relate and run a minimal pipeline once |
| Math | 03–06 | Explain what a model is computing with vectors, matrices, gradients, and probability |
| Neural networks | 07–11 | Derive a neuron, one network layer, and one backward pass by hand |
| Language models | 12–20 | Explain tokens, N-gram, Embedding, RNN, attention, and Transformer |
| Training and inference | 21–22, 24–26 | Walk through pretraining → SFT → DPO and understand inference and GPU memory |
| Panorama | 29 | Connect the four generations of models into one line |
| Applications | 31, 33–35, 38 | Do evaluation, RAG, Agent, safety, and a domain assistant |

**Order**: 01→22→24→25→26→29→31→33→35→38. Chapters 23, 27, 28, 32, 36, and 37 are extras for Path B and can be inserted when needed.
**Stuck?**: Go back to the matching lesson in the Basics volume (49); do not skip around in the content after chapter 16.

## Path B: Going Deeper into Principles (6 chapters)

**Best for**: readers who have finished A, or can already explain tokens, Embedding, and the Transformer backbone, and want to go deeper into training and inference.
**Estimated**: 6 chapters, about 205 minutes.
**Prerequisites**: A's 01–22 and 24–26, or equivalent background.

| Chapter | What you can do after finishing |
|---|---|
| 23 Scaling laws | Explain scaling and Chinchilla with the parameters/data/compute triangle |
| 27 Memory optimization | Account for all four bills: parameters, gradients, optimizer, and activations |
| 28 MoE and distillation | Explain sparse activation, routing, and teacher–student distillation |
| 32 LoRA | Complete a single-GPU fine-tune with a low-rank update |
| 36 Quantization | Judge whether int4/int8 works for your task |
| 37 Long context | Choose a position-extrapolation method and estimate memory and quality |

**Order**: 23→27→28→32→36→37; you do not have to finish B before returning to A.
**Stuck?**: Go back to A's 21–22 and 24–26 to review pretraining, SFT, and GPU memory.

## Path C: Engineering Implementation (10 chapters)

**Best for**: turning a demo into a deployable, recoverable, testable service.
**Estimated**: 10 chapters, about 455 minutes.
**Prerequisites**: A's 21–28; the Python and command-line lessons in the Basics volume; you can read Python and have used a terminal.

| Chapter | What you can do after finishing |
|---|---|
| 39 Requirements and boundaries | Write down users, scenarios, non-goals, and acceptance criteria clearly |
| 40 Architecture and layering | Draw a three-layer structure with one-way dependencies and prevent circular imports |
| 41 Minimum runnable | Run end to end with exit codes and a minimal entry point |
| 42 Data pipeline | Design a reproducible, accountable data pipeline |
| 43 Training core | Write the seven-step loop of one parameter update |
| 44 Checkpoints and recovery | Write checkpoints atomically and resume training after a power loss |
| 45 Evaluation and metrics | Wire offline metrics into the release gate |
| 46 Inference service | Handle timeouts, rate limiting, retries, and status codes |
| 47 Control plane | Manage task state, quotas, and cancellation |
| 48 Testing and release | Guard against regressions with a test pyramid and release gates |

**Order**: 39→40→41→42→43→44→45→46→47→48.
**Stuck?**: Go back to 41 Minimum runnable; make sure one main path runs first, then add features.

## Optional: 30 Frontiers and the Future

Chapter 30 is not on the main trunk of the three paths; it is best read after A according to your interests. It answers "what is the frontier working on" and does not ask you to memorize every term.

## Catch Up First: Basics Volume (49)

**Best for**: you cannot get through A's 03–06, or you panic when formulas pile up; or you are not comfortable with C's Python / command line.
**Estimated**: about 150 minutes, in 3–4 sessions.
**Content**: the number line and coordinates, vector addition and subtraction, matrix multiplication, derivatives and slope, probability and expectation, logarithms and exponentials, Softmax, neurons, loss and backpropagation, the training loop, a minimal Python survival kit, and the command line and error messages.
**How to use it**: study only the section where you are currently stuck, then immediately return to the main track and do the matching exercise; do not work through the whole volume in one sitting.

## Three Questions for Choosing a Path

1. Do I want to "understand and use" LLMs (A), "go deeper into the principles" (B), or "ship and operate" them (C)?
2. How many minutes can I reliably set aside each day? If fewer than 20, split the path by segment across two weeks.
3. Which chapter am I willing to go back to when I get stuck? Write down the chapter number before you start.

## General Rhythm

- For each chapter, first look at the "chapter objectives" and the first figure, then read the body; if you do not understand the figure, stop at it and do not push ahead.
- You must run each chapter's "minimal approach" yourself; if it does not run, check "Common Mistakes" first, then go back to the code.
- For the three self-check questions at the end of each chapter, make sure you can explain them without looking at the answers before moving to the next chapter; if you miss one, go back to "Common Mistakes" or the knowledge cards.
- After finishing each module, cover the definitions in [`GLOSSARY.en.md`](GLOSSARY.en.md) or the site glossary and test yourself on three terms.
