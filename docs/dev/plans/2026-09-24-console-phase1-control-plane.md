<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v1/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# Training Console Phase 1: Control Plane Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a secure local control plane that persists typed tasks, supervises isolated workers, streams replayable events, and runs `doctor`/`prepare` without arbitrary shell execution.

**Architecture:** A FastAPI application owns a SQLite task store, resource arbiter, process supervisor, event hub, and local-session guard. Workers receive validated JSON task specifications through files and emit sequenced JSONL events; existing `llm_lab` functions remain the execution source of truth.

**Tech Stack:** Python 3.10+, FastAPI, Pydantic 2, stdlib `sqlite3`, `subprocess`, `asyncio`, pytest.

**Spec:** `docs/superpowers/specs/2026-09-23-training-console-design.md`

## Global Constraints

- Bind the console to `127.0.0.1`; do not add a public-listen shortcut.
- Accept only discriminated `TaskSpec` models; never execute user-supplied command strings.
- Keep SQLite as control-state storage and existing run files as artifact truth.
- Use atomic JSON writes and monotonically increasing action/event revisions.
- Permit at most one `gpu_exclusive` and one `cpu_heavy` task at a time.
- Do not load PyTorch models in the control-plane process.
- Current workspace is not a Git repository. Do not initialize Git implicitly; commit steps are conditional on the user making it a repository before execution.

## Review Focus

- A duplicated `Idempotency-Key` must return the original task, not create a second worker; Task 2 pins this.
- A PID reused by an unrelated process must never be adopted; Task 5 pins process identity matching.
- A path that escapes through `..` or a symbolic link must be rejected; Task 6 pins both cases.
- A truncated final JSONL record must be ignored until complete; Task 3 pins incremental parsing.
- Two simultaneous heavy-task submissions must serialize without a race; Task 4 pins transactional arbitration.

---

### Task 1: Typed task model and legal state transitions

**Files:**
- Create: `llm_lab/console/__init__.py`
- Create: `llm_lab/console/domain/models.py`
- Create: `llm_lab/console/domain/state_machine.py`
- Create: `tests/console/test_task_domain.py`

**Interfaces:**
- Produces: `TaskSpec`, `DoctorTaskSpec`, `PrepareTaskSpec`, `TaskState`, `ResourceClass`, `TaskAction`.
- Produces: `transition(state: TaskState, action: TaskAction) -> TaskState` and `allowed_actions(state, task_type) -> frozenset[TaskAction]`.

- [ ] **Step 1: Write failing domain tests**

```python
def test_task_spec_rejects_unknown_type():
    with pytest.raises(ValidationError):
        TypeAdapter(TaskSpec).validate_python({"type": "shell", "command": "whoami"})


def test_running_training_can_pause_but_doctor_cannot():
    assert TaskAction.PAUSE in allowed_actions(TaskState.RUNNING, "train.pretrain")
    assert TaskAction.PAUSE not in allowed_actions(TaskState.RUNNING, "doctor")


def test_illegal_transition_raises_conflict():
    with pytest.raises(IllegalTransition):
        transition(TaskState.COMPLETED, TaskAction.RETRY)
```

- [ ] **Step 2: Run tests and confirm failure**

Run: `uv run pytest tests/console/test_task_domain.py -v`

Expected: collection fails because `llm_lab.console.domain` does not exist.

- [ ] **Step 3: Implement the closed task union and transition table**

```python
class TaskState(StrEnum):
    QUEUED = "queued"
    PREPARING = "preparing"
    RUNNING = "running"
    PAUSING = "pausing"
    PAUSED = "paused"
    RESUMING = "resuming"
    CANCELING = "canceling"
    CANCELED = "canceled"
    COMPLETED = "completed"
    FAILED = "failed"
    RETRYING = "retrying"
    INTERRUPTED = "interrupted"


class DoctorTaskSpec(BaseModel):
    type: Literal["doctor"]
    display_name: str = "环境检查"
    resource_class: Literal[ResourceClass.LIGHTWEIGHT] = ResourceClass.LIGHTWEIGHT


class PrepareTaskSpec(BaseModel):
    type: Literal["prepare"]
    display_name: str = "数据准备"
    config_ref: str | None = None
    offline: bool = False
    resource_class: Literal[ResourceClass.CPU_HEAVY] = ResourceClass.CPU_HEAVY


TaskSpec = Annotated[DoctorTaskSpec | PrepareTaskSpec, Field(discriminator="type")]
```

