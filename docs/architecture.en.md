# MiniLLM-Lab System Architecture

> 🌐 Language / 语言: [简体中文](architecture.md) · **English**

## Design goals

The system treats "single machine, single GPU, low resources first" as its default constraint: one core simultaneously serves teaching scripts, three-stage training, evaluation, the CLI, and HTTP; every optimization can be turned off, and when resources run short the system first reduces compute chunks and enables recomputation and caching rather than changing the training objective.

## Layers

```text
React/TypeScript Console ─ FastAPI Control Plane ─ SQLite/Event Index
                              │
                    ProcessSupervisor / Worker
                              │
CLI / Legacy compatibility scripts / Chat Completions API
                 │
        GenerationEngine / Evaluator
                 │
 Trainer ─ StageStrategy ─ CheckpointManager
    │          │                 │
 RuntimePlan   DataManifest      RunArtifacts
    │          │
 HardwareProfile ─ MemmapDataset ─ LengthBucketBatchSampler
                         │
                  DPO Reference Cache
```

- `core.config_schema`: typed config, cross-field validation, and canonical fingerprints (the single source of truth).
- `core.hardware`: hardware probing, precision selection, and measured calibration — the infrastructure of the training kernel.
- `llm_lab.config`: re-export layer for typed config, keeping existing import paths working.
- `llm_lab.model`: Transformer architecture and tokenizer resources (the only model implementation in the project).
- `llm_lab.runtime`: pure decisions for the `minimal`, `balanced`, and `throughput` profiles; priority is fixed as explicit user values, then profile defaults, then automatic hardware values.
- `llm_lab.data`: versioned manifests, memmap datasets, actual lengths, and deterministic bucketing.
- `llm_lab.training`: training kernel, unified state machine, stage strategies, full checkpoints, OOM compute-chunk degradation, DPO reference cache, and run artifacts.
- `llm_lab.evaluation`: evaluator weighted by effective tokens/samples and repeatable resource benchmarks.
- `llm_lab.inference`: context budget, KV-cache generation, real token-by-token streaming output, and usage semantics.
- `llm_lab.api`: strict request models, single-slot default concurrency, SSE cleanup, and secure local defaults.
- `pipeline.*`: training entry-point script layer; it only parses arguments and calls into the core, and no longer owns a second set of training or inference semantics.
- `llm_lab.console`: local-only control plane, explicit task state machine, independent worker, ten-second telemetry aggregation, alerts, and restart-evidence reconciliation; the idle control plane does not import PyTorch.

Package dependencies are strictly one-way, `core ← llm_lab ← pipeline`, guarded by `tests/test_package_layers.py`.

## Key invariants

1. If any fingerprint of the config, tokenizer, data, or stage does not match, the checkpoint or DPO cache refuses to be reused.
2. Checkpoints are written atomically at update boundaries and contain the model, optimizer, scheduler, scaler, data position, and all RNG state.
3. Length bucketing visits every sample exactly once per epoch; resumption uses the same seed, epoch, and batch index.
4. OOM retries start from the latest recovery point and shrink the physical compute chunk step by step; the logical batch and loss weighting stay unchanged.
5. Context is trimmed only by whole messages; if the required messages still exceed the limit, it fails explicitly.
6. The non-streaming and streaming service paths are both governed by the same semaphore; cancellation or an exception always closes the generator and releases the slot.

## Low-resource profiles

| Profile | Suggested context cap | Checkpointing preference | Calibrated batch cap | Default target effective batch |
|---|---:|---|---:|---:|
| minimal | 256 | on | 4 | 16 |
| balanced | 512 | auto | 32 | 32 |
| throughput | 1024 | off | 128 | 64 |

Profiles only provide default policies; they do not modify the model's layer count, hidden dimension, or training objective. Explicit non-`auto` values in `user_config.yaml` always take precedence.

> Note: the "suggested context cap" is used for context trimming and profile recommendations in `benchmark`; training actually uses `training.<stage>.seq_len`, and profiles never silently rewrite it. The "default target effective batch" takes effect only when no explicit setting is given; a value written in `user_config.yaml` overrides the profile default. For DPO, `reference_mode=auto` computes and saves float32 log-probs on the first run; after that, training no longer keeps the reference model resident.

## Compatibility boundary

`python -m pipeline.train.pretrain|sft|dpo` still works, but new features focus on `python -m llm_lab.cli` or the installed `MiniLLM-Lab` command. HTTP implements only the text subset of Chat Completions and does not include authentication, tool calling, images, audio, or multi-model routing.

`llm_lab.config` remains available as a compatibility layer, but the single source of truth for config types is `core.config_schema`; new code should import from the latter directly.
