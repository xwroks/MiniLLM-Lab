<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v1/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# Training Console Phase 3: Complete Training Lifecycle Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Integrate Pretrain, SFT, DPO, safe pause/resume/termination, checkpoints, evaluation, benchmark, generation, and supervised inference service into the console.

**Architecture:** Existing core functions gain small explicit callback/control interfaces usable by both CLI and worker adapters. The supervisor remains the sole lifecycle authority; UI pages consume typed task and artifact APIs rather than invoking model code directly.

**Tech Stack:** Existing Python training/evaluation/inference stack, FastAPI control plane, React/TypeScript UI, pytest, Vitest, Playwright.

**Spec:** `docs/superpowers/specs/2026-09-23-training-console-design.md`

## Global Constraints

- Preserve existing CLI behavior and `/v1/chat/completions` semantics.
- Pause only after a complete optimizer/scaler/scheduler update, then atomically save checkpoint and exit.
- Do not duplicate training, evaluation, benchmark, generation, or serving logic in console modules.
- Keep one active GPU-heavy task and require explicit conflict resolution.
- Hard termination must be a separate confirmed action and report checkpoint recoverability.
- Current workspace is not a Git repository; do not initialize Git implicitly.

## Review Focus

- Pause requested during gradient accumulation must not save partial gradients as a resumable update; Task 1 pins this.
- Resume with an incompatible checkpoint must fail before mutating model state; Task 2 pins this.
- A serving worker that binds a busy port must fail cleanly without remaining `running`; Task 5 pins this.
- Generation cancellation must close iterators and release the GPU lease; Task 4 pins this.
- Deleting a checkpoint referenced by a paused task must be refused; Task 3 pins this.

---

### Task 1: Core training control point and structured progress events

**Files:**
- Create: `llm_lab/training/control.py`
- Modify: `llm_lab/training/trainer.py`
- Modify: `llm_lab/training/runner.py`
- Modify: `llm_lab/training/events.py`
- Modify: `tests/test_unified_trainer.py`
- Create: `tests/test_training_control.py`

**Interfaces:**
- Produces `TrainingControl.poll(state: TrainerState) -> ControlDecision`.
- Produces `ControlDecision = CONTINUE | PAUSE | TERMINATE` and exceptions `TrainingPaused(checkpoint)` / `TrainingTerminated(checkpoint)`.
- Extends `run_training_stage(..., event_sink=None, control=None)` without changing existing callers.

- [ ] **Step 1: Write failing update-boundary tests**

```python
def test_pause_during_accumulation_waits_for_complete_update(tiny_trainer):
    control = ScriptedControl([CONTINUE, PAUSE])
    trainer = tiny_trainer(accumulation_steps=2, control=control)
    with pytest.raises(TrainingPaused) as paused:
        trainer.fit()
    assert paused.value.state.micro_step == 0
    assert paused.value.state.update_step == 1
    assert checkpoint_contains_optimizer_scheduler_scaler(paused.value.checkpoint)


def test_progress_event_fires_after_committed_update(tiny_trainer):
    events = []
    tiny_trainer(event_sink=events.append).fit(max_updates=1)
    assert events[-1].name == "train.progress"
    assert events[-1].payload["update_step"] == 1
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/test_training_control.py tests/test_unified_trainer.py -v`

Expected: control interface is missing.

- [ ] **Step 3: Add the single safe control point**

Poll only after optimizer step, scaler update, scheduler step, `update_step += 1`, metric emission, and any scheduled checkpoint. On pause/terminate, force one complete checkpoint, emit its path, finish artifacts with `paused`/`interrupted`, then raise the typed exception. Never poll between micro-batches for a resumable pause.

```python
decision = self.control.poll(self.state)
if decision is not ControlDecision.CONTINUE:
    checkpoint = self._save_checkpoint(reason=decision.value)
    exception = TrainingPaused if decision is ControlDecision.PAUSE else TrainingTerminated
    raise exception(checkpoint=checkpoint, state=self.state)
```

- [ ] **Step 4: Run training tests and regression suite**

