import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it } from "vitest";

import { AppShell } from "./AppShell";

describe("AppShell", () => {
  it("renders every approved navigation destination", () => {
    render(
      <MemoryRouter>
        <AppShell connection="online">
          <p>内容</p>
        </AppShell>
      </MemoryRouter>,
    );

    for (const label of [
      "总览",
      "任务中心",
      "数据中心",
      "配置中心",
      "训练实验",
      "Checkpoint",
      "评估中心",
      "模型试验场",
      "推理服务",
      "资源基准",
      "系统监控",
      "事件与告警",
    ]) {
      expect(screen.getByRole("link", { name: label })).toBeVisible();
    }
  });

  it("exposes connection status as text", () => {
    render(
      <MemoryRouter>
        <AppShell connection="offline">内容</AppShell>
      </MemoryRouter>,
    );
    expect(screen.getByText("控制平面已断开")).toBeVisible();
  });
});
