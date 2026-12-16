import { expect, test, type BrowserContext, type Page } from "playwright/test";

const CHINESE = /[\u3400-\u9fff]/;

/** Scan visible text and user-facing attributes for leftover Chinese (excluding the switch button). */
async function untranslatedChinese(page: Page): Promise<string[]> {
  return page.evaluate(() => {
    const han = /[\u3400-\u9fff]/;
    const found: string[] = [];
    const switcher = document.querySelector('[data-testid="lang-switch"]');
    const insideSwitcher = (node: Node | null) => Boolean(switcher && node && (node === switcher || switcher.contains(node)));
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    let node: Node | null;
    while ((node = walker.nextNode())) {
      const text = (node.textContent ?? "").trim();
      if (!text || !han.test(text) || insideSwitcher(node.parentElement)) continue;
      found.push(`text: ${text}`);
    }
    for (const element of Array.from(document.querySelectorAll("[aria-label], [title], [placeholder], [alt]"))) {
      if (insideSwitcher(element)) continue;
      for (const attribute of ["aria-label", "title", "placeholder", "alt"]) {
        const value = element.getAttribute(attribute);
        if (value && han.test(value)) found.push(`@${attribute}: ${value}`);
      }
    }
    if (han.test(document.title)) found.push(`title: ${document.title}`);
    return found;
  });
}

function task(overrides: Record<string, unknown> = {}) {
  return {
    id: "t1",
    type: "train.pretrain",
    display_name: "Pretrain run",
    state: "running",
    resource_class: "gpu_exclusive",
    spec: {},
    run_id: null,
    created_at: "2026-01-01T00:00:00Z",
    updated_at: "2026-01-01T00:00:00Z",
    allowed_actions: ["pause", "force_terminate"],
    ...overrides,
  };
}

async function installMocks(context: BrowserContext) {
  await context.addInitScript(() => {
    class MockSocket {
      onopen: ((event: unknown) => void) | null = null;
      onclose: ((event: unknown) => void) | null = null;
      onerror: ((event: unknown) => void) | null = null;
      onmessage: ((event: unknown) => void) | null = null;
      close() {}
      constructor() {
        setTimeout(() => this.onopen?.({}), 0);
      }
    }
    Object.defineProperty(window, "WebSocket", { value: MockSocket });
  });

  await context.route("**/api/console/v1/**", async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace("/api/console/v1", "");
    const method = request.method();
    const json = (body: unknown, status = 200) =>
      route.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });

    if (path === "/tasks" && method === "POST") {
      const spec = request.postDataJSON() as Record<string, unknown>;
      return json(
        task({
          id: "created-1",
          type: String(spec.type),
          display_name: String(spec.display_name ?? "Created task"),
          state: "queued",
          allowed_actions: [],
        }),
        201,
      );
    }
    if (path === "/tasks") {
      return json({
        items: [
          task(),
          task({ id: "t2", type: "train.sft", display_name: "SFT run", state: "paused", allowed_actions: ["resume"] }),
        ],
      });
    }
    if (path.endsWith("/events")) return json({ items: [], next_cursor: 0 });
    if (path.endsWith("/logs")) return json({ text: "step 1 loss 1.25", next_offset: 11, eof: false });
    if (path === "/configs") return json({ items: [{ id: "user", name: "user.yaml", yaml: "model:\n  name: tiny\n" }] });
    if (path === "/configs/file/validate") return json({ valid: true });
    if (path === "/configs/file/resolve") return json({ valid: true, runtime: { device: "cpu" } });
    if (path === "/data") {
      return json({ items: [{ id: "d1", name: "pretrain.jsonl", stage: "pretrain", count: 128, seq_len: 64, valid: true }] });
    }
    if (path === "/checkpoints") {
      return json({
        items: [
          {
            id: "cp1",
            name: "pretrain_best.pth",
            kind: "checkpoint",
            canonical_path: "checkpoints/pretrain_best.pth",
            relative_path: "pretrain_state/pretrain_best.pth",
            fingerprint: "abcdef1234567890",
            metadata: { size: 1024 },
            observed_at: "2026-01-01T00:00:00Z",
          },
        ],
      });
    }
    if (path.startsWith("/checkpoints/") && path.endsWith("/validate")) {
      return json({ valid: true, metadata: { size: 1024 } });
    }
    if (path === "/services") {
      return json({
        items: [
          {
            id: "svc1",
            state: "running",
            url: "http://127.0.0.1:8998",
            checkpoint_id: "cp1",
            max_concurrency: 1,
          },
        ],
      });
    }
    if (path.startsWith("/system/telemetry")) {
      if (url.searchParams.get("scope") === "gpu") return json({ capability: "unsupported", items: [] });
      return json({
        capability: "available",
        items: [
          {
            occurred_at: "2026-01-01T00:00:00Z",
            metrics: { disk_used_percent: 42.5 },
            capabilities: ["disk"],
          },
        ],
      });
    }
    if (path === "/alerts") {
      return json({
        items: [
          {
            id: "a1",
            code: "disk_pressure",
            severity: "warning",
            state: "active",
            first_seen_at: "2026-01-01T00:00:00Z",
            last_seen_at: "2026-01-01T00:00:00Z",
            details: { scope: "host", scope_id: "local" },
          },
        ],
      });
    }
    return json({});
  });
}

