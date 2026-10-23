import { expect, test } from "playwright/test";

test("WebSocket 恢复后状态文本独立于颜色显示", async ({ page }) => {
  await page.addInitScript(() => {
    class MockSocket { onopen = null; onclose = null; onerror = null; onmessage = null; close() {} constructor() { setTimeout(() => this.onopen?.({}), 0); } }
    Object.defineProperty(window, "WebSocket", { value: MockSocket });
  });
  await page.goto("/?token=e2e-token");
  await expect(page.locator(".connection")).toContainText("控制平面已连接");
});
