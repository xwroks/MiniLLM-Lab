import { expect, test } from "playwright/test";

test.beforeEach(async ({ page }) => {
  await page.route("**/api/console/v1/checkpoints", (route) => route.fulfill({
    contentType: "application/json",
    body: JSON.stringify({ items: [{ id: "cp-1", name: "pretrain_best.pth", kind: "checkpoint", canonical_path: "", fingerprint: "abc", metadata: { size: 1 }, observed_at: "" }] }),
  }));
  await page.route("**/api/console/v1/services", (route) => route.fulfill({ contentType: "application/json", body: JSON.stringify({ items: [] }) }));
  await page.route("**/api/console/v1/tasks", async (route) => {
    if (route.request().method() === "POST") {
      const spec = route.request().postDataJSON();
      await route.fulfill({ status: 201, contentType: "application/json", body: JSON.stringify({ id: "task-1", type: spec.type, display_name: "训练", state: "queued", resource_class: "gpu_exclusive", spec, run_id: null, created_at: "", updated_at: "", allowed_actions: [] }) });
    } else await route.fulfill({ contentType: "application/json", body: JSON.stringify({ items: [] }) });
  });
});

test("训练、评估、试验场和服务页面可从同一 checkpoint 工作流进入", async ({ page }) => {
  await page.goto("/?token=e2e-token");
  await page.getByRole("link", { name: "训练实验" }).click();
  await page.getByRole("button", { name: "创建训练任务" }).click();
  await expect(page.getByText("训练任务已创建")).toBeVisible();
  await page.getByRole("link", { name: "评估中心" }).click();
  await expect(page.getByRole("heading", { name: "评估中心" })).toBeVisible();
  await page.getByRole("link", { name: "模型试验场" }).click();
  await expect(page.getByRole("heading", { name: "模型试验场" })).toBeVisible();
  await page.getByRole("link", { name: "推理服务" }).click();
  await expect(page.getByRole("heading", { name: "推理服务" })).toBeVisible();
});
