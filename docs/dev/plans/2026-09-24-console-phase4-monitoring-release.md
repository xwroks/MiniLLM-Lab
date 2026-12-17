<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v1/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# Training Console Phase 4: Monitoring and Release Hardening Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add full host/GPU/process/service monitoring, actionable alerts, restart reconciliation, accessibility hardening, packaging, documentation, and final resource/correctness acceptance.

**Architecture:** Telemetry samplers run independently from workers and publish normalized samples into a bounded in-memory window with 10-second SQLite rollups. A reconciliation service proves process identity and artifact state after restart; alert rules consume telemetry/events without controlling training directly.

**Tech Stack:** Python stdlib, optional NVML provider, SQLite, FastAPI, React/TypeScript, ECharts, pytest, Vitest, Playwright.

**Spec:** `docs/superpowers/specs/2026-09-23-training-console-design.md`

## Global Constraints

- Monitoring failure must never change training state.
- Do not make NVML a mandatory runtime dependency; support capability-based providers.
- Sample every 2 seconds while tasks run and every 10 seconds when idle; persist 10-second rollups.
- Bound telemetry queues, chart points, event queues, log reads, and artifact previews.
- Mark unprovable outcomes `interrupted`; never infer `completed` from a missing process.
- Current workspace is not a Git repository; do not initialize Git implicitly.

## Review Focus

- Counter reset or clock rollback must not produce negative throughput; Task 1 pins normalization.
- NVML present but permission-denied must degrade to unavailable without failing startup; Task 2 pins this.
- A stale heartbeat with a still-owned live process must not be killed automatically; Task 4 pins conservative recovery.
- Disk exhaustion during checkpoint save must raise a critical alert and preserve the last valid checkpoint; Task 3 pins this.
- Ten-hour metric histories must remain bounded in browser memory; Task 5 pins downsampling and viewport limits.

---

### Task 1: Host and process telemetry with bounded rollups

**Files:**
- Create: `llm_lab/console/telemetry/models.py`
- Create: `llm_lab/console/telemetry/host.py`
- Create: `llm_lab/console/telemetry/service.py`
- Create: `llm_lab/console/store/telemetry.py`
- Create: `tests/console/test_host_telemetry.py`
- Create: `tests/console/test_telemetry_rollups.py`

**Interfaces:**
- Produces `TelemetrySample`, `HostTelemetryProvider.sample()`, `TelemetryService.start/stop`, and `TelemetryRepository.query(scope, start, end, max_points)`.

- [ ] **Step 1: Write failing normalization and retention tests**

```python
def test_counter_reset_does_not_create_negative_rate():
    previous = Counters(at=20, read_bytes=1000)
    current = Counters(at=21, read_bytes=10)
    assert derive_rate(previous, current, "read_bytes") is None


def test_rollup_query_respects_point_limit(repository):
    repository.insert_samples(make_samples(36_000))
    result = repository.query("host", None, start=0, end=40_000, max_points=600)
    assert len(result) <= 600
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_host_telemetry.py tests/console/test_telemetry_rollups.py -v`

Expected: telemetry modules missing.

- [ ] **Step 3: Implement cross-platform providers and aggregation**

Use standard-library/platform APIs first and isolate OS-specific probes behind `HostTelemetryProvider`. Return capability flags for unavailable metrics rather than zeros. Store a bounded deque of raw samples; aggregate min/max/mean/last into aligned 10-second buckets and batch-write them.

```python
class TelemetrySample(BaseModel):
    occurred_at: datetime
    scope: Literal["host", "gpu", "process", "service"]
    scope_id: str
    metrics: dict[str, float | int | None]
    capabilities: set[str]
```

- [ ] **Step 4: Run telemetry tests**

Run: `uv run pytest tests/console/test_host_telemetry.py tests/console/test_telemetry_rollups.py -v`

