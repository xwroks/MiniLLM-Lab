<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v2/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# Training Console Phase 2: Frontend Core Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver the production-built React operations cockpit with adaptive themes, live task control, configuration/data views, and complete `doctor`/`prepare` workflows.

**Architecture:** A Vite React SPA uses TanStack Query for server state, Zustand for local view preferences, and a reconnecting WebSocket client for cache updates. FastAPI serves the production bundle and remains the only runtime server.

**Tech Stack:** React, TypeScript, Vite, React Router, TanStack Query, Zustand, ECharts, Vitest, Testing Library, Playwright.

**Spec:** `docs/superpowers/specs/2026-09-23-training-console-design.md`

## Global Constraints

- Stop before installing JavaScript dependencies and obtain explicit user confirmation.
- Do not add Electron, a Node production daemon, or a heavyweight component framework.
- Keep TanStack Query as server-state truth; Zustand stores only UI preferences.
- Support system/light/dark themes and persist the explicit preference.
- Preserve keyboard access, visible focus, text status labels, and reduced-motion preference.
- Current workspace is not a Git repository; do not initialize Git implicitly.

## Review Focus

- A stale WebSocket message after a REST refresh must not regress task state; Task 3 tests cursor ordering.
- A disconnected browser must disable state-changing controls while retaining readable status; Task 4 tests this.
- Invalid persisted theme values must fall back to `system`; Task 2 tests preference parsing.
- Very long logs and task names must not grow page memory or break layout; Task 4 tests virtualization and overflow.
- Config values `0`, `false`, and empty optional fields must survive form round-trips correctly; Task 5 tests serialization.

---

### Task 1: Frontend workspace and dependency gate

**Files:**
- Create: `console/package.json`
- Create: `console/tsconfig.json`
- Create: `console/vite.config.ts`
- Create: `console/index.html`
- Create: `console/src/main.tsx`
- Create: `console/src/test/setup.ts`
- Modify: `.gitignore`

**Interfaces:**
- Produces scripts `dev`, `build`, `test`, `test:run`, `typecheck`, and `e2e`.
- Produces Vite aliases `@/* -> console/src/*` and development proxies for REST/WebSocket.

- [ ] **Step 1: Request dependency-install confirmation and stop until granted**

Exact packages to approve: runtime `react`, `react-dom`, `react-router-dom`, `@tanstack/react-query`, `zustand`, `echarts`; development `typescript`, `vite`, `@vitejs/plugin-react`, `vitest`, `jsdom`, `@testing-library/react`, `@testing-library/jest-dom`, `@testing-library/user-event`, `playwright`, `@types/react`, `@types/react-dom`.

- [ ] **Step 2: Create package manifest after approval**

```json
{
  "name": "LLM-Lab-console",
  "private": true,
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "tsc -b && vite build",
    "typecheck": "tsc -b --pretty false",
    "test": "vitest",
    "test:run": "vitest run",
    "e2e": "playwright test"
  }
}
```

Install with the repository-selected package manager; if none exists, use `npm install` in `console/` and commit the generated lockfile when Git becomes available.

- [ ] **Step 3: Configure development proxy and strict TypeScript**

```ts
export default defineConfig({
  plugins: [react()],
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  server: {
    proxy: {
      "/api/console/v1": "http://127.0.0.1:8765",
      "/ws/console/v1": { target: "ws://127.0.0.1:8765", ws: true }
    }
  },
  test: { environment: "jsdom", setupFiles: ["./src/test/setup.ts"] }
});
```

- [ ] **Step 4: Verify clean toolchain**

Run: `npm run typecheck && npm run test:run && npm run build` from `console/`.

Expected: zero tests pass, typecheck succeeds, and `console/dist/index.html` exists.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `build(console): add typescript frontend workspace`.

### Task 2: Design tokens, adaptive theme, and application shell

