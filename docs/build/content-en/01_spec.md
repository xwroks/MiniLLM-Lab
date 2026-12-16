---
id: "01"
order: 1
title: Requirements and boundaries
subtitle: Decide what to build, and what not to build
duration: 35
level: Beginner
objectives:
- Write the four types of requirements for a training platform (users, scenarios, non-goals, acceptance criteria)
- Spot scope creep that sounds reasonable but would sink the project, and write it into the non-goals
- Turn requirements into checkable acceptance criteria instead of adjectives
example: examples-en/step01_spec.py
commands:
- uv run python docs/build/examples-en/step01_spec.py
---

## What this step solves

Before writing the first line of code, answer one question: **Who is this platform for, and what problem does it solve?**

Without an answer, every later technical choice turns into an argument: should we support multiple machines? Should we build a Web UI? Should we integrate Hugging Face? These questions have no right or wrong answer, only whether they serve the requirements.

The output of this step is a one-page **requirements card**: users, scenarios, non-goals, and acceptance criteria. It does not need to be long, but every item must be verifiable.

## Design: four boxes

| Box | What to write | Counterexample |
|---|---|---|
| **Users** | Who exactly, and what background they have | "Everyone" |
| **Scenarios** | On what machine, for how long, and what is produced | "Train large models" |
| **Non-goals** | What is explicitly out of scope | (blank) |
| **Acceptance** | Executable, decidable criteria | "Good performance" |

Take the system this course builds as an example:

- **Users**: developers and students who know Python, understand a little PyTorch, but have never built a training platform;
- **Scenarios**: a single machine, one consumer GPU (or a CPU fallback), finishing one three-stage training run within a few hours;
- **Non-goals**: multi-machine distribution, multi-tenancy, cloud-native deployment, automatic hyperparameter search;
- **Acceptance**: one command prepares the data, one command trains, training resumes after an interruption, one command starts the service, and failures return a non-zero exit code.

**Non-goals are the most easily overlooked and most valuable box.** Write down "no multi-machine support," and you will not need interfaces for distributed locks, parameter servers, or cross-node communication later; the saved complexity turns directly into readability.

## Turn adjectives into criteria

"Stable," "fast," and "easy to use" are not acceptance criteria, because they cannot be judged true or false. Rewrite them:

| Adjective | Executable criterion |
|---|---|
| Stable | Resume after an interruption; loss matches the uninterrupted run step by step (difference &lt; 1e-6) |
| Fast | micro batch ≥ 4 on an 8GB GPU; throughput ≥ a baseline |
| Easy to use | First run needs only two commands; failures give an actionable next step |
| Maintainable | Adding a config option changes only one place, and a test guards it |

A criterion must be **reproducible by someone else**: given the same input, they reach the same conclusion. Otherwise it is just a wish.

## What the requirements card looks like

One page is enough; the key is that every box can be challenged:

```text
Users:     Python basics, a little PyTorch, no training-platform experience
Scenario:  single machine / one 8GB GPU or CPU / three-stage run in a few hours
Non-goals: multi-machine, multi-tenant, cloud-native, automatic hyperparameter tuning
Acceptance:
  1) One command prepares the data; a missing file gives a non-zero exit code
  2) After resuming from an interruption, loss matches an uninterrupted run step by step (< 1e-6)
  3) On OOM, the micro batch is halved while the logical batch stays the same, retrying at most 3 times
```

After writing it, run a reverse test: imagine any new feature (say, "support multiple GPUs") and use the requirements card to decide whether it belongs. If you cannot decide, the card is missing something, usually non-goals.

## Requirements are not written in one pass

The requirements card will change, but it must change **explicitly**: ask three questions on every change. Which user does it serve? What does it crowd out? Do the acceptance criteria need to change too?

The danger is not that "requirements changed" but that "requirements changed quietly": a branch appears in the code that nobody remembers adding, a switch appears in the config that nobody uses. Both are products of skipping the requirements card, and they turn into maintenance cost.

## Implementation

```text
uv run python docs/build/examples-en/step01_spec.py
```

The script encodes the requirements card as data (`SPEC`) and does three things: checks that none of the four boxes is empty, checks that every acceptance criterion contains a decidable component, and prints it as a table. It is not "writing documentation"; it demonstrates that **requirements can also be checkable objects**.

## Acceptance criteria

- [ ] State which of this project's four requirement areas is **not** served;
- [ ] Write at least three "adjective → criterion" rewrites;
- [ ] Run `step01_spec.py` and explain the three things it checks.

## Common mistakes

- **Leaving "non-goals" blank.** With no non-goals, anything can be added by default, and scope keeps growing.
- **Writing acceptance criteria as adjectives.** "Stable" and "efficient" cannot be judged, so acceptance ends up based on gut feeling.
- **Writing users as "everyone."** The vaguer the audience, the more likely the product becomes a muddle.
- **Writing every requirement at once.** The first version only needs to cover the main path; add the rest when you actually need it.

## Self-check

- [ ] I can say in one sentence who this platform is for and what problem it solves;
- [ ] I can list three non-goals and explain what complexity each one saves;
- [ ] Every acceptance criterion I write can be reproduced by someone else with the same steps.

## Exercises

1. If "support multi-machine distributed training" is added to the requirements, what new problems does it bring along? List at least three.
2. Rewrite "training should be stable" as two executable acceptance criteria.
3. Run `uv run python docs/build/examples-en/step01_spec.py`, clear `NON_GOALS`, and run it again. Observe where the script refuses to continue and explain why non-goals are required.

<details>
<summary>Reference answer</summary>

1. At least: cross-node communication and fault tolerance (what happens when a node dies), data sharding and consistency, converting between global batch size and learning rate, distributed aggregation of checkpoints, and debugging cost (it cannot be reproduced locally). All of these feed back into interface decisions that could otherwise be simple.
2. For example: (1) after training is interrupted, resume from the latest checkpoint and the loss sequence matches an uninterrupted run step by step (difference &lt; 1e-6); (2) on OOM, automatically reduce the micro batch while keeping the logical batch unchanged, retry at most 3 times, and exit with a non-zero code if retries are exhausted.
3. The script prints the missing required section and exits with a non-zero code (or refuses to produce the requirements card). Non-goals are the scope boundary; without them you cannot decide whether a new feature belongs, and the requirements card degenerates into a wish list.

</details>
