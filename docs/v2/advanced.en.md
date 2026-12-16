> 🌐 Language / 语言: [简体中文](advanced.md) · **English**

> This page is a **reading-oriented set of elective topics plus three CPU toy simulation labs**, not production features. The current MiniLLM-Lab main track is single-GPU, text-only SFT/DPO; it has no DDP/FSDP, vision encoder, or RLVR implementation. The toy labs demonstrate mechanisms only; real versions require additional hardware and data.
>
> The elective topics are not required reading for the main track. Get attention, the training loop, and evaluation working end to end first, then pick one direction to go deeper into; the six directions here each address problems at a different layer.

## 1. Distributed training

A single-GPU tutorial keeps the model, data, and optimizer on one GPU; training real large models requires splitting them apart.

- **DDP**: One model replica per GPU; during backward, gradients are all-reduced, followed by the same update; it fits when the model fits on a single GPU and only the data volume is too large.
- **FSDP / ZeRO**: Shard parameters, gradients, and optimizer states across multiple GPUs; ZeRO stages 1/2/3 shard optimizer states, gradients, and parameters, respectively.
- **Global batch**: `micro_batch × grad_accum × data_parallel`; when you change the degree of parallelism, the learning rate and warmup usually need to be recalibrated for the global batch.
- **Failure surfaces**: cross-node communication, checkpoint shard aggregation, data-shard consistency, and ranks falling out of sync.

[Chapter 39](site/en/ch34.html#ch34) explicitly lists multi-machine distributed training as a non-goal for MiniLLM-Lab. This is a scope choice, not missing content: get data, training, and recovery working on a single GPU first, then talk about scaling.

## 2. Multimodality

Multimodality is not as simple as "stuffing an image into the prompt." The minimal pipeline is usually:

```text
image encoder (ViT/CNN) → projection layer → aligned with text tokens → unified Transformer
```

Key questions:

- **Alignment**: image vectors and text vectors live in different spaces, so a projection layer and paired data are needed for training;
- **Data**: image–text pairs, OCR, video frames, and audio transcripts; quality and licensing issues are more complex than for text-only data;
- **Evaluation**: visual question answering, OCR, chart understanding, and cross-modal retrieval cannot be replaced by text benchmarks;
- **Cost**: high-resolution images produce many visual tokens, sharply increasing long-context and GPU memory pressure.

The tutorial's main track covers text only; [Chapter 30](site/en/ch25.html#ch25) offers a sense of direction, while real multimodal experiments require additional data and encoders.

## 3. Reasoning models and test-time compute

Letting a model "think for a while longer" is a capability path independent of parameter scale:

- **Chain of Thought (CoT)**: generate intermediate steps before giving the answer; helpful for math, planning, and multi-hop reasoning;
- **Verifier**: score or rerank candidate answers, trading more inference time for accuracy;
- **RLVR**: reinforcement learning with verifiable rewards (whether the answer is right, whether the code passes tests);
- **pass@k and cost**: sample k times and take the best; accuracy rises, but latency and cost rise too; a report must give both k and the cost;
- **Limits**: reasoning chains may look plausible but reach the wrong conclusion; verifiable rewards cover only tasks that a program can judge.

For a single-GPU project, get SFT/DPO and evaluation right first; reasoning models are a frontier elective, not something you can reproduce by asking a small model to "think a few more steps."

## 4. Structured output and constrained decoding

Getting a model to reliably output JSON, function parameters, or tables cannot rely on a prompt like "please output JSON" alone. Three layers are commonly used:

1. **Schema constraints**: use JSON Schema to define types, enums, required fields, and ranges;
2. **Constrained decoding**: at each token position, mask candidates that violate the grammar (JSON syntax, enum values);
3. **Post-hoc validation and retry**: if parsing fails, return 422 or retry; do not write bad JSON into downstream systems.

Parameter validation for tool calling should reuse the same schema. The prompt is responsible for "what to do," while the schema and validation are responsible for "what is allowed"; with prompt constraints alone, a model can still go out of bounds after prompt injection.

## 5. Agent memory and MCP

Single-turn tool calling only answers "what to do in this step"; long tasks also need memory and tool discovery:

- **Working memory**: the current task's goal, completed steps, and failure reasons, kept in a controlled context;
- **Long-term memory**: user preferences, past conclusions, and document indexes; deduplicate, tag, and set expiration before writing;
- **MCP**: expose tools and data sources through a unified protocol; discovering a tool is not authorization, and it must still go through allowlists, schemas, and permission checks;
- **Memory risks**: wrong memories get amplified repeatedly; you must be able to delete, audit, and distinguish "facts" from "model guesses."

The controlled loop in [Chapter 34](site/en/ch29.html#ch29) is the foundation: bounded tools, verifiable actions, and the ability to stop. Memory and MCP only add state and discovery to this loop; they cannot bypass termination conditions.

## 6. Observability, SLOs, and cost

Once a service is live, "it can answer" is not enough; you also need to know "how slow, how expensive, and where it goes wrong."

- **Tracing**: record the latency and result of each step: request, retrieval, tool call, generation, and guardrail;
- **SLOs**: time to first token, end-to-end latency, error rate, and availability; set targets separately for different endpoints;
- **Cost**: input/output tokens, cache hit rate, GPU utilization, and cost per thousand requests;
- **Sampling and alerting**: logs cannot all be kept forever; sample by error rate, latency quantiles, and cost budget.

Without these metrics, capacity planning is guesswork; with them, you can decide whether to add machines, change the batch size, or shorten the context.

## Runnable elective labs (CPU toys)

The three scripts below use synthetic data, fixed seeds, and CPU by default; they do not load real images, multi-GPU communication, or an LLM. They are teaching simulations, not production modules.

| Script | What you will observe | Boundary |
|---|---|---|
| `uv run python experiments/electives/06_distributed_toy.py` | Two workers' averaged gradients equal the full-batch gradient; parameter-sharding arithmetic | Does not start `torch.distributed`; not real DDP/FSDP |
| `uv run python experiments/electives/07_multimodal_toy.py` | After training a projection layer on synthetic image features and text vectors, class retrieval accuracy rises | Not ViT/CLIP; uses no real image data |
| `uv run python experiments/electives/08_reasoning_toy.py` | best-of-k rises with the number of samples, and call cost rises too; majority vote can be led astray by consistent errors | Not an LLM; does not train a policy or reward model |

The three scripts depend only on `torch` or the standard library; see `experiments/electives/README.md` in the repository for details.

## Elective learning order

1. First complete main-track Chapters 23–27 and data/evaluation;
2. For applications, read structured output, Agent memory, and observability first;
3. For systems, read distributed training, SLOs, and cost first;
4. For research/frontiers, then read multimodality and reasoning models, and validate them on real tasks at a small scale.

Elective content is not part of main-track assessment; its value is showing you what lies beyond the main track and where the costs land.
