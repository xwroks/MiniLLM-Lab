---
id: "09"
order: 9
title: Control plane
subtitle: Task state, admission, and reconciliation
duration: 50
level: Beginner
objectives:
- Define a task state machine, explain which transitions must be rejected, and why an intermediate state is needed
- Use idempotency keys and resource admission to handle duplicate submissions and excess concurrency
- Use reconciliation to handle process crashes, deciding whether to adopt or mark, and balance the books
example: examples-en/step09_control.py
commands:
- uv run python docs/build/examples-en/step09_control.py
---

## What this step solves

The first eight steps are all single-run logic: training, recovery, evaluation, serving. A real system must also answer:

- Who is running? Which step are they on? Can it be paused?
- If the user double-clicks, do two training processes start?
- After the console restarts, does that "running" task still count?

These are not model problems; they are **control-plane** problems. The control plane manages "tasks," not "compute."

## Design: five questions that must be answered

| Question | Mechanism | Criterion |
|---|---|---|
| What state is it in now? | Explicit state machine | Illegal transitions raise errors instead of "best effort" |
| What can it do? | Action table (pause/resume/cancel) | A queued task cannot be paused |
| The same task submitted twice | Idempotency key | Only one task is created |
| How many can run at once? | Resource admission | Tasks over the limit stay in the queue |
| What if a process crashes? | Reconciliation | An expired heartbeat marks it interrupted and frees the slot |

### Why an intermediate state

`pausing` is not redundant: between "pause requested" and "actually stopped," the worker must still save a checkpoint. Jumping from `running` straight to `paused` makes "stopping" unobservable, and after a restart you cannot tell whether "it stopped" or "it is still writing to disk."

### Reconciliation: mark rather than guess

After a console restart, you see a pile of `running` tasks. Are they really alive? Decide conservatively:

- A fresh heartbeat and a matching pid and process identity → **adopt**;
- Otherwise → mark `interrupted` and free the slot.

A wrong guess costs two processes writing the same checkpoint, which is far worse than "accidentally killing a live task."

### Idempotency: not just for double clicks

Network retries, frontend double-clicks, and resubmits after refresh all make the same request arrive twice. Without an idempotency key, two training processes fight over the same GPU. The idempotency key is the single definition of the "submit" action.

## Implementation

```text
uv run python docs/build/examples-en/step09_control.py
```

The example implements a minimal control plane:

1. Submit three tasks (limit 2) → two running, one queued;
2. Resubmit the first → still the same task;
3. Pause a queued task → rejected;
4. Pause a running task and resume it → `update_step` continues;
5. Heartbeat expires → reconciliation marks it interrupted and frees the slot;
6. Read events from a cursor → nothing lost, nothing duplicated.

## Acceptance criteria

- [ ] Two submissions with the same idempotency key create only one task;
- [ ] Tasks beyond the concurrency limit stay queued;
- [ ] Illegal transitions (pausing while queued) are rejected;
- [ ] An expired heartbeat is marked interrupted, and a queued task is started;
- [ ] Replaying events from a cursor loses nothing and duplicates nothing.

## Common mistakes

- **Assigning the state field directly.** Bypassing the state machine lets a `completed` task be changed back to `running`.
- **No idempotency key.** Retries create duplicate tasks, and two processes fight over the same GPU.
- **Guessing that a task is still alive during reconciliation.** A wrong guess puts two processes on the same checkpoint.
- **Pause sends a signal without waiting for acknowledgment.** The worker is killed while still writing and leaves a half-written file.

## Self-check

- [ ] I can draw the state machine and name at least two illegal transitions;
- [ ] I can explain which problem idempotency keys, admission, and reconciliation each solve;
- [ ] I know why reconciliation is conservative (marking before adopting).

## Exercises

1. Why does the state machine separate "user actions" from "internal progress"? What goes wrong if they share one table?
2. If reconciliation looks only at the pid and not process identity, what situation can it wrongly adopt?
3. Run `uv run python docs/build/examples-en/step09_control.py`, change `MAX_ACTIVE` from `2` to `1`, observe the state distribution and event count of the three tasks, and explain why two tasks end up in the queue.

<details>
<summary>Reference answer</summary>

1. User actions are externally triggerable and need auditing (pause, resume, cancel); internal progress is completed by the scheduler after reconciliation/admission (preparing → running). One shared table would let any caller "simulate internal progress," writing queued directly to running and bypassing admission and resource leases.
2. Pids are reused by the operating system. After an old task crashes, its pid may already belong to an unrelated process; adopting based only on pid liveness makes the console treat someone else's process as its own task and even send it control signals. So also compare the process identity generated at startup (a marker).
3. With the limit set to 1, only the first task is running and the other two stay queued; the event stream has two extra `task.queued` events with no matching `task.running`. This shows that admission releases tasks one by one based on the current active count, not as a batch.

</details>
