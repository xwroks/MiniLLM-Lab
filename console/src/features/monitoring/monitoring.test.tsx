import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { SystemMonitorView } from "./SystemMonitorPage";

describe("系统监控", () => {
  it("明确显示 GPU 遥测不可用而非伪造零值", () => {
    render(<SystemMonitorView host={[]} gpu={{ capability: "unsupported", items: [] }} />);
    expect(screen.getByText("当前环境不支持 GPU 遥测")).toBeVisible();
  });
});