Run: `uv run pytest tests/test_training_control.py tests/test_unified_trainer.py tests/test_checkpoint_manager.py -v`

Expected: all pass and existing uninterrupted training remains numerically equivalent.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(training): add safe external controls`.

### Task 2: Train TaskSpec, worker adapter, pause/resume, and termination

**Files:**
- Modify: `llm_lab/console/domain/models.py`
- Create: `llm_lab/console/workers/train.py`
- Modify: `llm_lab/console/workers/runner.py`
- Modify: `llm_lab/console/supervisor/processes.py`
- Create: `tests/console/test_training_worker.py`

**Interfaces:**
- Adds `TrainTaskSpec` with type discriminator `train.pretrain|train.sft|train.dpo`, config alias, profile, output alias, resume checkpoint ID.
- Produces worker result statuses `completed`, `paused`, `terminated`, `failed` and checkpoint metadata.

- [ ] **Step 1: Write failing worker lifecycle tests**

```python
def test_training_worker_maps_pause_to_paused_result(fake_training, attempt_dir):
    fake_training.side_effect = TrainingPaused(
        checkpoint=Path("runs/x/checkpoint.pt"), state=TrainerState(update_step=3)
    )
    result = run_train_worker(train_spec(), attempt_dir)
    assert result.status == "paused"
    assert result.recoverable is True


def test_incompatible_resume_fails_before_fit(fake_checkpoint_loader, fake_trainer):
    fake_checkpoint_loader.side_effect = ValueError("checkpoint 不兼容")
    result = run_train_worker(train_spec(resume_checkpoint_id="bad"), attempt_dir())
    assert result.status == "failed"
    fake_trainer.fit.assert_not_called()
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_training_worker.py -v`

Expected: training worker adapter missing.

- [ ] **Step 3: Implement adapter and supervisor actions**

Translate control-file revisions to `TrainingControl`. `pause` moves task to `pausing`; a paused worker result moves it to `paused`. `resume` creates a new attempt with the exact indexed checkpoint and moves through `resuming`. Graceful terminate uses the same boundary protocol. Add a distinct `force_terminate` action that kills the verified process tree after explicit API confirmation.

- [ ] **Step 4: Run worker and state tests**

Run: `uv run pytest tests/console/test_training_worker.py tests/console/test_process_supervisor.py tests/console/test_task_domain.py -v`

Expected: all lifecycle paths pass.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console): control training lifecycle`.

### Task 3: Checkpoint and artifact index APIs

**Files:**
- Create: `llm_lab/console/artifacts/indexer.py`
- Create: `llm_lab/console/api/checkpoints.py`
- Create: `llm_lab/console/api/artifacts.py`
- Create: `tests/console/test_artifact_index.py`
- Create: `tests/console/test_checkpoint_api.py`

**Interfaces:**
- Produces `ArtifactIndexer.scan()`, `CheckpointRecord`, `/checkpoints`, `/checkpoints/{id}/validate`, `/artifacts`, and bounded `/artifacts/{id}/content`.

- [ ] **Step 1: Write failing artifact safety tests**

```python
def test_checkpoint_referenced_by_paused_task_cannot_be_deleted(auth_client, paused_task):
    response = auth_client.delete(
        f"/api/console/v1/checkpoints/{paused_task.checkpoint_id}", json={"confirmation": "delete"}
    )
    assert response.status_code == 409
    assert response.json()["code"] == "checkpoint_in_use"


def test_artifact_content_rejects_unknown_media_type(auth_client, indexed_binary):
    response = auth_client.get(f"/api/console/v1/artifacts/{indexed_binary.id}/content")
    assert response.status_code == 415
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_artifact_index.py tests/console/test_checkpoint_api.py -v`

Expected: artifact modules missing.

- [ ] **Step 3: Implement safe indexing and deletion**

Index known JSON, JSONL, CSV, text logs, and checkpoint metadata without deserializing arbitrary pickle in the control plane. Validate checkpoint via a short isolated worker. Deletion requires exact ID, confirmation payload, path policy, no active reference, and audit event; move to a project-local trash directory before later purge so immediate recovery is possible.

