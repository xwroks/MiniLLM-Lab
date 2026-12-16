# MiniLLM-Lab Re-evaluation Report

> 🌐 Language / 语言: [简体中文](evaluation-report.md) · **English**

Date: 2026-09-23

> **Update (2026-10-26)**: this report is a re-evaluation snapshot from 2026-09-23, and the numbers in the body keep the scope of that time.
> Since then, a round of P0–P2 fixes, tutorial restructuring, and version alignment has been completed (see [CHANGELOG](../CHANGELOG.md));
> the Windows startup scripts have switched from PowerShell to native `.bat`.
> **Numbers that change over time, such as the current version and total test count, are no longer copied here**;
> rely on [`docs/v2/VERSION`](v2/VERSION) (tutorial version), `pyproject.toml` (code version), `CHANGELOG.md`, and the output of local `scripts\check.bat`
> as the source of truth — hard-coded numbers inevitably go stale.

> **Evaluation-scope boundary (added 2026-12-15)**: the built-in `MiniLLM-Lab evaluate` computes only
> training-process metrics such as loss, perplexity, DPO preference accuracy, and reward margin; it does not include task-level capability evaluations in math, code,
> physics, or similar domains. Acceptance of three-stage quality, runtime, and disk usage on the full real dataset is still incomplete;
> smoke results on a small real corpus do not substitute for that acceptance.

## Conclusion

The current version reaches an engineering baseline suitable for teaching, single-machine three-stage experiments, and local inference serving, with an overall score of **94/100**. Compared with the initial implementation, training, recovery, evaluation, generation, and serving are unified into one testable core; low-resource gains come from length bucketing, gradient checkpointing, dynamic compute-chunk degradation, and DPO reference score caching, not from reducing training correctness.

## Validation environment and evidence

- Windows, Python 3.14.7, PyTorch 2.11.0+cu128, Transformers 5.17.0.
- NVIDIA GeForce RTX 5070 Ti Laptop GPU, 11.94 GiB, BF16/TF32/SDPA available.
- `compileall` covers `llm_lab`, `core`, `pipeline`, `labs`, `experiments`, `tests`, and entry scripts.
- 19 test scripts and 66 checks all passed (baseline at the time), covering config, data, strategies, checkpoints, recovery, OOM, evaluation, generation, CLI, API/SSE, resource profiles, bucketing, DPO cache, benchmarks, and artifacts.
- The CPU synthetic end-to-end pipeline passed: training interruption, recovery, evaluation, generation, and non-streaming API.

## Measured resource results

Results come from `runs/benchmark-*.json`, representing only the current machine, the 26,350,080-parameter model, and 2 measured steps; they do not imply absolute throughput on other GPUs.

| profile | seq | micro/effective | AMP | checkpoint | tokens/s | peak allocated VRAM |
|---|---:|---:|---|---|---:|---:|
| minimal | 256 | 2/32 | BF16 | on | 4,590 | 527.5 MiB |
| balanced | 512 | 2/32 | BF16 | off | 15,201 | 832.7 MiB |

`minimal` reduces the peak through gradient recomputation, but throughput is clearly lower when this machine has plenty of VRAM; therefore the automatic profile chooses `throughput` on a GPU with about 12 GB, and users can still explicitly limit it to `minimal`. The 4 GB and 6–8 GB profiles pass synthetic hardware-decision tests but have not yet been measured on corresponding physical GPUs; compatibility targets cannot be presented as measured guarantees.

## Scores

| Dimension | Score | Evidence and deductions |
|---|---:|---|
| Architecture | 14/15 | Core layering and a single semantics are in place; teaching compatibility layers remain, with a small amount of duplicated assembly. |
| Correctness | 19/20 | Key boundaries and numerical equivalence are tested; three-stage quality acceptance on the full real dataset has not been completed. |
| Low-resource efficiency | 18/20 | AMP, SDPA, bucketing, checkpointing, compute-chunk degradation, and DPO caching are all in place; 4/8 GB physical cards have not been tested. |
| Reliability | 14/15 | Atomic checkpoint/report, strict fingerprints, bounded OOM retries, SSE cleanup; long-run training fault injection is still limited. |
| Testability | 10/10 | Pure decision functions, dependency injection, and the 66 automated checks at the time (see the note at the top for the current baseline). |
| Reproducibility | 8/8 | Full RNG recovery, data position, fingerprints, environment, Git state, and versioned artifacts. |
| Usability | 6/7 | Unified CLI, compatible old entry points, safe defaults; first-time data is still about 10 GB, and the service has no authentication. |
| Documentation | 5/5 | README, guide, FAQ, architecture, changelog, and this report are consistent. |
| **Total** | **94/100** | Suitable for release as a low-resource teaching and experimentation edition. |

## Real-data subset smoke acceptance (2026-12-15)

Scope: real corpus under `data/raw`, `training.dataset_size=miniature`, `model.size_preset=small` (about 26M parameters).
This is a **subset smoke test**, used to verify the three-stage path and resource scale on real data; it is not equivalent to three-stage quality acceptance on the full dataset.

Environment: Windows 11, Python 3.12.14, PyTorch 2.11.0+cu128, NVIDIA GeForce RTX 5070 Ti Laptop GPU
(11.94 GiB, driver 591.86), `profile=throughput`, bf16, TF32, gradient checkpointing off.

Data (`uv run MiniLLM-Lab prepare --offline`):

