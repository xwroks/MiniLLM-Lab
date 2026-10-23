import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";

import { AppShell } from "@/components/layout/AppShell";
import { DashboardPage } from "./DashboardPage";

describe("dashboard onboarding", () => {
  it("starts doctor with a stable idempotency key", async () => {
    const api = { createTask: vi.fn().mockResolvedValue({ id: "doctor-1" }) };
    render(<DashboardPage api={api} />);
    await userEvent.click(screen.getByRole("button", { name: "运行环境检查" }));
    expect(api.createTask).toHaveBeenCalledWith(
      { type: "doctor" },
      expect.stringMatching(/^doctor-/),
    );
  });

  it("keeps advanced navigation available during onboarding", () => {
    render(
      <MemoryRouter>
        <AppShell connection="online"><DashboardPage firstRun /></AppShell>
      </MemoryRouter>,
    );
    expect(screen.getByRole("link", { name: "任务中心" })).toBeVisible();
    expect(screen.getByText("首次运行引导")).toBeVisible();
  });
});
