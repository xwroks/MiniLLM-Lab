import { describe, expect, it } from "vitest";

import indexHtml from "../../index.html?raw";
import { catalogs, en, formatMessage, translate, zh, type MessageKey } from "./dictionary";

const HAN = /[\u3400-\u9fff]/;
const ZH_KEYS = Object.keys(zh) as MessageKey[];
const EN_KEYS = Object.keys(en) as MessageKey[];

function placeholders(template: string): string[] {
  return [...template.matchAll(/\{([A-Za-z0-9_]+)\}/g)].map((match) => match[1]).sort();
}

describe("console message catalog", () => {
  it("defines the same keys in Chinese and English", () => {
    expect([...EN_KEYS].sort()).toEqual([...ZH_KEYS].sort());
    expect(Object.keys(catalogs).sort()).toEqual(["en", "zh"]);
  });

  it("has non-empty values for every key", () => {
    for (const key of ZH_KEYS) {
      expect(zh[key].trim().length, `zh ${key}`).toBeGreaterThan(0);
      expect(en[key].trim().length, `en ${key}`).toBeGreaterThan(0);
    }
  });

  it("keeps placeholders aligned between Chinese and English", () => {
    for (const key of ZH_KEYS) {
      expect(placeholders(en[key]), key).toEqual(placeholders(zh[key]));
    }
  });

  it("translates English without leftover Chinese except the switch-to-Chinese label", () => {
    const allowedCjk = new Set<MessageKey>(["lang.switch.label"]);
    for (const key of ZH_KEYS) {
      if (allowedCjk.has(key)) continue;
      expect(HAN.test(en[key]), `${key}: ${en[key]}`).toBe(false);
    }
    expect(en["lang.switch.label"]).toBe("中文");
  });

  it("uses the English edition wording on every major surface", () => {
    expect(en["meta.title"]).toBe("MiniLLM-Lab Training Console");
    expect(en["lang.switch.label"]).toBe("中文");
    expect(en["lang.switch.aria"]).toBe("Switch to Chinese");
    expect(en["shell.skipLink"]).toBe("Skip to main content");
    expect(en["shell.subtitle"]).toBe("Single-machine training console");
    expect(en["shell.nav.overview"]).toBe("Overview");
    expect(en["shell.nav.tasks"]).toBe("Task Center");
    expect(en["shell.nav.data"]).toBe("Data Center");
    expect(en["shell.nav.config"]).toBe("Config Center");
    expect(en["shell.nav.training"]).toBe("Training");
    expect(en["shell.nav.evaluation"]).toBe("Evaluation Center");
    expect(en["shell.nav.playground"]).toBe("Playground");
    expect(en["shell.nav.services"]).toBe("Inference Services");
    expect(en["shell.nav.benchmark"]).toBe("Resource Benchmark");
    expect(en["shell.nav.monitoring"]).toBe("System Monitor");
    expect(en["shell.nav.alerts"]).toBe("Events & Alerts");
    expect(en["dashboard.title"]).toBe("Overview");
    expect(en["onboarding.title"]).toBe("First-run onboarding");
    expect(en["tasks.title"]).toBe("Task Center");
    expect(en["tasks.action.pause"]).toBe("Safe pause");
    expect(en["tasks.action.force_terminate"]).toBe("Force terminate");
    expect(en["tasks.forceDialog.title"]).toBe("Unsaved progress may be lost");
    expect(en["config.title"]).toBe("Config Center");
    expect(en["data.title"]).toBe("Data Center");
    expect(en["training.title"]).toBe("Training");
    expect(en["training.status.pausing"]).toBe("Safely pausing; waiting for an update boundary to save a checkpoint");
    expect(en["checkpoints.title"]).toBe("Checkpoint");
    expect(en["evaluation.title"]).toBe("Evaluation Center");
    expect(en["playground.title"]).toBe("Playground");
    expect(en["services.title"]).toBe("Inference Services");
    expect(en["benchmark.title"]).toBe("Resource Benchmark");
    expect(en["monitoring.title"]).toBe("System Monitor");
    expect(en["monitoring.gpu.unsupported"]).toBe("GPU telemetry is not supported in this environment");
    expect(en["alerts.title"]).toBe("Events & Alerts");
    expect(en["review.title"]).toBe("Pre-launch check");
  });

  it("preserves the existing Chinese wording used by the default UI", () => {
    expect(zh["meta.title"]).toBe("MiniLLM-Lab 训练控制台");
    expect(zh["shell.nav.overview"]).toBe("总览");
    expect(zh["shell.connection.online"]).toBe("控制平面已连接");
    expect(zh["dashboard.doctorReady"]).toBe("任务创建完成，可在任务中心查看");
    expect(zh["tasks.action.pause"]).toBe("安全暂停");
    expect(zh["tasks.action.force_terminate"]).toBe("强制终止");
    expect(zh["tasks.forceDialog.title"]).toBe("可能丢失当前未保存进度");
    expect(zh["training.status.pausing"]).toBe("正在安全暂停，等待更新边界并保存 checkpoint");
    expect(zh["monitoring.gpu.unsupported"]).toBe("当前环境不支持 GPU 遥测");
  });

  it("interpolates named parameters and leaves unknown placeholders intact", () => {
    expect(translate("zh", "tasks.loadError", { message: "boom" })).toBe("任务加载失败：boom");
    expect(translate("en", "tasks.loadError", { message: "boom" })).toBe("Failed to load tasks: boom");
    expect(translate("en", "playground.created", { id: "task-1", ms: 12 })).toBe(
      "Task task-1 created; submission latency 12 ms. View streaming chunks in the Task Center.",
    );
    expect(translate("en", "monitoring.chart.aria", { title: "Disk usage" })).toBe("Disk usage chart");
    expect(translate("zh", "evaluation.review.dataset", { stage: "sft" })).toBe("sft 数据集");
    expect(formatMessage("x {a} y {b}", { a: 1 })).toBe("x 1 y {b}");
    expect(formatMessage("literal {not-a-placeholder}")).toBe("literal {not-a-placeholder}");
  });

  it("falls back to the key for an unknown message at runtime", () => {
    expect(translate("en", "does.not.exist" as MessageKey)).toBe("does.not.exist");
  });

  it("keeps the early boot script in index.html aligned with the shared locale contract", () => {
    // Default document language/title must stay Chinese for the no-preference case.
    expect(indexHtml).toContain('<html lang="zh-CN">');
    expect(indexHtml).toContain(`<title>${zh["meta.title"]}</title>`);
    // The inline boot script shares the preference key and both localized titles.
    expect(indexHtml).toContain('localStorage.getItem("llm-lab.lang")');
    expect(indexHtml).toContain(zh["meta.title"]);
    expect(indexHtml).toContain(en["meta.title"]);
    expect(indexHtml).toContain('lang === "en" ? "en" : "zh-CN"');
    // It must run before the React entry module so an English preference cannot flash Chinese.
    const bootIndex = indexHtml.indexOf('localStorage.getItem("llm-lab.lang")');
    const entryIndex = indexHtml.indexOf('<script type="module"');
    expect(bootIndex).toBeGreaterThan(-1);
    expect(entryIndex).toBeGreaterThan(bootIndex);
  });
});