- [ ] **Step 4: Run artifact tests**

Run: `uv run pytest tests/console/test_artifact_index.py tests/console/test_checkpoint_api.py -v`

Expected: all pass.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console): index checkpoints and artifacts`.

### Task 4: Evaluation, benchmark, and generation task adapters

**Files:**
- Modify: `llm_lab/console/domain/models.py`
- Create: `llm_lab/console/workers/evaluate.py`
- Create: `llm_lab/console/workers/benchmark.py`
- Create: `llm_lab/console/workers/generate.py`
- Modify: `llm_lab/console/workers/runner.py`
- Create: `tests/console/test_model_task_workers.py`

**Interfaces:**
- Adds `EvaluateTaskSpec`, `BenchmarkTaskSpec`, and `GenerateTaskSpec`.
- Produces structured result/event payloads using existing `Evaluator`, `run_benchmark`, and `GenerationEngine`.

- [ ] **Step 1: Write failing adapter tests**

```python
def test_generate_cancel_closes_iterator_and_returns_lease(fake_engine, worker_context):
    iterator = ClosableIterator(["a", "b"])
    fake_engine.stream.return_value = iterator
    worker_context.control.request_terminate_after_event(1)
    result = run_generate(generate_spec(), worker_context)
    assert iterator.closed
    assert worker_context.lease_released
    assert result.status == "terminated"


def test_benchmark_rejects_cuda_only_without_cuda(worker_context):
    result = run_benchmark_worker(benchmark_spec(cuda_only=True), worker_context.no_cuda())
    assert result.status == "failed"
    assert result.error_code == "cuda_unavailable"
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_model_task_workers.py -v`

Expected: adapters missing.

- [ ] **Step 3: Implement adapters without copying core algorithms**

Convert specs to existing Python calls; emit validated `evaluation.*`, `benchmark.*`, and generation chunk/result events. Close generation iterators in `finally`; write large samples to artifacts and send only bounded previews in events.

- [ ] **Step 4: Run adapter tests**

Run: `uv run pytest tests/console/test_model_task_workers.py tests/test_evaluator.py tests/test_generation_engine.py tests/test_benchmark_schema.py -v`

Expected: all pass.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console): add evaluation benchmark generation tasks`.

### Task 5: Supervised inference-service task

**Files:**
- Modify: `llm_lab/console/domain/models.py`
- Create: `llm_lab/console/workers/serve.py`
- Create: `llm_lab/console/api/services.py`
- Create: `tests/console/test_serve_worker.py`
- Create: `tests/console/test_service_api.py`

**Interfaces:**
- Adds `ServeTaskSpec(checkpoint_id, host="127.0.0.1", port, max_concurrency)`.
- Produces service health and stop APIs while preserving `/v1/chat/completions` inside the supervised child.

- [ ] **Step 1: Write failing service tests**

```python
def test_busy_port_fails_without_running_state(serve_runner, occupied_port):
    result = serve_runner.start(serve_spec(port=occupied_port))
    assert result.status == "failed"
    assert result.error_code == "port_in_use"
    assert not result.child_alive


def test_serve_spec_rejects_non_loopback_host():
    with pytest.raises(ValidationError):
        ServeTaskSpec(type="serve", checkpoint_id="cp", host="0.0.0.0", port=8998)
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_serve_worker.py tests/console/test_service_api.py -v`

Expected: serve adapter missing.

- [ ] **Step 3: Implement child readiness and shutdown protocol**

Preflight-bind the requested loopback port, start the existing server in a worker child, poll `/health` until deadline, emit `serve.health`, and only then mark running. Stop via supervisor signal with timeout and verified process-tree cleanup. Never proxy arbitrary external URLs.

- [ ] **Step 4: Run service and API regressions**

Run: `uv run pytest tests/console/test_serve_worker.py tests/console/test_service_api.py tests/test_api.py tests/test_api_streaming.py -v`

