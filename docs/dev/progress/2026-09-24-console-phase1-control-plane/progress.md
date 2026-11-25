<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../../architecture.md)、[教程说明](../../../v2/README.md) 和 [CHANGELOG](../../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# SDD ledger — plan: docs/superpowers/plans/2026-09-24-console-phase1-control-plane.md

Setup: Ruling: current workspace is not a Git repository, so no worktree or task commits can be created — execute in the approved workspace and preserve task boundaries in this ledger — cost if wrong: changes are not isolated by Git and must be reviewed by filesystem diff/manual inspection.

Setup: Baseline blocked: `uv run pytest -q` cannot spawn pytest; project `.venv` and system Python both report `No module named pytest`.

Pre-flight: Task 1 produces TaskSpec/state transitions consumed by Tasks 2, 4, and 7; names are consistent.

Pre-flight: Task 2 produces repositories consumed by Tasks 4 and 7; transaction and CAS semantics are consistent.

Pre-flight: Task 3 produces ConsoleEvent/JSONL readers consumed by Task 7; cursor/sequence semantics are consistent.

Pre-flight: Task 4 produces leases consumed by Task 7; resource classes match Task 1.

Pre-flight: Task 5 produces supervisor/control interfaces consumed by Task 7; process identity and action revisions are consistent.

Pre-flight: Task 6 produces session/path guards consumed by Task 7; route and filesystem boundaries are consistent.

Setup: Ruling: `dependencies` was incorrectly nested under `[build-system]`, so `uv sync --dev` removed runtime packages — move the existing dependency list under `[project]`, resync, and verify imports — cost if wrong: packaging metadata or environment resolution could diverge; guarded by TOML assertion, imports, and full baseline.

Setup: baseline complete (`.venv\\Scripts\\python.exe -m pytest -q` → 66 passed, 1 upstream deprecation warning).

Task 1: complete (no Git commits; tests: `tests/console/test_task_domain.py -v` → 9 passed; full suite → 75 passed, 1 upstream warning).

Task 2: complete (no Git commits; tests: `tests/console/test_store.py -v` → 4 passed; full suite → 79 passed, 1 upstream warning).

Task 3: complete (no Git commits; tests: `tests/console/test_event_io.py -v` → 4 passed; full suite → 83 passed, 1 upstream warning).

Task 4: complete (no Git commits; tests: resource arbiter → 4 passed; GPU race repeated 10/10; full suite → 87 passed, 1 upstream warning).

Task 5: Ruling: the real-worker test initially passed a temporary directory as `project_root`, which contradicts the supervisor contract — use the actual repository root and keep only attempt output temporary — cost if wrong: worker imports fail outside the source checkout.

Task 5: Ruling: Windows redirected worker output inherited GBK and broke existing emoji output — force `PYTHONIOENCODING=utf-8` in the worker environment — cost if wrong: non-UTF-8 consumers would need explicit transcoding, while all console artifacts are specified as UTF-8.

Task 5: complete (no Git commits; process/control tests → 5 passed; full suite → 92 passed, 1 upstream warning).

Task 6: complete (no Git commits; security tests → 4 passed, 1 skipped because Windows denied symlink creation; full suite → 96 passed, 1 skipped, 1 upstream warning).

Task 7: complete (no Git commits; API/CLI tests → 5 passed; full suite → 101 passed, 1 skipped, 1 upstream warning; manual server smoke → authenticated health 200 and clean shutdown).

Final review: self-review (subagents were not authorized for native execution; no Git history exists for a review package).

Final: minor (deferred): `TaskScheduler` reads the supervisor's private process table for an exit code; expose a public accessor when Phase 3 expands process lifecycle handling.

Final: minor (deferred): FastAPI TestClient emits an upstream Starlette/httpx deprecation warning; do not add another HTTP dependency solely to silence it.

Final verification: full suite 101 passed, 1 skipped (Windows symlink privilege), 1 upstream warning; `compileall` passed; the exact smoke server PID was verified and stopped.
