---
id: "08"
order: 8
title: Serving
subtitle: Turn a model into a callable interface
duration: 50
level: Beginner
objectives:
- Design a minimal inference API with a request contract, parameter validation, error codes, and health checks
- Use a concurrency gate to limit in-flight requests and return 429 when over the limit
- Verify API behavior with an in-process test client instead of manual curl
example: examples-en/step08_serve.py
commands:
- uv run python docs/build/examples-en/step08_serve.py
---

## What this step solves

A trained model is just a weight file that nobody else can use. To make it "callable," you need a service:

- How others describe a request (the contract);
- What comes back when parameters are invalid (validation and error codes);
- What happens when ten requests arrive at once (concurrency control);
- Is the service alive (health check)?

This step builds the **skeleton that can ship**, not a complete product: generation logic can start as a deterministic stand-in.

## Design: four concerns

| Concern | Approach | Criterion |
|---|---|---|
| Contract | Pydantic request/response models | Missing field or wrong type → 422 |
| Validation | Range constraints in the model layer | `temperature` outside 0–2 → 422 |
| Concurrency | Semaphore limits in-flight requests | Over limit → 429 |
| Health | `/health` returns status and version | 200 + JSON |

Two details that are easy to overlook:

1. **Error codes must distinguish "you are wrong" from "I am busy"**: parameter errors are 4xx (422), resource exhaustion is 429, and internal failures are 500. The client uses this to decide between "fix the parameters" and "wait and retry," instead of parsing error text.
2. **Health checks must not do heavy work**: they are called many times a minute and must not load the model or query a database each time.

## Concurrency: more threads is not faster

Inference is compute-bound; running too many requests at once just makes them fight for resources and slows every request. Use a semaphore for **admission**: process only when a slot is acquired; otherwise return 429 immediately and let the client back off.

This strategy is better than "queue forever": queueing lets latency grow without bound, and the client thinks the service is down; failing fast tells the client to retry.

## Generation logic can be a stand-in

Real inference loads a model, a tokenizer, and the KV cache. This step leaves that out and uses a deterministic function instead:

```python
def generate(prompt, max_tokens):
    return f"[demo] {prompt}"[: max_tokens * 4]
```

It lets the API layer be tested independently; when step 9 plugs in a model, the API contract does not change at all. **Define the contract first, then swap the implementation**: that is the usual order in serving.

## Implementation

```text
uv run python docs/build/examples-en/step08_serve.py
```

The example builds three endpoints with FastAPI and tests them in-process with `TestClient`:

- `GET /health` → 200, returns status and version;
- `POST /v1/chat/completions` → 200, returns text and usage;
- Invalid parameters (`temperature=3`) → 422;
- Slots full → 429;
- Unknown path → 404.

## Acceptance criteria

- [ ] A normal request returns 200, and the response includes generated text and token usage;
- [ ] Out-of-range `temperature` returns 422, not 500;
- [ ] When concurrency slots are full, requests return 429; after release, they return 200 again;
- [ ] `/health` responds without depending on model loading.

## Common mistakes

- **Returning 500 for parameter errors.** The client cannot distinguish "I wrote it wrong" from "the service is broken."
- **Queueing without bound.** Latency grows without limit, and eventually all requests time out together.
- **Loading the model inside the health check.** Liveness probes call it frequently and will drag the service down.
- **Writing generation logic inside the route function.** The API layer couples to the model, so swapping models requires changing routes.

## Self-check

- [ ] I can explain what 422, 429, and 500 each mean and how the client should react;
- [ ] I know why concurrency control should "fail fast" instead of "queue";
- [ ] I can cover the normal, invalid-parameter, and over-limit paths with the test client.

## Exercises

1. Why should parameter validation failures return 422 instead of 400? What is the semantic difference?
2. If the concurrency limit is set to 1, how does the service behave? When is that a reasonable choice?
3. Run `uv run python docs/build/examples-en/step08_serve.py`, change `MAX_INFLIGHT` from `2` to `1`, observe the return value of the over-limit case, and explain why "filling the slots" reproduces 429 reliably.

<details>
<summary>Reference answer</summary>

1. 400 means the request itself is malformed (cannot be parsed); 422 means it is well-formed but semantically invalid (an out-of-range value or a missing required business field). Distinguishing them tells the client whether to fix syntax or values; many frameworks return 422 by default for Pydantic validation failures.
2. Only one request is processed at a time; all others get 429. Suitable for: a single GPU, GPU memory that fits only one model copy, and low request volume with a deterministic latency requirement. Not suitable for high concurrency, because throughput is capped at 1 and clients must back off and retry.
3. After changing it to 1, the test first holds the only slot; any request then necessarily fails to acquire a slot and returns 429 reliably, and can acquire one again after release. This shows that 429 is triggered by "slot exhaustion," not "requests too fast," which makes the test reproducible.

</details>