Expected: all pass.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console): supervise inference service`.

### Task 6: Training, checkpoint, evaluation, playground, service, and benchmark UI

**Files:**
- Create: `console/src/features/training/TrainingPage.tsx`
- Create: `console/src/features/training/TrainingForm.tsx`
- Create: `console/src/features/training/TrainingCharts.tsx`
- Create: `console/src/features/checkpoints/CheckpointPage.tsx`
- Create: `console/src/features/evaluation/EvaluationPage.tsx`
- Create: `console/src/features/playground/PlaygroundPage.tsx`
- Create: `console/src/features/services/ServicePage.tsx`
- Create: `console/src/features/benchmark/BenchmarkPage.tsx`
- Create: `console/src/features/lifecycle/lifecycle.test.tsx`

**Interfaces:**
- Consumes Phase 3 task/checkpoint/service APIs.
- Produces all lifecycle pages and shared `TaskLaunchReview` dependency/resource summary.

- [ ] **Step 1: Write failing UI lifecycle tests**

```ts
it("labels pausing separately from paused", () => {
  render(<TrainingStatus task={task({ state: "pausing" })} />);
  expect(screen.getByText("正在安全暂停，等待更新边界并保存 checkpoint")).toBeVisible();
});

it("requires second confirmation for hard termination", async () => {
  renderTrainingTask(task({ state: "pausing", allowed_actions: ["force_terminate"] }));
  await user.click(screen.getByRole("button", { name: "强制终止" }));
  expect(screen.getByRole("dialog", { name: "可能丢失当前未保存进度" })).toBeVisible();
  expect(api.act).not.toHaveBeenCalled();
});
```

- [ ] **Step 2: Run and confirm failure**

Run: `npm run test:run -- src/features/lifecycle`

Expected: lifecycle views missing.

- [ ] **Step 3: Implement pages with shared task primitives**

Use ECharts for loss/eval-loss/LR/tokens-per-second series with stable cross-theme colors and bounded points. Training form shows upstream checkpoint/data/config compatibility before creation. Playground streams bounded text and exposes usage/latency. Service page shows loopback URL and copyable request example.

- [ ] **Step 4: Run frontend verification**

Run: `npm run test:run && npm run typecheck && npm run build`

Expected: all pass.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console-ui): add complete model lifecycle`.

### Task 7: CPU end-to-end lifecycle acceptance

**Files:**
- Create: `tests/console/test_console_lifecycle_e2e.py`
- Create: `console/e2e/training-lifecycle.spec.ts`

**Interfaces:**
- Validates all Phase 3 interfaces as a working system.

- [ ] **Step 1: Write the backend end-to-end test**

```python
def test_tiny_cpu_pause_restart_resume_evaluate_generate(console_harness):
    train = console_harness.create_tiny_train(max_updates=3)
    console_harness.wait_for_update(train, 1)
    paused = console_harness.action(train, "pause").wait_for("paused")
    console_harness.restart_control_plane()
    completed = console_harness.action(paused, "resume").wait_for("completed")
    assert completed.summary["update_step"] == 3
    assert console_harness.evaluate(completed).status == "completed"
    assert console_harness.generate(completed, "你好").status == "completed"
```

- [ ] **Step 2: Run and confirm the first incomplete integration**

Run: `uv run pytest tests/console/test_console_lifecycle_e2e.py -v`

Expected: fail at the first missing wiring point, not hang.

- [ ] **Step 3: Wire only the missing integration seams**

Add deterministic timeouts, temporary roots, ephemeral ports, and a tiny in-memory-compatible dataset fixture. Do not add test-only state transitions or bypass resource leases.

- [ ] **Step 4: Run complete Phase 3 verification**

Run: `uv run pytest -q`

Run: `npm run test:run && npm run e2e && npm run build` from `console/`.

Expected: all Python/frontend/E2E tests pass; no worker remains after tests.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `test(console): cover full cpu lifecycle`.

## Phase 3 Exit Criteria

- All approved lifecycle functions are available through typed tasks and Web pages.
- Pause/resume is checkpoint-correct; graceful and forced termination have distinct audited semantics.
- Checkpoint protection, busy service ports, cancellation cleanup, and incompatible resume have passing tests.
- Existing CLI and Chat Completions regression tests remain green.
