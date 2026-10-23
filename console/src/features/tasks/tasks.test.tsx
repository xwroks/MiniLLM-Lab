import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import type { Task } from "@/api/types";
import { TaskActions } from "./TaskActions";
import { VirtualLog } from "./VirtualLog";

const task: Task = {
  id: "task-1",
  type: "train.pretrain",
  display_name: "预训练",
  state: "running",
  resource_class: "gpu_exclusive",
  spec: {},
  run_id: null,
  created_at: "2026-09-24T00:00:00Z",
  updated_at: "2026-09-24T00:00:01Z",
  allowed_actions: ["pause"],
};

describe("task controls", () => {
  it("disables mutations while disconnected but preserves status", () => {
    render(<TaskActions task={task} connection="offline" onAction={() => undefined} />);
    expect(screen.getByText("running")).toBeVisible();
    expect(screen.getByRole("button", { name: "安全暂停" })).toBeDisabled();
  });

  it("renders only a bounded log window", () => {
    const lines = Array.from({ length: 100_000 }, (_, index) => `line-${index}`);
    render(<VirtualLog lines={lines} viewportRows={80} />);
    expect(screen.getAllByTestId("log-line").length).toBeLessThanOrEqual(160);
  });
});