Implement an explicit `(state, action) -> state` table; include internal transitions through a separate `advance(current, target)` that validates lifecycle edges.

- [ ] **Step 4: Run domain tests**

Run: `uv run pytest tests/console/test_task_domain.py -v`

Expected: all tests pass.

- [ ] **Step 5: Record checkpoint**

If Git exists: `git add llm_lab/console tests/console/test_task_domain.py && git commit -m "feat(console): define task domain"`; otherwise record Task 1 complete without initializing Git.

### Task 2: SQLite schema, migrations, repositories, and idempotency

**Files:**
- Create: `llm_lab/console/store/schema.py`
- Create: `llm_lab/console/store/database.py`
- Create: `llm_lab/console/store/repositories.py`
- Create: `tests/console/test_store.py`

**Interfaces:**
- Consumes: task enums and validated `TaskSpec` from Task 1.
- Produces: `Database(path: Path)`, `TaskRepository.create(spec, idempotency_key) -> TaskRecord`, `get`, `list`, `compare_and_set_state`, `append_action`, and `append_event`.

- [ ] **Step 1: Write failing persistence tests**

```python
def test_create_task_is_idempotent(tmp_path):
    repo = make_repository(tmp_path)
    first = repo.create(DoctorTaskSpec(), "same-key")
    second = repo.create(DoctorTaskSpec(), "same-key")
    assert first.id == second.id
    assert len(repo.list()) == 1


def test_state_compare_and_set_detects_race(tmp_path):
    repo = make_repository(tmp_path)
    task = repo.create(DoctorTaskSpec(), "key")
    assert repo.compare_and_set_state(task.id, TaskState.QUEUED, TaskState.PREPARING)
    assert not repo.compare_and_set_state(task.id, TaskState.QUEUED, TaskState.RUNNING)
```

- [ ] **Step 2: Run tests and confirm failure**

Run: `uv run pytest tests/console/test_store.py -v`

Expected: import failure for the store package.

- [ ] **Step 3: Implement migration 1 and transactional repositories**

Create exactly the spec tables `schema_migrations`, `tasks`, `task_attempts`, `task_actions`, `events`, `artifact_index`, `telemetry_rollups`, `alerts`, and `settings`. Add `idempotency_key TEXT UNIQUE` to `tasks` and `UNIQUE(attempt_id, sequence)` to `events`.

```python
class Database:
    def connect(self) -> sqlite3.Connection:
        connection = sqlite3.connect(self.path, timeout=5, isolation_level=None)
        connection.row_factory = sqlite3.Row
        connection.execute("PRAGMA foreign_keys=ON")
        connection.execute("PRAGMA journal_mode=WAL")
        return connection

    @contextmanager
    def transaction(self):
        with self.connect() as connection:
            connection.execute("BEGIN IMMEDIATE")
            try:
                yield connection
            except BaseException:
                connection.rollback()
                raise
            else:
                connection.commit()
```

- [ ] **Step 4: Run persistence tests**

Run: `uv run pytest tests/console/test_store.py -v`

Expected: all tests pass, including a concurrent duplicate-key test using two threads.

- [ ] **Step 5: Record checkpoint**

If Git exists: `git add llm_lab/console/store tests/console/test_store.py && git commit -m "feat(console): persist tasks in sqlite"`.

### Task 3: Versioned event envelope and incremental JSONL reader

**Files:**
- Create: `llm_lab/console/domain/events.py`
- Create: `llm_lab/console/workers/event_io.py`
- Create: `tests/console/test_event_io.py`