Expected: all pass with deterministic fake clocks.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console): collect bounded host telemetry`.

### Task 2: Optional GPU telemetry provider

**Files:**
- Create: `llm_lab/console/telemetry/gpu.py`
- Create: `tests/console/test_gpu_telemetry.py`
- Modify: `pyproject.toml`

**Interfaces:**
- Produces `GpuTelemetryProvider.detect()`, `sample()`, and capability states `available|unsupported|permission_denied|driver_error`.

- [ ] **Step 1: Write failing capability tests**

```python
def test_permission_denied_degrades_without_exception(fake_nvml):
    fake_nvml.initialize.side_effect = PermissionError()
    provider = GpuTelemetryProvider(fake_nvml)
    assert provider.detect().state == "permission_denied"
    assert provider.sample() == []


def test_missing_power_metric_is_omitted_not_zero(fake_nvml):
    fake_nvml.power.side_effect = NotSupported()
    sample = GpuTelemetryProvider(fake_nvml).sample()[0]
    assert "power_watts" not in sample.metrics
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_gpu_telemetry.py -v`

Expected: GPU provider missing.

- [ ] **Step 3: Implement provider adapter and optional dependency**

Define a tiny NVML protocol so tests use fakes. Load NVML lazily inside the provider; never import it at module import time. Add an optional project extra such as `[project.optional-dependencies] monitoring = ["nvidia-ml-py>=12"]`; obtaining user confirmation is required before installing this extra.

- [ ] **Step 4: Run GPU tests on CPU-only mode**

Run: `uv run pytest tests/console/test_gpu_telemetry.py -v`

Expected: all pass without NVML installed.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console): add optional gpu telemetry`.

### Task 3: Alert engine, disk safety, and service metrics

**Files:**
- Create: `llm_lab/console/alerts/rules.py`
- Create: `llm_lab/console/alerts/service.py`
- Create: `llm_lab/console/api/alerts.py`
- Modify: `llm_lab/console/api/system.py`
- Create: `tests/console/test_alerts.py`
- Create: `tests/console/test_disk_safety.py`

**Interfaces:**
- Produces deduplicated `AlertRecord`, `AlertService.evaluate(sample_or_event)`, `/alerts`, and `/system/telemetry`.
- Produces configurable warning and critical disk thresholds with safe defaults expressed as both bytes and percentage.

- [ ] **Step 1: Write failing alert and disk tests**

```python
def test_repeated_low_disk_samples_update_one_alert(alert_service):
    alert_service.evaluate(disk_sample(free_bytes=2_000_000_000))
    alert_service.evaluate(disk_sample(free_bytes=1_900_000_000))
    assert len(alert_service.active(code="disk_low")) == 1


def test_failed_checkpoint_keeps_previous_valid_file(checkpoint_manager, disk_full):
    previous = checkpoint_manager.save(valid_state(step=1))
    with pytest.raises(OSError):
        checkpoint_manager.save(valid_state(step=2))
    assert checkpoint_manager.latest_path() == previous
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_alerts.py tests/console/test_disk_safety.py -v`

Expected: alert service absent; disk failure behavior test exposes any regression.

- [ ] **Step 3: Implement deterministic rules and resolution**

Rules cover disk warning/critical, stale heartbeat, repeated OOM, worker crash, telemetry loss, service unhealthy, high temperature when supported, and database write failure. Key by `(code, scope, scope_id)`; update `last_seen_at`; emit `alert.resolved` after a defined healthy window. Critical disk state prevents new heavy tasks but never deletes files or kills active workers.

- [ ] **Step 4: Run alert tests**

Run: `uv run pytest tests/console/test_alerts.py tests/console/test_disk_safety.py tests/test_checkpoint_manager.py -v`