**Files:**
- Create: `console/src/app/App.tsx`
- Create: `console/src/app/routes.tsx`
- Create: `console/src/app/providers.tsx`
- Create: `console/src/theme/tokens.css`
- Create: `console/src/theme/themeStore.ts`
- Create: `console/src/components/layout/AppShell.tsx`
- Create: `console/src/features/placeholder/PlaceholderPage.tsx`
- Create: `console/src/theme/themeStore.test.ts`
- Create: `console/src/components/layout/AppShell.test.tsx`

**Interfaces:**
- Produces `ThemePreference = "system" | "light" | "dark"`, `useThemeStore`, and `AppShell`.
- Routes all twelve approved functional areas with real labels and placeholder contents.

- [ ] **Step 1: Write failing theme and navigation tests**

```ts
it("falls back to system for an invalid persisted theme", () => {
  localStorage.setItem("LLM-Lab.theme", "neon");
  expect(readThemePreference()).toBe("system");
});

it("renders all approved navigation destinations", () => {
  renderApp();
  for (const label of ["总览", "任务中心", "数据中心", "配置中心", "训练实验", "Checkpoint", "评估中心", "模型试验场", "推理服务", "资源基准", "系统监控", "事件与告警"])
    expect(screen.getByRole("link", { name: label })).toBeVisible();
});
```

- [ ] **Step 2: Run and confirm failure**

Run: `npm run test:run -- src/theme/themeStore.test.ts src/components/layout/AppShell.test.tsx`

Expected: missing modules.

- [ ] **Step 3: Implement semantic themes and shell**

Define tokens for backgrounds, surfaces, borders, text, focus, running, paused, success, warning, danger, and chart series. Apply `data-theme` to `<html>`; for `system`, subscribe to `matchMedia("(prefers-color-scheme: dark)")`. The shell contains skip-link, sidebar, top connection/resource bar, main landmark, and responsive overflow behavior.

- [ ] **Step 4: Run tests and accessibility smoke**

Run: `npm run test:run -- src/theme/themeStore.test.ts src/components/layout/AppShell.test.tsx`

Run: `npm run typecheck`

Expected: all pass with no implicit `any`.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console-ui): add adaptive operations shell`.

### Task 3: Generated API types, HTTP client, and ordered event stream

**Files:**
- Create: `console/src/api/types.ts`
- Create: `console/src/api/http.ts`
- Create: `console/src/api/queryKeys.ts`
- Create: `console/src/api/eventStream.ts`
- Create: `console/src/api/eventStream.test.ts`
- Create: `console/src/api/http.test.ts`

**Interfaces:**
- Produces `ConsoleApi`, `Task`, `TaskDetail`, `Bootstrap`, `ConsoleEvent`, `ApiError`.
- Produces `EventStream.connect(cursor, onEvent, onResync, onConnection)`.

- [ ] **Step 1: Write failing client-order tests**

```ts
it("ignores an event at or below the applied cursor", () => {
  const state = applyIncoming({ cursor: 9 }, { cursor: 8, type: "task.updated", payload: {} });
  expect(state.cursor).toBe(9);
});

it("requests resync when cursor jumps", () => {
  expect(classifyCursor(4, 7)).toBe("gap");
});

it("sends idempotency key on task creation", async () => {
  await api.createTask({ type: "doctor" }, "key-1");
  expect(fetchMock).toHaveBeenCalledWith(expect.anything(), expect.objectContaining({ headers: expect.objectContaining({ "Idempotency-Key": "key-1" }) }));
});
```

- [ ] **Step 2: Run and confirm failure**

Run: `npm run test:run -- src/api`

Expected: missing clients.

- [ ] **Step 3: Implement strict client behavior**

Map non-2xx responses to `ApiError`; never treat network failure as an empty list. Persist only the last confirmed event cursor in session storage. On `resync_required` or a cursor gap, close the socket, invalidate active queries, fetch events after the confirmed cursor, then reconnect.

- [ ] **Step 4: Run API tests**

Run: `npm run test:run -- src/api && npm run typecheck`

Expected: all pass.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console-ui): add resilient api clients`.

