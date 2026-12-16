---
id: "03"
order: 3
title: Minimal runnable
subtitle: One command, one config, one fake training run
duration: 45
level: Beginner
objectives:
- Break "it runs" into three minimal pieces: a command entry point, a config object, and an execution loop
- Express success and failure with exit codes instead of making people read logs
- Explain the value of "fake training": get the skeleton running first, then replace each step inside
example: examples-en/step03_cli.py
commands:
- uv run python docs/build/examples-en/step03_cli.py
---

## What this step solves

With requirements and layering in place, the next deliverable is a **minimal system that runs**. Note: "runs," not "trains."

Many projects get stuck here: they try to write training in one go, then environment, data, GPU memory, and logging all break at once and nobody can tell which layer is at fault. The right approach is to make one command run from start to finish with every internal step **fake**: fake data, a fake forward pass, a fake loss. Once the skeleton works, replace the pieces one by one.

## Design: three minimal pieces

| Piece | Responsibility | Minimal implementation |
|---|---|---|
| **Command entry** | Turn string arguments into structured calls | `argparse` plus subcommands |
| **Config object** | Defaults + user overrides + validation | Deep merge + field validation |
| **Execution loop** | Iterate, print, decide the exit code | A `for` loop |

Three design constraints:

1. **The entry only parses**; it does not implement training, or changing the entry point means copying everything;
2. **Validate config in one place** and report all errors at once; do not make the user fix five things before it starts;
3. **The exit code is the conclusion**: 0 success, 1 business failure, 2 argument error. Scripts and CI read only this.

## Why "fake training" comes first

Real training introduces four variables: torch, CUDA, GPU memory, and data format. Fake training replaces all of them with constants:

```text
for step in range(steps):
    loss = fake_loss(step)      # a descending curve
    print(step, loss)
```

It can verify a surprising amount: whether arguments are passed correctly, whether config takes effect, whether log format is readable, and whether interruption exits cleanly. **These are independent of the model**, yet they are exactly where things go wrong most easily.

## Implementation

```text
uv run python docs/build/examples-en/step03_cli.py train --steps 5
uv run python docs/build/examples-en/step03_cli.py check
```

`step03_cli.py` has three subcommands:

- `check`: validate the config, print the effective values, exit code 1 on failure;
- `train`: run the fake training loop and print the loss curve;
- `--help`: argument errors exit with code 2 (argparse's default behavior).

Config uses a deep merge of "defaults + command-line overrides," and validates three fields: `lr`, `steps`, and `device`.

## Acceptance criteria

- [ ] `train --steps 5` prints 5 loss lines and exits with 0;
- [ ] `check` returns 1 for an invalid config and names the fields;
- [ ] An unknown subcommand returns 2;
- [ ] The training loop can be swapped: replacing the fake loss with a real forward pass requires no changes to the entry or config.

## Common mistakes

- **Wiring in a real model from the start.** Environment, data, and GPU memory break together, doubling the debugging cost.
- **Judging success from logs.** Logs are for people, exit codes are for machines; you need both.
- **Config scattered everywhere.** Write `get("lr", 5e-4)` in ten places and you have ten versions of the default.
- **Business logic in the entry layer.** Write the training loop directly in the CLI and the HTTP entry can only copy it.

## Self-check

- [ ] I can state the one-sentence responsibility of each of the three minimal pieces;
- [ ] I know why argument errors use exit code 2 instead of 1;
- [ ] I can verify config, logging, and exit codes without connecting a real model.

## Exercises

1. Why can fake training verify config and logging, but not whether gradients are correct?
2. If config validation changes from "report all at once" to "exit on the first error," how does that affect users?
3. Run `uv run python docs/build/examples-en/step03_cli.py train --steps 3 --lr -1` and observe the exit code and error message; then change `--lr` back to a positive value and confirm the exit code becomes 0.

<details>
<summary>Reference answer</summary>

1. Fake training replaces exactly the gradient computation: loss is a constant function with no backpropagation, so it cannot expose gradient bugs, numeric overflow, or GPU-memory estimate errors. What it verifies is the "skeleton": argument passing, config taking effect, log format, exit codes, and error paths.
2. Users have to fix one thing, run once, fix the next, and restart repeatedly; worse, they may change the fifth thing before noticing the first is still wrong. Reporting all errors at once cuts the number of launches from N to 1 and makes the error output more complete and easier for scripts to parse.
3. `--lr -1` triggers a config validation failure, prints the field and reason, and exits with code 1; changing it back to a positive value passes validation, and the training loop ends normally with 0. This verifies "the exit code is the conclusion": you can tell whether the run succeeded without reading the logs.

</details>