Expected: all pass.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console): add actionable alerts and disk guards`.

### Task 4: Restart reconciliation and orphan handling

**Files:**
- Create: `llm_lab/console/supervisor/reconcile.py`
- Modify: `llm_lab/console/app.py`
- Create: `tests/console/test_reconciliation.py`

**Interfaces:**
- Produces `Reconciler.run() -> ReconciliationReport` and per-task decision `adopted|paused|interrupted|unchanged`.

- [ ] **Step 1: Write failing conservative-recovery tests**

```python
def test_live_owned_process_with_stale_heartbeat_is_adopted_not_killed(reconciler, owned_process):
    owned_process.heartbeat_age = 120
    report = reconciler.run()
    assert report.for_task(owned_process.task_id).decision == "adopted"
    assert not owned_process.was_terminated


def test_missing_process_without_result_is_interrupted(reconciler, orphan_task):
    assert reconciler.run().for_task(orphan_task.id).decision == "interrupted"


def test_pause_result_wins_over_missing_process(reconciler, paused_result):
    assert reconciler.run().for_task(paused_result.task_id).decision == "paused"
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_reconciliation.py -v`

Expected: reconciler missing.

- [ ] **Step 3: Implement evidence-ordered reconciliation**

Order evidence as: validated result, verified live process identity, pause checkpoint/result, missing process. Stale heartbeat on a verified process raises an alert but does not kill or reclassify it automatically. Release leases only when process absence is proven. Run reconciliation before dispatch loop starts.

- [ ] **Step 4: Run recovery tests**

Run: `uv run pytest tests/console/test_reconciliation.py tests/console/test_process_supervisor.py -v`

Expected: all pass.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console): reconcile tasks after restart`.

### Task 5: System monitor and event/alert UI

**Files:**
- Create: `console/src/features/monitoring/SystemMonitorPage.tsx`
- Create: `console/src/features/monitoring/MetricChart.tsx`
- Create: `console/src/features/monitoring/downsample.ts`
- Create: `console/src/features/alerts/AlertsPage.tsx`
- Create: `console/src/features/monitoring/monitoring.test.tsx`
- Create: `console/src/features/monitoring/downsample.test.ts`

**Interfaces:**
- Consumes telemetry/alert APIs and live events.
- Produces GPU, host, process, disk, service charts and filterable event/alert timeline.

- [ ] **Step 1: Write failing bounded-history tests**

```ts
it("bounds ten-hour two-second history to the requested chart budget", () => {
  const points = makeMetricPoints(18_000);
  expect(downsampleLttb(points, 800)).toHaveLength(800);
});

it("shows unavailable GPU metrics explicitly", () => {
  renderMonitor({ gpu: { state: "unsupported", samples: [] } });
  expect(screen.getByText("当前环境不支持 GPU 遥测")).toBeVisible();
});
```

- [ ] **Step 2: Run and confirm failure**

Run: `npm run test:run -- src/features/monitoring`

Expected: monitoring UI missing.

- [ ] **Step 3: Implement charts, downsampling, and alert navigation**

Use a stable Largest-Triangle-Three-Buckets implementation for line charts; preserve first/last points and gaps. Request at most the current chart budget from the API and downsample again defensively. Use identical series identities across themes. Alerts link to task/artifact details and show raised/resolved time.

- [ ] **Step 4: Run frontend monitoring tests**

Run: `npm run test:run -- src/features/monitoring src/features/alerts && npm run typecheck`

Expected: all pass.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console-ui): add full system monitoring`.

### Task 6: Security, accessibility, and fault-injection hardening

**Files:**
- Create: `tests/console/test_fault_injection.py`
- Create: `tests/console/test_security_regression.py`
- Create: `console/e2e/accessibility.spec.ts`
- Create: `console/e2e/reconnect.spec.ts`
- Modify: affected focused modules only when a test exposes a defect.

**Interfaces:**
- Validates the complete application boundary rather than adding a new public interface.

- [ ] **Step 1: Add backend fault/security tests**

```python
@pytest.mark.parametrize(
    "fault", ["db_locked", "events_truncated", "worker_crash", "telemetry_failure", "disk_full"]
)
def test_fault_never_reports_false_completion(console_harness, fault):
    task = console_harness.run_with_fault(fault)
    assert task.state in {"failed", "interrupted", "paused"}
    assert task.state != "completed"