### Task 4: Task center, live actions, and virtualized logs

**Files:**
- Create: `console/src/features/tasks/api.ts`
- Create: `console/src/features/tasks/TaskListPage.tsx`
- Create: `console/src/features/tasks/TaskDetailDrawer.tsx`
- Create: `console/src/features/tasks/TaskActions.tsx`
- Create: `console/src/features/tasks/VirtualLog.tsx`
- Create: `console/src/features/tasks/tasks.test.tsx`

**Interfaces:**
- Consumes `ConsoleApi`, Query keys, connection state, and server `allowed_actions`.
- Produces task table/detail/action UI reused by training and dashboard pages.

- [ ] **Step 1: Write failing critical-flow tests**

```ts
it("disables mutations while disconnected but preserves task details", () => {
  renderTask({ state: "running", allowed_actions: ["pause"] }, { connection: "offline" });
  expect(screen.getByText("running")).toBeVisible();
  expect(screen.getByRole("button", { name: "安全暂停" })).toBeDisabled();
});

it("renders only a bounded log window", () => {
  render(<VirtualLog lines={makeLines(100_000)} viewportRows={80} />);
  expect(screen.getAllByTestId("log-line").length).toBeLessThan(200);
});
```

- [ ] **Step 2: Run and confirm failure**

Run: `npm run test:run -- src/features/tasks/tasks.test.tsx`

Expected: task components missing.

- [ ] **Step 3: Implement task views and confirmations**

Use server-provided actions only. Pause copy states that saving happens at the next optimizer boundary. Terminate confirmation presents graceful behavior; hard kill remains absent until Phase 3 backend supports it. Fetch logs by byte offset in bounded chunks and discard DOM rows outside the viewport.

- [ ] **Step 4: Run task tests**

Run: `npm run test:run -- src/features/tasks && npm run typecheck`

Expected: all pass.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console-ui): add live task center`.

### Task 5: Configuration and data centers

**Files:**
- Create: `llm_lab/console/api/configs.py`
- Create: `llm_lab/console/api/data.py`
- Create: `tests/console/test_config_data_api.py`
- Create: `console/src/features/config/ConfigPage.tsx`
- Create: `console/src/features/config/configForm.ts`
- Create: `console/src/features/config/configForm.test.ts`
- Create: `console/src/features/data/DataPage.tsx`
- Create: `console/src/features/data/DataPage.test.tsx`

**Interfaces:**
- Backend produces `/configs`, `/configs/validate`, `/configs/resolve`, `/data`, `/data/{id}`.
- Frontend produces typed config editor, four-source resolved-value table, read-only YAML preview, and manifest summary.

- [ ] **Step 1: Write failing backend and frontend tests**

```python
def test_config_api_returns_field_paths(auth_client):
    response = auth_client.post(
        "/api/console/v1/configs/validate", json={"pretrain": {"epochs": 0}}
    )
    assert response.status_code == 422
    assert response.json()["field_errors"][0]["path"] == "pretrain.epochs"
```

```ts
it("preserves falsy values during serialization", () => {
  expect(toPayload({ offline: false, warmup: 0, optionalNote: "" })).toEqual({ offline: false, warmup: 0, optionalNote: null });
});
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_config_data_api.py -v`

Run: `npm run test:run -- src/features/config src/features/data`

Expected: routes and views missing.

- [ ] **Step 3: Implement safe read/validate/resolve APIs and views**

Expose named project configs only; reject arbitrary paths. Return user, profile, hardware-auto, final value, and source for each resolved setting. Data endpoints read manifests and derived summaries only, never raw arbitrary files. Implement accessible labeled inputs and a read-only YAML representation generated from validated state.

- [ ] **Step 4: Run config/data tests**

Run: `uv run pytest tests/console/test_config_data_api.py -v`

Run: `npm run test:run -- src/features/config src/features/data && npm run typecheck`

Expected: all pass.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console): add config and data centers`.