| Stage | Scanned | Valid | Train / validation | Longest token | Total tokens |
|---|---:|---:|---|---:|---:|
| pretrain | 10000 | 10000 | 9505 / 495 | 512 | 2,828,422 |
| sft | 5000 | 4988 (skipped 12) | 4744 / 244 | 512 | 1,532,761 |
| dpo | 1000 | 969 (skipped 31) | 929 / 40 | 512 | 410,066 |

`data/processed` has 21 files in total, 36.5 MB.

Training (each stage starts from scratch with `--no-resume`):

| Stage | micro × accumulation | Measured calibration | Update steps | Training time | Peak training VRAM | Final-step loss | padding |
|---|---:|---|---:|---:|---:|---:|---:|
| pretrain | 32 × 1 | yes | 894 | 173.4 s | 7.31 GiB | 1.6967 | 30.3% |
| sft | 32 × 1 | yes | 447 | 94.7 s | 7.31 GiB | 1.7669 | 54.9% |
| dpo | 16 × 2 | yes (two-model calibration) | 30 | 9.5 s | 7.16 GiB | 0.6951 | 67.0% |

Peak training VRAM is taken from `torch.cuda.max_memory_allocated()` during `Trainer.fit`, with peak statistics reset after
measured calibration, so it excludes the temporary peak of calibration probe batches. Per-update loss curves are recorded by
`train.progress` in `event_sink`, with 894 / 447 / 30 points respectively, and stored locally in
`runs/acceptance-baseline/` (that directory is ignored by `.gitignore` and not committed to the repository).
Curve summaries: pretrain 8.8788 → 1.6967 (lowest 1.4368), sft 1.8821 → 1.7669
(lowest 1.3737), dpo 0.6965 → 0.6951 (lowest 0.6844).

Evaluation (validation set):

- SFT: loss 1.7257, perplexity 5.616, 15,947.6 tokens/s, 35,756 tokens, 2.24 s, peak VRAM 135.8 MiB
- DPO: loss 0.6906, reward_margin 0.0056, preference_accuracy 0.625, 3,894 tokens, 3.28 s, peak VRAM 236.4 MiB

Artifacts: `checkpoints/{stage}_best.pth` is 100.5 MB each, and `checkpoints/{stage}_state/latest.pth` is 301.7 MB each.

Issues exposed and fixed in this round (2026-12-15):

1. The default DPO config OOMed on this machine: previously `runner.py` passed `model=None` for DPO and had no
   `custom_calibrate`, so `build_stage_plan` skipped measured calibration, and the theoretical micro_batch=64
   could not cover the chosen + rejected dual forward computation graph. A `calibrate_dpo_batch` has now been added
   (reference-model forward + two policy forwards + backward), injected by `runner.py` through
   `custom_calibrate`; with the default config, measured calibration gives micro_batch=16 (at 32 the projected
   peak is 13.85 GB, exceeding the 9.89 GB budget), 30 updates complete, and there is no longer any need to write
   `training.dpo.micro_batch_size` explicitly.
2. Automatic OOM rollback did not take effect: `Trainer` previously caught only `torch.cuda.OutOfMemoryError`,
   while PyTorch 2.11 on this machine raises `torch.AcceleratorError` (neither is a subclass of the other).
   `core.hardware.is_cuda_oom` has now been added to recognize `OutOfMemoryError`,
   `AcceleratorError`, and OOM `RuntimeError`s carrying CUDA wording uniformly, and it is used in
   `Trainer`, `run_with_oom_retries`, and `calibrate_micro_batch`; unit tests cover the
   `AcceleratorError` retry path and ensure that ordinary memory errors are not misclassified. No real
   OOM has occurred again since this fix, so this path is covered only by unit tests and rollback has not yet been re-measured on a physical GPU.
3. The DPO reference cache could not resume building after an interruption: `ReferenceLogProbCache.build` previously recomputed from the start after an interruption.
   It now flushes data per chunk and atomically records the `completed` offset; on restart it validates the format, compatibility fingerprint,
   sample count, offset, and temporary file size, continues from completed chunks when they match, and rebuilds from scratch otherwise.
   Unit tests cover resuming after interruption, rebuilding after a fingerprint change, and the cache-unloadable state; the format of a completed cache is unchanged.

DPO metrics are still weak: 1 epoch, 30 updates, lr 5e-7; the final training step had preference_accuracy 0.5,
the validation set 0.625, and reward_margin 0.0056; both the sample count and the number of update steps are too small to judge whether DPO is effective.

Not covered: the `standard` full-data profile, 4 GB / 8 GB physical cards, long-run fault injection, and task-level capability evaluation.

## Remaining issues

1. Real data has only completed the miniature subset smoke test (see the previous section); quality, runtime, and disk-usage acceptance for the full `standard` pretrain→SFT→DPO pipeline has not been executed.
2. HTTP has no authentication, rate-limit persistence, dynamic batching, or multi-model routing; it should only bind to the local machine by default.
3. Benchmarks are currently a short single-variable framework; hardware commitments can only be made after long-term baselines are established on 4 GB, 8 GB, and CPU physical machines.
4. Project-external config/data discovery for the released wheel still relies mainly on the source workspace; the most reliable current way to use it is `uv sync` in the project directory.

## Follow-up optimization order

1. Run three-stage acceptance on a fixed data subset on physical hardware at the 4 GB, 8 GB, and 12 GB tiers, and record quality, peak memory, and throughput into versioned baselines.
2. Add dynamic inference batching and optional API key/trusted-proxy configuration; keep local single-slot as the default.
3. Move the default config and tokenizer into package resources, and add isolated-directory tests after wheel installation.
4. Add long-run fault injection: full disk, process termination, corrupted index, and consecutive OOM.