test("defaults to Chinese, switches live to English, and persists across reloads", async ({ page, context }) => {
  await installMocks(context);
  await page.goto("/?token=e2e-token");

  // Default Chinese: document, shell, dashboard.
  await expect(page.locator("html")).toHaveAttribute("lang", "zh-CN");
  await expect(page).toHaveTitle("MiniLLM-Lab 训练控制台");
  expect(await page.evaluate(() => localStorage.getItem("llm-lab.lang"))).toBeNull();
  await expect(page.getByRole("link", { name: "跳到主要内容" })).toBeVisible();
  await expect(page.getByText("单机训练控制台")).toBeVisible();
  await expect(page.locator(".connection")).toHaveText("控制平面已连接");
  await expect(page.getByLabel("主题")).toHaveValue("system");
  await expect(page.getByRole("link", { name: "任务中心" })).toBeVisible();
  await expect(page.getByRole("link", { name: "事件与告警" })).toBeVisible();
  await expect(page.getByTestId("lang-switch")).toHaveText("English");
  await expect(page.getByRole("button", { name: "切换到英文" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 1, name: "总览" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 2, name: "首次运行引导" })).toBeVisible();
  await expect(page.getByRole("button", { name: "运行环境检查" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 3, name: "当前任务" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 3, name: "资源状态" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 3, name: "告警" })).toBeVisible();

  // Switch to English in place: no reload, UI updates live, preference persisted.
  await page.evaluate(() => {
    (window as unknown as Record<string, unknown>).__noReloadMarker = "kept";
  });
  await page.getByTestId("lang-switch").click();
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(page).toHaveTitle("MiniLLM-Lab Training Console");
  await expect.poll(() => page.evaluate(() => localStorage.getItem("llm-lab.lang"))).toBe("en");
  expect(await page.evaluate(() => (window as unknown as Record<string, unknown>).__noReloadMarker)).toBe("kept");

  for (const label of [
    "Overview",
    "Task Center",
    "Data Center",
    "Config Center",
    "Training",
    "Checkpoint",
    "Evaluation Center",
    "Playground",
    "Inference Services",
    "Resource Benchmark",
    "System Monitor",
    "Events & Alerts",
  ]) {
    await expect(page.getByRole("link", { name: label })).toBeVisible();
  }
  await expect(page.getByRole("link", { name: "Skip to main content" })).toBeVisible();
  await expect(page.getByText("Single-machine training console")).toBeVisible();
  await expect(page.locator(".connection")).toHaveText("Control plane connected");
  await expect(page.getByLabel("Theme")).toHaveValue("system");
  const switchEn = page.getByTestId("lang-switch");
  await expect(switchEn).toHaveText("中文");
  await expect(page.getByRole("button", { name: "Switch to Chinese" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 1, name: "Overview" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 2, name: "First-run onboarding" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Run environment check" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 3, name: "Current tasks" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 3, name: "Resource status" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 3, name: "Alerts" })).toBeVisible();
  expect(await untranslatedChinese(page)).toEqual([]);

  // Reload: persisted English is active before/after React boots.
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(page).toHaveTitle("MiniLLM-Lab Training Console");
  await expect(page.getByRole("heading", { level: 1, name: "Overview" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Task Center" })).toBeVisible();
  await expect(page.getByTestId("lang-switch")).toHaveText("中文");

  // Switch back to Chinese and persist that too.
  await page.getByTestId("lang-switch").click();
  await expect(page.locator("html")).toHaveAttribute("lang", "zh-CN");
  await expect(page).toHaveTitle("MiniLLM-Lab 训练控制台");
  await expect.poll(() => page.evaluate(() => localStorage.getItem("llm-lab.lang"))).toBe("zh");
  await expect(page.getByRole("heading", { level: 1, name: "总览" })).toBeVisible();
  await expect(page.getByRole("link", { name: "任务中心" })).toBeVisible();
  await expect(page.getByTestId("lang-switch")).toHaveText("English");
});

test("localizes shell, pages, dialogs, forms, tables, and chart labels in English", async ({ page, context }) => {
  await installMocks(context);
  await page.goto("/?token=e2e-token");
  await page.getByTestId("lang-switch").click();
  await expect(page.locator("html")).toHaveAttribute("lang", "en");

  const go = async (link: string, heading: string) => {
    await page.getByRole("link", { name: link }).click();
    await expect(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
  };

  // Task Center: table, detail drawer, confirm dialog.
  await go("Task Center", "Task Center");
  for (const header of ["Name", "Type", "State", "Resource", "Actions"]) {
    await expect(page.getByRole("columnheader", { name: header })).toBeVisible();
  }
  await expect(page.getByRole("cell", { name: "Pretrain run" })).toBeVisible();
  await page.getByRole("button", { name: "Details" }).first().click();
  const drawer = page.getByRole("complementary", { name: "Task details" });
  await expect(drawer).toBeVisible();
  await expect(drawer.getByText("Task ID")).toBeVisible();
  await expect(drawer.getByText("Updated")).toBeVisible();
  await expect(drawer.getByRole("heading", { name: "Run logs" })).toBeVisible();
  await expect(drawer.getByRole("button", { name: "Safe pause" })).toBeVisible();
  await drawer.getByRole("button", { name: "Force terminate" }).click();
  const dialog = page.getByRole("dialog", { name: "Unsaved progress may be lost" });
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole("heading", { name: "Unsaved progress may be lost" })).toBeVisible();
  await expect(dialog.getByRole("button", { name: "Back" })).toBeVisible();
  await expect(dialog.getByRole("button", { name: "Confirm force termination" })).toBeVisible();
  await dialog.getByRole("button", { name: "Back" }).click();
  await expect(dialog).toBeHidden();
  await expect(drawer.getByRole("button", { name: "Close" })).toBeVisible();
  await drawer.getByRole("button", { name: "Close" }).click();
  await expect(drawer).toBeHidden();
  expect(await untranslatedChinese(page)).toEqual([]);

  // Data Center.
  await go("Data Center", "Data Center");
  for (const header of ["Manifest", "Stage", "Samples", "Sequence Length", "Status"]) {
    await expect(page.getByRole("columnheader", { name: header })).toBeVisible();
  }
  await expect(page.getByRole("cell", { name: "Valid" })).toBeVisible();
  expect(await untranslatedChinese(page)).toEqual([]);

  // Config Center.
  await go("Config Center", "Config Center");
  await expect(page.getByRole("heading", { name: "YAML read-only preview" })).toBeVisible();
  await page.getByRole("button", { name: "Validate config" }).click();
  await expect(page.locator("pre.card")).toContainText('"valid": true');
  await page.getByRole("button", { name: "Resolve runtime plan" }).click();
  await expect(page.locator("pre.card")).toContainText('"device": "cpu"');
  expect(await untranslatedChinese(page)).toEqual([]);

  // Training: localized payload, live form-state preservation, live status message.
  await go("Training", "Training");
  await expect(page.getByRole("heading", { name: "Training tasks" })).toBeVisible();
  await expect(page.getByRole("columnheader", { name: "Stage" })).toBeVisible();
  await expect(page.getByRole("cell", { name: "Training in progress" })).toBeVisible();
  await expect(page.getByRole("img", { name: "Training metrics chart" })).toBeVisible();
  await page.getByLabel("Stage").selectOption("sft");
  await expect(page.getByText("Dependencies: Processed data, Upstream checkpoint")).toBeVisible();
  await page.getByRole("button", { name: "Create training task" }).click();
  await expect(page.getByText("Training task created")).toBeVisible();

  await page.getByTestId("lang-switch").click();
  await expect(page.locator("html")).toHaveAttribute("lang", "zh-CN");
  await expect(page.getByRole("heading", { level: 1, name: "训练实验" })).toBeVisible();
  await expect(page.getByLabel("阶段")).toHaveValue("sft");
  await expect(page.getByText("训练任务已创建")).toBeVisible();
  await page.getByTestId("lang-switch").click();
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(page.getByLabel("Stage")).toHaveValue("sft");
  await expect(page.getByText("Training task created")).toBeVisible();
  expect(await untranslatedChinese(page)).toEqual([]);

  // Checkpoint.
  await go("Checkpoint", "Checkpoint");
  for (const header of ["File", "Size", "Fingerprint", "Actions"]) {
    await expect(page.getByRole("columnheader", { name: header })).toBeVisible();
  }
  await expect(page.getByRole("cell", { name: "pretrain_best.pth" })).toBeVisible();
  await page.getByRole("button", { name: "Isolated validation" }).click();
  await expect(page.locator("pre.card")).toContainText('"valid": true');
  await expect(page.getByRole("button", { name: "Delete" })).toBeVisible();
  expect(await untranslatedChinese(page)).toEqual([]);

  // Evaluation Center.
  await go("Evaluation Center", "Evaluation Center");
  await expect(page.getByText("Resource: GPU exclusive")).toBeVisible();
  await expect(page.getByText("Dependencies: Valid checkpoint, pretrain dataset")).toBeVisible();
  await page.getByLabel("Checkpoint").selectOption("pretrain_state/pretrain_best.pth");
  await page.getByRole("button", { name: "Start evaluation" }).click();
  await expect(page.getByText("Evaluation task created")).toBeVisible();
  expect(await untranslatedChinese(page)).toEqual([]);

  // Playground: prompt survives live switches; status message follows the locale.
  await go("Playground", "Playground");
  await page.getByLabel("Checkpoint").selectOption("pretrain_state/pretrain_best.pth");
  await page.getByLabel("Prompt").fill("hello tiny model");
  await page.getByRole("button", { name: "Start generation" }).click();
  await expect(page.locator("output")).toContainText("View streaming chunks in the Task Center.");
  await page.getByTestId("lang-switch").click();
  await expect(page.getByLabel("提示词")).toHaveValue("hello tiny model");
  await expect(page.locator("output")).toContainText("可在任务中心查看流式块。");
  await page.getByTestId("lang-switch").click();
  await expect(page.getByLabel("Prompt")).toHaveValue("hello tiny model");
  await expect(page.locator("output")).toContainText("View streaming chunks in the Task Center.");
  expect(await untranslatedChinese(page)).toEqual([]);

  // Inference Services.
  await go("Inference Services", "Inference Services");
  for (const header of ["URL", "State", "Example Request", "Actions"]) {
    await expect(page.getByRole("columnheader", { name: header })).toBeVisible();
  }
  await expect(page.getByRole("cell", { name: "http://127.0.0.1:8998", exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Stop" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Start service" })).toBeVisible();
  expect(await untranslatedChinese(page)).toEqual([]);

  // Resource Benchmark.
  await go("Resource Benchmark", "Resource Benchmark");
  await expect(page.getByText("Resource: Automatic CPU/GPU selection")).toBeVisible();
  await expect(page.getByText("Dependencies: Model config")).toBeVisible();
  await page.getByLabel("CUDA only").check();
  await expect(page.getByText("Resource: CUDA required")).toBeVisible();
  await page.getByRole("button", { name: "Run benchmark" }).click();
  await expect(page.getByText("Benchmark task created")).toBeVisible();
  expect(await untranslatedChinese(page)).toEqual([]);

  // System Monitor.
  await go("System Monitor", "System Monitor");
  await expect(page.getByRole("heading", { name: "Host and disk" })).toBeVisible();
  await expect(page.getByRole("img", { name: "Disk usage chart" })).toBeVisible();
  await expect(page.getByText("GPU telemetry is not supported in this environment")).toBeVisible();
  expect(await untranslatedChinese(page)).toEqual([]);

  // Events & Alerts.
  await go("Events & Alerts", "Events & Alerts");
  for (const header of ["Severity", "Code", "State", "Scope", "Last Seen"]) {
    await expect(page.getByRole("columnheader", { name: header })).toBeVisible();
  }
  await expect(page.getByRole("cell", { name: "disk_pressure" })).toBeVisible();
  expect(await untranslatedChinese(page)).toEqual([]);
});

test("applies the shared preference on a fresh page before React loads and falls back for invalid values", async ({ page, context }) => {
  await installMocks(context);
  await page.goto("/?token=e2e-token");
  await page.getByTestId("lang-switch").click();
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect.poll(() => page.evaluate(() => localStorage.getItem("llm-lab.lang"))).toBe("en");

  // A new tab in the same context shares localStorage; the inline boot script applies
  // <html lang> and the title even when React's entry module never loads.
  const bootOnly = await context.newPage();
  await bootOnly.route("**/src/main.tsx*", (route) => route.abort());
  await bootOnly.goto("/");
  await expect(bootOnly.locator("html")).toHaveAttribute("lang", "en");
  await expect(bootOnly).toHaveTitle("MiniLLM-Lab Training Console");
  await expect(bootOnly.locator("#root")).toBeEmpty();
  await bootOnly.close();

  // A fresh page with React reads the shared preference on startup.
  const fresh = await context.newPage();
  await fresh.goto("/");
  await expect(fresh.locator("html")).toHaveAttribute("lang", "en");
  await expect(fresh).toHaveTitle("MiniLLM-Lab Training Console");
  await expect(fresh.getByRole("heading", { level: 1, name: "Overview" })).toBeVisible();
  await expect(fresh.getByRole("link", { name: "Task Center" })).toBeVisible();
  await expect(fresh.getByTestId("lang-switch")).toHaveText("中文");
  expect(await untranslatedChinese(fresh)).toEqual([]);

  // An invalid stored value falls back to Chinese in both the boot script and React.
  const invalid = await context.newPage();
  await invalid.addInitScript(() => localStorage.setItem("llm-lab.lang", "fr"));
  await invalid.goto("/");
  await expect(invalid.locator("html")).toHaveAttribute("lang", "zh-CN");
  await expect(invalid).toHaveTitle("MiniLLM-Lab 训练控制台");
  await expect(invalid.getByRole("heading", { level: 1, name: "总览" })).toBeVisible();
  await invalid.close();
  await fresh.close();
});