### Task 6: Dashboard and onboarding for doctor/prepare

**Files:**
- Create: `console/src/features/dashboard/DashboardPage.tsx`
- Create: `console/src/features/onboarding/OnboardingPanel.tsx`
- Create: `console/src/features/doctor/DoctorResult.tsx`
- Create: `console/src/features/prepare/PrepareTaskForm.tsx`
- Create: `console/src/features/dashboard/dashboard.test.tsx`
- Create: `console/e2e/doctor-prepare.spec.ts`
- Create: `console/playwright.config.ts`

**Interfaces:**
- Consumes task APIs and bootstrap capabilities.
- Produces first-run route `doctor -> config/data check -> prepare`, without blocking direct navigation.

- [ ] **Step 1: Write failing dashboard tests**

```ts
it("starts doctor with a stable idempotency key", async () => {
  renderDashboard();
  await user.click(screen.getByRole("button", { name: "运行环境检查" }));
  expect(api.createTask).toHaveBeenCalledWith({ type: "doctor" }, expect.stringMatching(/^doctor-/));
});

it("keeps advanced navigation available during onboarding", () => {
  renderDashboard({ firstRun: true });
  expect(screen.getByRole("link", { name: "任务中心" })).toBeVisible();
});
```

- [ ] **Step 2: Run and confirm failure**

Run: `npm run test:run -- src/features/dashboard`

Expected: missing dashboard.

- [ ] **Step 3: Implement dashboard and mocked E2E fixture**

Show environment health, current tasks, resource summary placeholders, recent runs, alerts, and quick actions. Onboarding state derives from server facts, not a dismiss-only local flag. Add a Playwright fixture that fulfills bootstrap/tasks/events so the critical UI journey is deterministic without GPU or network.

- [ ] **Step 4: Run UI tests and E2E**

Run: `npm run test:run && npm run e2e && npm run build`

Expected: tests pass and production bundle builds.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console-ui): add dashboard onboarding`.

### Task 7: Serve production assets from FastAPI

**Files:**
- Create: `llm_lab/console/static/.gitkeep`
- Create: `llm_lab/console/static_assets.py`
- Modify: `llm_lab/console/app.py`
- Modify: `pyproject.toml`
- Create: `tests/console/test_static_assets.py`

**Interfaces:**
- Produces SPA fallback for non-API routes, immutable caching for hashed assets, and no caching for `index.html`.

- [ ] **Step 1: Write failing static tests**

```python
def test_spa_route_returns_index(auth_client):
    response = auth_client.get("/training")
    assert response.status_code == 200
    assert "text/html" in response.headers["content-type"]


def test_api_404_is_not_spa_html(auth_client):
    response = auth_client.get("/api/console/v1/not-real")
    assert response.status_code == 404
    assert response.headers["content-type"].startswith("application/json")
```

- [ ] **Step 2: Run and confirm failure**

Run: `uv run pytest tests/console/test_static_assets.py -v`

Expected: UI assets not served.

- [ ] **Step 3: Implement package assets and copy build output**

Add `llm_lab.console = ["static/**/*"]` package data. Use a deterministic build step that clears only `llm_lab/console/static/assets` after validating the target path, then copies `console/dist`. Mount static fallback after API routes.

- [ ] **Step 4: Run complete phase verification**

Run: `npm run test:run && npm run build` in `console/`.

Run: `uv run pytest -q` in project root.

Expected: all frontend and Python tests pass; `uv run LLM-Lab console` serves the SPA without a Node process.

- [ ] **Step 5: Record checkpoint**

If Git exists: commit with `feat(console): package web dashboard`.

## Phase 2 Exit Criteria

- Operations-cockpit navigation, dual themes, task center, dashboard, configuration, data, doctor, and prepare are usable.
- Browser reconnect/resync, offline mutation lockout, long logs, falsy config values, and production SPA routing have passing tests.
- Production runtime uses FastAPI only; Node is build/development tooling.