**Interfaces:**
- Produces: `ConsoleEvent`, `JsonlEventWriter.emit(event_type, level, payload)`, and `JsonlEventReader.read_from(offset) -> EventReadResult`.
- `EventReadResult` contains complete events, next byte offset, and an incomplete-tail flag.

- [ ] **Step 1: Write failing event tests**

```python
def test_reader_waits_for_truncated_tail(tmp_path):
    path = tmp_path / "events.jsonl"
    path.write_bytes(b'{"version":1,"sequence":1')
    result = JsonlEventReader(path).read_from(0)
    assert result.events == []
    assert result.next_offset == 0
    assert result.incomplete_tail is True


def test_writer_assigns_monotonic_sequence(tmp_path):
    writer = JsonlEventWriter(tmp_path / "events.jsonl", "task-1", 1)
    assert writer.emit("worker.started", "info", {}).sequence == 1
    assert writer.emit("worker.completed", "info", {}).sequence == 2
```

- [ ] **Step 2: Run tests and confirm failure**

Run: `uv run pytest tests/console/test_event_io.py -v`

Expected: import failure for event modules.

- [ ] **Step 3: Implement envelope and fsync-safe append**

```python
class ConsoleEvent(BaseModel):
    version: Literal[1] = 1
    task_id: str
    attempt: int
    sequence: int = Field(ge=1)
    occurred_at: datetime
    event_type: str
    level: Literal["info", "warning", "critical"]
    payload: dict[str, Any] = Field(default_factory=dict)
```

Serialize one compact UTF-8 JSON object plus newline per event under a process-local lock. The reader advances only through the last complete newline and validates every complete record.

- [ ] **Step 4: Run event tests**

Run: `uv run pytest tests/console/test_event_io.py -v`

Expected: all tests pass.

- [ ] **Step 5: Record checkpoint**

If Git exists: `git add llm_lab/console/domain/events.py llm_lab/console/workers/event_io.py tests/console/test_event_io.py && git commit -m "feat(console): add replayable worker events"`.

### Task 4: Transactional resource arbitration

**Files:**
- Create: `llm_lab/console/supervisor/resources.py`
- Create: `tests/console/test_resource_arbiter.py`

**Interfaces:**
- Consumes: `TaskRepository` and `ResourceClass`.
- Produces: `ResourceArbiter.try_acquire(task_id, resource_class) -> Lease | None` and `release(lease)`.

- [ ] **Step 1: Write failing concurrency tests**

```python
def test_only_one_gpu_lease_wins_under_race(arbiter):
    with ThreadPoolExecutor(max_workers=2) as pool:
        leases = list(
            pool.map(
                lambda task: arbiter.try_acquire(task, ResourceClass.GPU_EXCLUSIVE), ["a", "b"]
            )
        )
    assert sum(lease is not None for lease in leases) == 1


def test_lightweight_can_run_with_gpu_task(arbiter):
    assert arbiter.try_acquire("gpu", ResourceClass.GPU_EXCLUSIVE)
    assert arbiter.try_acquire("doctor", ResourceClass.LIGHTWEIGHT)
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_resource_arbiter.py -v`

Expected: module does not exist.

- [ ] **Step 3: Implement leases using `BEGIN IMMEDIATE`**

Add a `resource_leases(resource_class PRIMARY KEY, task_id, acquired_at)` table in migration 2. Acquire heavy classes by conditional insert inside one immediate transaction; lightweight returns an in-memory no-op lease.

- [ ] **Step 4: Run arbitration tests**

Run: `uv run pytest tests/console/test_resource_arbiter.py -v`

