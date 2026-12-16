import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { ReactNode } from "react";

import { AppShell } from "@/components/layout/AppShell";
import { TrainingForm } from "@/features/training/TrainingForm";
import { consoleApi } from "@/features/tasks/api";
import { I18nProvider } from "./I18nProvider";
import { LOCALE_STORAGE_KEY, readLocale } from "./locale";
import { noticeFromError, noticeKey, noticeText, resolveNotice } from "./notice";
import { translate, type MessageKey } from "./dictionary";

function renderShell(children: ReactNode = null) {
  return render(
    <I18nProvider>
      <MemoryRouter>
        <AppShell connection="online">{children}</AppShell>
      </MemoryRouter>
    </I18nProvider>,
  );
}

const CHINESE_NAV = [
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
];
const ENGLISH_NAV = [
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
];

describe("I18nProvider", () => {
  beforeEach(() => {
    localStorage.clear();
    document.documentElement.lang = "zh-CN";
    document.title = "MiniLLM-Lab 训练控制台";
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("renders Chinese by default and switches live to English, persisting the preference", async () => {
    const { unmount } = renderShell();

    expect(document.documentElement.lang).toBe("zh-CN");
    expect(document.title).toBe("MiniLLM-Lab 训练控制台");
    expect(localStorage.getItem(LOCALE_STORAGE_KEY)).toBeNull();
    for (const label of CHINESE_NAV) {
      expect(screen.getByRole("link", { name: label })).toBeVisible();
    }
    expect(screen.getByRole("link", { name: "跳到主要内容" })).toBeVisible();
    expect(screen.getByText("单机训练控制台")).toBeVisible();
    expect(screen.getByText("控制平面已连接")).toBeVisible();
    expect(screen.getByLabelText("主题")).toHaveValue("system");
    expect(screen.getByRole("combobox", { name: "主题" })).toBeVisible();
    expect(screen.getByRole("navigation", { name: "主导航" })).toBeVisible();

    const switcher = screen.getByTestId("lang-switch");
    expect(switcher).toHaveTextContent("English");
    expect(switcher).toHaveAccessibleName("切换到英文");
    expect(switcher).toHaveAttribute("title", "切换到英文");

    await userEvent.click(switcher);

    expect(document.documentElement.lang).toBe("en");
    expect(document.title).toBe("MiniLLM-Lab Training Console");
    expect(localStorage.getItem(LOCALE_STORAGE_KEY)).toBe("en");
    expect(readLocale()).toBe("en");
    for (const label of ENGLISH_NAV) {
      expect(screen.getByRole("link", { name: label })).toBeVisible();
    }
    expect(screen.getByRole("link", { name: "Skip to main content" })).toBeVisible();
    expect(screen.getByText("Single-machine training console")).toBeVisible();
    expect(screen.getByText("Control plane connected")).toBeVisible();
    expect(screen.getByRole("combobox", { name: "Theme" })).toHaveValue("system");
    expect(screen.getByRole("navigation", { name: "Main navigation" })).toBeVisible();
    const enSwitcher = screen.getByTestId("lang-switch");
    expect(enSwitcher).toHaveTextContent("中文");
    expect(enSwitcher).toHaveAccessibleName("Switch to Chinese");
    expect(enSwitcher).toHaveAttribute("title", "Switch to Chinese");

    // A fresh mount reads the persisted preference on startup.
    unmount();
    renderShell();
    expect(screen.getByRole("link", { name: "Overview" })).toBeVisible();
    expect(document.documentElement.lang).toBe("en");
    expect(document.title).toBe("MiniLLM-Lab Training Console");

    // Switching back to Chinese persists "zh" and restores Chinese chrome.
    await userEvent.click(screen.getByTestId("lang-switch"));
    expect(localStorage.getItem(LOCALE_STORAGE_KEY)).toBe("zh");
    expect(readLocale()).toBe("zh");
    expect(screen.getByRole("link", { name: "总览" })).toBeVisible();
    expect(document.documentElement.lang).toBe("zh-CN");
    expect(document.title).toBe("MiniLLM-Lab 训练控制台");
  });

  it("starts in English for a stored en preference and ignores invalid stored values", () => {
    localStorage.setItem(LOCALE_STORAGE_KEY, "en");
    const first = renderShell();
    expect(screen.getByRole("link", { name: "Overview" })).toBeVisible();
    expect(document.documentElement.lang).toBe("en");
    expect(document.title).toBe("MiniLLM-Lab Training Console");
    first.unmount();

    localStorage.setItem(LOCALE_STORAGE_KEY, "klingon");
    renderShell();
    expect(screen.getByRole("link", { name: "总览" })).toBeVisible();
    expect(document.documentElement.lang).toBe("zh-CN");
    expect(document.title).toBe("MiniLLM-Lab 训练控制台");
  });

  it("keeps form state and re-localizes client-generated status messages across a switch", async () => {
    const spy = vi.spyOn(consoleApi, "createTask").mockResolvedValue({ id: "task-1" } as never);
    renderShell(<TrainingForm />);

    await userEvent.selectOptions(screen.getByRole("combobox", { name: "阶段" }), "sft");
    expect(screen.getByText("依赖：预处理数据、上游 checkpoint")).toBeVisible();
    await userEvent.click(screen.getByRole("button", { name: "创建训练任务" }));

    expect(await screen.findByText("训练任务已创建")).toBeVisible();
    expect(spy).toHaveBeenLastCalledWith(
      expect.objectContaining({ type: "train.sft", display_name: "SFT 训练" }),
      expect.stringMatching(/^train-/),
    );

    await userEvent.click(screen.getByTestId("lang-switch"));

    expect(screen.getByRole("heading", { name: "New training" })).toBeVisible();
    expect(screen.getByRole("combobox", { name: "Stage" })).toHaveValue("sft");
    expect(screen.getByRole("combobox", { name: "Resource profile" })).toHaveValue("minimal");
    expect(screen.getByText("Dependencies: Processed data, Upstream checkpoint")).toBeVisible();
    expect(
      screen.getByText("Resource: GPU exclusive; falls back to CPU per the runtime plan when CUDA is unavailable"),
    ).toBeVisible();
    expect(screen.getByRole("button", { name: "Create training task" })).toBeVisible();
    // The previously created status message follows the live language switch.
    expect(screen.getByText("Training task created")).toBeVisible();

    await userEvent.click(screen.getByRole("button", { name: "Create training task" }));
    await waitFor(() =>
      expect(spy).toHaveBeenLastCalledWith(
        expect.objectContaining({ type: "train.sft", display_name: "SFT training" }),
        expect.stringMatching(/^train-/),
      ),
    );
    expect(await screen.findByText("Training task created")).toBeVisible();

    // Switching back keeps the selected form values.
    await userEvent.click(screen.getByTestId("lang-switch"));
    expect(screen.getByRole("heading", { name: "新建训练" })).toBeVisible();
    expect(screen.getByRole("combobox", { name: "阶段" })).toHaveValue("sft");
    expect(screen.getByText("训练任务已创建")).toBeVisible();
  });

  it("keeps switching live when localStorage is unavailable", async () => {
    const getItem = vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("storage blocked");
    });
    const setItem = vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("storage blocked");
    });

    renderShell();
    expect(screen.getByRole("link", { name: "总览" })).toBeVisible();
    expect(document.documentElement.lang).toBe("zh-CN");

    await userEvent.click(screen.getByTestId("lang-switch"));

    expect(screen.getByRole("link", { name: "Overview" })).toBeVisible();
    expect(document.documentElement.lang).toBe("en");
    expect(document.title).toBe("MiniLLM-Lab Training Console");
    expect(getItem).toHaveBeenCalled();
    expect(setItem).toHaveBeenCalledWith(LOCALE_STORAGE_KEY, "en");
  });

  it("provides a default-safe Chinese fallback when rendered without a provider", () => {
    render(<TrainingForm />);
    expect(screen.getByRole("heading", { name: "新建训练" })).toBeVisible();
    expect(screen.getByRole("button", { name: "创建训练任务" })).toBeVisible();
  });

  it("resolves Notice values with the active translator", () => {
    const t = (key: MessageKey, params?: Record<string, string | number>) => translate("en", key, params);
    expect(resolveNotice(t, noticeKey("training.form.created"))).toBe("Training task created");
    expect(resolveNotice(t, noticeKey("tasks.loadError", { message: "boom" }))).toBe("Failed to load tasks: boom");
    expect(resolveNotice(t, noticeText("backend detail"))).toBe("backend detail");
    expect(resolveNotice(t, noticeFromError("opaque", "common.createFailed"))).toBe("Failed to create task");
    expect(resolveNotice(t, noticeFromError(new Error("backend detail"), "common.createFailed"))).toBe("backend detail");
    expect(resolveNotice(t, null, "fallback")).toBe("fallback");
  });
});
