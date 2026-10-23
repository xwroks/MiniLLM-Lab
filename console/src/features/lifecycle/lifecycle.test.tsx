import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import type { Task } from "@/api/types";
import { TaskActions } from "@/features/tasks/TaskActions";
import { TrainingStatus } from "@/features/training/TrainingPage";

function task(overrides: Partial<Task>): Task {
  return {
    id: "train-1",
    type: "train.pretrain",
    display_name: "预训练",
    state: "running",
    resource_class: "gpu_exclusive",
    spec: {},
    run_id: null,
    created_at: new Date(0).toISOString(),
    updated_at: new Date(0).toISOString(),
    allowed_actions: [],
    ...overrides,
  };
}

describe("训练生命周期", () => {
  it("区分正在安全暂停和已暂停", () => {
    render(<TrainingStatus task={task({ state: "pausing" })} />);
    expect(screen.getByText("正在安全暂停，等待更新边界并保存 checkpoint")).toBeVisible();
  });

  it("强制终止要求二次确认", () => {
    const act = vi.fn();
    render(
      <TaskActions
        task={task({ state: "pausing", allowed_actions: ["force_terminate"] })}
        connection="online"
        onAction={act}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "强制终止" }));
    expect(screen.getByRole("dialog", { name: "可能丢失当前未保存进度" })).toBeVisible();
    expect(act).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "确认强制终止" }));
    expect(act).toHaveBeenCalledWith("force_terminate");
  });
});
