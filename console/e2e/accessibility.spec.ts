import { expect, test } from "playwright/test";

test("键盘可导航且危险确认获得焦点并可返回", async ({ page }) => {
  await page.route("**/api/console/v1/tasks", (route) => route.fulfill({ contentType: "application/json", body: JSON.stringify({ items: [{ id: "t1", type: "train.pretrain", display_name: "预训练", state: "pausing", resource_class: "gpu_exclusive", spec: {}, run_id: null, created_at: "2026-01-01", updated_at: "2026-01-01", allowed_actions: ["force_terminate"] }] }) }));
  await page.addInitScript(() => {
    class MockSocket { onopen = null; onclose = null; onerror = null; onmessage = null; close() {} constructor() { setTimeout(() => this.onopen?.({}), 0); } }
    Object.defineProperty(window, "WebSocket", { value: MockSocket });
  });
  await page.goto("/tasks?token=e2e-token");
  await page.getByRole("button", { name: "详情" }).click();
  await page.getByRole("button", { name: "强制终止" }).focus();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: "确认强制终止" })).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("button", { name: "强制终止" })).toBeFocused();
});