def test_mutation_requires_token_origin_and_loopback_host(raw_client):
    response = raw_client.post("/api/console/v1/tasks", json={"type": "doctor"})
    assert response.status_code == 403
```

- [ ] **Step 2: Add browser accessibility/reconnect checks**

Test keyboard-only navigation, visible focus, dialog focus trapping/restoration, status text independent of color, reduced motion, reconnect cursor recovery, and disabled mutations while offline.

- [ ] **Step 3: Run and observe concrete failures**

Run: `uv run pytest tests/console/test_fault_injection.py tests/console/test_security_regression.py -v`

Run: `npm run e2e -- accessibility.spec.ts reconnect.spec.ts`

Expected: any failure identifies a named defect; no broad refactor is permitted.

- [ ] **Step 4: Fix each named defect with the smallest focused change**

For every failure, add or retain the exact regression assertion, patch only the owning module, and rerun that single test before the whole set.

- [ ] **Step 5: Run complete hardening suite**

Run: `uv run pytest tests/console -v`

Run: `npm run test:run && npm run e2e` from `console/`.

Expected: all pass.

- [ ] **Step 6: Record checkpoint**

If Git exists: commit with `test(console): harden security accessibility faults`.

### Task 7: Packaging, operator documentation, and final acceptance

**Files:**
- Modify: `README.md`
- Modify: `docs/architecture.md`
- Modify: `docs/guide.md`
- Modify: `docs/faq.md`
- Create: `docs/training-console.md`
- Create: `scripts/build_console.ps1`
- Create: `tests/console/test_distribution.py`
- Create: `tests/console/test_idle_resources.py`

**Interfaces:**
- Produces reproducible Windows build/start instructions and a wheel containing the console bundle.

- [ ] **Step 1: Write failing distribution/resource tests**

```python
def test_wheel_contains_console_index(built_wheel):
    with zipfile.ZipFile(built_wheel) as wheel:
        assert any(name.endswith("llm_lab/console/static/index.html") for name in wheel.namelist())


def test_idle_control_plane_does_not_initialize_cuda(console_process):
    status = console_process.get("/api/console/v1/bootstrap").json()
    assert status["runtime"]["model_loaded"] is False
    assert console_process.gpu_memory_delta_mb <= console_process.measurement_tolerance_mb
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_distribution.py tests/console/test_idle_resources.py -v`

Expected: distribution test fails until bundle/build script is complete.

- [ ] **Step 3: Implement safe build script and docs**

`scripts/build_console.ps1` must validate the resolved static target is exactly `<project>/llm_lab/console/static`, run frontend tests/typecheck/build, replace only that directory's generated contents, build the wheel, and run distribution tests. Document installation approval, `LLM-Lab console`, session URL behavior, task controls, recovery, monitoring capability states, troubleshooting, and local-only security assumptions.

- [ ] **Step 4: Run final verification**

Run: `uv run pytest -q`

Run: `npm run test:run && npm run e2e && npm run build` from `console/`.

Run: `powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/build_console.ps1`

Expected: all tests pass, wheel builds, installed wheel serves UI, no worker remains, idle control plane does not initialize CUDA.

- [ ] **Step 5: Manual acceptance**

Run the full tiny CPU flow through the browser: doctor → prepare → pretrain → safe pause → control-plane restart → resume → evaluate → generate → serve → stop. Confirm both themes, keyboard flow, monitoring degradation without NVML, and actionable alerts.

- [ ] **Step 6: Record checkpoint**

If Git exists: commit with `docs(console): complete release and operator guide`.

## Phase 4 Exit Criteria

- Full host/GPU/process/disk/service monitoring and alert history are operational with graceful capability degradation.
- Restart reconciliation never reports false completion or kills an unproven process.
- Long histories remain bounded; accessibility, security, disk-full, crash, and reconnect tests pass.
- The wheel includes the production console; idle control plane loads no model and consumes no GPU memory.
- Documentation matches actual startup, recovery, monitoring, and local-security behavior.