Expected: all tests pass repeatedly with `--count=10` when pytest-repeat is available; otherwise loop the command ten times in PowerShell.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console): arbitrate local resources`.

### Task 5: Worker launcher, process identity, heartbeat, and control file

**Files:**
- Create: `llm_lab/console/supervisor/processes.py`
- Create: `llm_lab/console/workers/runner.py`
- Create: `llm_lab/console/workers/control.py`
- Create: `tests/console/test_process_supervisor.py`
- Create: `tests/console/test_worker_control.py`

**Interfaces:**
- Produces: `ProcessSupervisor.start(task, attempt_dir) -> ProcessHandle`, `inspect(handle) -> ProcessStatus`, `terminate(handle, timeout)`, and `kill_tree(handle)`.
- Produces: `ControlFile.request(action, revision)` and `ControlReader.read_if_new(last_revision)`.
- Worker entry: `python -m llm_lab.console.workers.runner --task <task.json> --attempt-dir <dir>`.

- [ ] **Step 1: Write failing identity and control tests**

```python
def test_process_with_same_pid_but_wrong_identity_is_not_adopted(fake_process_api):
    fake_process_api.describe.return_value = ProcessIdentity(pid=42, started_at=200, marker="other")
    assert supervisor.inspect(ProcessHandle(pid=42, started_at=100, marker="task-x")).owned is False


def test_control_reader_only_returns_new_revision(tmp_path):
    control = ControlFile(tmp_path / "control.json")
    control.request("terminate", 2)
    reader = ControlReader(control.path)
    assert reader.read_if_new(1).revision == 2
    assert reader.read_if_new(2) is None
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_process_supervisor.py tests/console/test_worker_control.py -v`

Expected: supervisor and control modules are absent.

- [ ] **Step 3: Implement safe spawning and identity checks**

Use argument arrays with `sys.executable`; set `cwd` to project root; redirect stdout/stderr to attempt files; set a random `LLM_LAB_WORKER_MARKER`. On Windows create a new process group. Match PID, process creation time, and marker/command identity before adoption or termination.

```python
argv = [
    sys.executable,
    "-m",
    "llm_lab.console.workers.runner",
    "--task",
    str(task_path),
    "--attempt-dir",
    str(attempt_dir),
]
process = subprocess.Popen(
    argv,
    cwd=project_root,
    stdin=subprocess.DEVNULL,
    stdout=stdout_file,
    stderr=stderr_file,
    env=worker_env,
    creationflags=creation_flags,
)
```

Implement atomic `control.json` replacement and heartbeat writes. The initial runner supports `doctor` and `prepare` by calling the same Python functions used by `llm_lab.cli`, emitting lifecycle events and `result.json`.

- [ ] **Step 4: Run supervisor and worker tests**

Run: `uv run pytest tests/console/test_process_supervisor.py tests/console/test_worker_control.py -v`

Expected: all tests pass, including a subprocess smoke test that creates `result.json`.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console): supervise isolated workers`.

### Task 6: Local-session security and canonical path policy

**Files:**
- Create: `llm_lab/console/security.py`
- Create: `tests/console/test_security.py`

**Interfaces:**
- Produces: `SessionGuard(token, allowed_origins)`, `PathPolicy(roots)`, `require_session(request)`, and `resolve_allowed(alias, relative_path)`.

- [ ] **Step 1: Write failing security tests**

```python
def test_parent_escape_is_rejected(path_policy):
    with pytest.raises(PathOutsideRoots):
        path_policy.resolve_allowed("runs", "../../secret.txt")


def test_symlink_escape_is_rejected(path_policy, tmp_path):
    outside = tmp_path.parent / "outside"
    outside.mkdir(exist_ok=True)
    (tmp_path / "runs" / "link").symlink_to(outside, target_is_directory=True)
    with pytest.raises(PathOutsideRoots):
        path_policy.resolve_allowed("runs", "link/file")


def test_wrong_origin_is_denied(client):
    response = client.post(
        "/api/console/v1/tasks", headers={"Origin": "https://evil.test"}, json={"type": "doctor"}
    )
    assert response.status_code == 403
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_security.py -v`

Expected: security module is absent.

- [ ] **Step 3: Implement session and path checks**

