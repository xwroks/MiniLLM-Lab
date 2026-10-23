import { expect, test } from "playwright/test";

test("首次引导可创建 doctor 且保留高级导航", async ({ page }) => {
  let createdType = "";
  await page.route("**/api/console/v1/tasks", async (route) => {
    createdType = route.request().postDataJSON().type;
    await route.fulfill({
      status: 201,
      contentType: "application/json",
      body: JSON.stringify({ id: "doctor-1", state: "queued" }),
    });
  });
  await page.goto("/?token=e2e-token");
  await expect(page.getByRole("link", { name: "任务中心" })).toBeVisible();
  await page.getByRole("button", { name: "运行环境检查" }).click();
  await expect.poll(() => createdType).toBe("doctor");
  await expect(page.getByText("任务创建完成，可在任务中心查看")).toBeVisible();
});

test("主题偏好可切换并持久化", async ({ page }) => {
  await page.goto("/?token=e2e-token");
  await page.getByLabel("主题").selectOption("dark");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page.reload();
  await expect(page.getByLabel("主题")).toHaveValue("dark");
});
