---
id: "02"
order: 2
title: Architecture and layering
subtitle: Set the dependency direction before the directories
duration: 40
level: Beginner
objectives:
- Draw a three-layer structure for a training platform (core capabilities / application logic / entry points) and explain that dependencies flow one way
- Explain why a thin entry layer and a stable core layer significantly lower the cost of change
- Guard the layering with a test instead of a verbal agreement in code review
example: examples-en/step02_layers.py
commands:
- uv run python docs/build/examples-en/step02_layers.py
---

## What this step solves

With requirements settled, the next question is **structure**. Beginners most often make the mistake of grouping directories by file type (`models/`, `utils/`, `config/`), so every feature cuts across five directories; or grouping by order of development, until the dependency graph becomes a web.

The right first step is to fix the **dependency direction**: who may import whom, and not the reverse.

## Design: three layers, one-way dependencies

```text
Entry (scripts / CLI)          parses arguments and calls lower layers; no business logic
        ↓
Application (data / training / inference / console)   business logic
        ↓
Core (config / hardware / output / hashing)   depended on by every layer, depends on none
```

There is only one rule: **arrows may only point down**. The core layer does not know what "training" is, and the entry layer does not implement "training."

Why this rule matters:

| Violation | Consequence |
|---|---|
| A lower layer imports an upper layer (e.g., `core/config.py` references `training.trainer`) | Circular dependency: a change on either side can break the other; unit tests cannot run independently |
| The entry layer implements business logic (e.g., the training loop lives in the CLI) | Switching to another entry point (HTTP, a script) requires copying the logic |
| Application layers import each other (e.g., `data` depends on `console`) | Using the data pipeline alone requires installing console too |

This repository is laid out this way and guards it with `tests/test_package_layers.py`: anyone adding a reverse import makes the test fail immediately.

## Directories are the result, not the starting point

Draw dependencies first, then lay out directories. The most natural result is:

```text
core/             config, hardware, output, fingerprints     (core layer)
llm_lab/data/     data pipeline                              (application)
llm_lab/training/ training core                              (application)
llm_lab/inference/ inference                                 (application)
llm_lab/console/  console                                    (application)
pipeline/train/   three script entry points                  (entry)
```

Each directory answers one question: **what is this layer allowed to know?** `core/hardware.py` does not need to know how checkpoints are stored, or whether the console has a pause button.

## Where interfaces belong

A common argument: where should type definitions live? The answer depends on the dependency direction:

- Types shared by multiple layers (config, state) live in the **core layer**; other layers import them instead of redefining them;
- Types used inside one layer stay in that layer; do not promote them early for the sake of "reuse."

"Promoting early" looks like reuse, but it imports future coupling ahead of time. Waiting until a second user actually appears makes the move cheaper.

## Implementation

```text
uv run python docs/build/examples-en/step02_layers.py
```

The script demonstrates the layering check on a small virtual directory tree: it scans each file's imports, detects any "lower layer imports higher layer," and prints the list of violations. In a real project, this check is a single pytest case.

## Acceptance criteria

- [ ] Draw the three-layer structure and name one real file in each layer;
- [ ] Name a concrete problem caused by one reverse import (circular dependency / unit tests cannot run independently / heavier packaging);
- [ ] Run `step02_layers.py` and explain how it detects violations.


<figure class="figure">
  <img src="../../diagrams/platform-layers.svg" alt="Platform layers and one-way dependencies: entry, application, and core layers; arrows may only point down">
  <figcaption>Platform layering: the entry layer only parses arguments, the application layer is split by capability, and the core layer imports no upper layer; a reverse import is stopped by the test.</figcaption>
</figure>

## Common mistakes

- **Grouping directories by file type.** `utils/` becomes a dumping ground where anything goes.
- **A lower layer imports an upper layer.** It starts as "just grabbing a type for convenience" and ends as a circular dependency.
- **Business logic in the entry layer.** Training directly inside the CLI forces the HTTP entry point to duplicate it.
- **Premature abstraction.** Building an interface for one user, then finding it completely unsuitable when a second user appears.

## Self-check

- [ ] I can name two directories in this project that must never import each other;
- [ ] I can tell whether an import is a violation without running the code;
- [ ] I know the layering check belongs in tests, not in a document.

## Exercises

1. What happens if `core/config.py` directly imports a type from `llm_lab/training/trainer.py`? Explain in terms of dependency direction.
2. Why does moving business logic out of the CLI into the application layer make adding an HTTP entry point cheaper?
3. Run `uv run python docs/build/examples-en/step02_layers.py`, change one entry in `VIOLATIONS` into a reverse import, and observe the violation path and suggestion the script reports.

<details>
<summary>Reference answer</summary>

1. It creates a reverse "core → application" dependency: `training` already depends on `core`, and now `core` depends on `training`, forming a cycle. The consequences: `core` cannot be imported on its own (importing it triggers the training module), unit tests are forced to load torch and the whole training stack, and packaging cannot include only the core layer.
2. Because the business logic is written once, and the entry only translates external input into application-layer calls. Adding an HTTP entry point requires only a thin adapter (routes plus parameter validation); no training, data, or evaluation logic is duplicated, and two divergent behaviors cannot appear.
3. The script reports a violation edge such as `core/config.py -> llm_lab/training/trainer.py` and suggests "the core layer must not depend on the application layer; move shared types down to core." That is exactly the value of a reverse import being caught by a machine before review.

</details>