Generate tokens with `secrets.token_urlsafe(32)`, compare using `hmac.compare_digest`, reject unknown Host/Origin, and set a SameSite=Strict, HttpOnly cookie after token bootstrap. Resolve paths with `Path.resolve(strict=False)` and require `candidate == root or root in candidate.parents`; resolve existing parent components to catch symlink escape.

- [ ] **Step 4: Run security tests**

Run: `uv run pytest tests/console/test_security.py -v`

Expected: all tests pass on Windows; skip symlink-only test only when the OS denies symlink creation.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console): protect local control api`.

### Task 7: FastAPI API, event replay, and CLI bootstrap

**Files:**
- Create: `llm_lab/console/app.py`
- Create: `llm_lab/console/api/tasks.py`
- Create: `llm_lab/console/api/system.py`
- Create: `llm_lab/console/api/websocket.py`
- Modify: `llm_lab/cli.py`
- Create: `tests/console/test_console_api.py`
- Modify: `tests/test_cli.py`

**Interfaces:**
- Consumes: repositories, supervisor, resource arbiter, events, security.
- Produces: `create_console_app(settings) -> FastAPI`, `/api/console/v1/bootstrap`, `/health`, `/tasks`, `/tasks/{id}`, `/tasks/{id}/actions`, `/tasks/{id}/events`, `/tasks/{id}/logs`, and `/ws/console/v1/events`.
- Produces CLI `LLM-Lab console --host 127.0.0.1 --port 0 --no-open`.

- [ ] **Step 1: Write failing API and CLI tests**

```python
def test_duplicate_post_returns_same_task(auth_client):
    headers = {"Idempotency-Key": "doctor-1"}
    first = auth_client.post("/api/console/v1/tasks", headers=headers, json={"type": "doctor"})
    second = auth_client.post("/api/console/v1/tasks", headers=headers, json={"type": "doctor"})
    assert first.status_code == second.status_code == 201
    assert first.json()["id"] == second.json()["id"]


def test_websocket_cursor_replays_only_missing_events(auth_client):
    task = create_finished_doctor(auth_client)
    with auth_client.websocket_connect("/ws/console/v1/events?cursor=1") as socket:
        assert socket.receive_json()["type"] == "hello"
        assert socket.receive_json()["cursor"] > 1


def test_console_cli_refuses_public_host():
    assert main(["console", "--host", "0.0.0.0", "--no-open"]) == 2
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_console_api.py tests/test_cli.py -v`

Expected: console routes and command do not exist.

- [ ] **Step 3: Implement API and scheduler loop**

Use lifespan tasks for queued-task dispatch and event ingestion. Return `allowed_actions` with every task detail. Use stable errors:

```json
{"code":"illegal_transition","message":"任务当前状态不允许暂停","field_errors":null,"request_id":"..."}
```

WebSocket starts with `{"type":"hello","protocol_version":1,"max_cursor":N}`; replay rows after cursor, then subscribe to a bounded in-memory queue. On overflow send `resync_required` and close with code 1013.

- [ ] **Step 4: Run phase API tests and full Python regression**

Run: `uv run pytest tests/console/test_console_api.py tests/test_cli.py -v`

Run: `uv run pytest -q`

Expected: console tests pass and all pre-existing tests remain green.

- [ ] **Step 5: Manual smoke test**

Run: `uv run LLM-Lab console --no-open --port 8765`

Expected: startup prints one tokenized localhost URL; authenticated bootstrap works; a doctor task completes in a worker; `Ctrl+C` stops the control plane without orphaning the completed worker.

- [ ] **Step 6: Record checkpoint**

If Git exists: `git add llm_lab/console llm_lab/cli.py tests && git commit -m "feat(console): expose local control plane"`.

## Phase 1 Exit Criteria

- `doctor` and `prepare` run only through typed isolated workers.
- Task, attempt, action, and event history survive control-plane restart.
- Resource races, path escapes, bad origins, PID reuse, duplicate submissions, and truncated events have passing tests.
- The existing CLI and full Python test suite pass.
