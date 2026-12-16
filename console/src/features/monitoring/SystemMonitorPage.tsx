import { useQuery } from "@tanstack/react-query";
import { consoleApi } from "@/features/tasks/api";
import { useI18n } from "@/i18n";
import { MetricChart } from "./MetricChart";

export interface TelemetryItem { occurred_at: string; metrics: Record<string, number | null>; capabilities: string[] }
export interface TelemetryResponse { capability: string; items: TelemetryItem[] }

export function SystemMonitorView({ host, gpu }: { host: TelemetryItem[]; gpu: TelemetryResponse }) {
  const { t } = useI18n();
  const disk = host.map((item) => ({ x: Date.parse(item.occurred_at), y: item.metrics.disk_used_percent ?? null }));
  const gpuUse = gpu.items.map((item) => ({ x: Date.parse(item.occurred_at), y: item.metrics.gpu_percent ?? null }));
  return <div className="monitor-grid"><div className="card"><h2>{t("monitoring.host.title")}</h2>{disk.length ? <MetricChart title={t("monitoring.disk.title")} points={disk} /> : <p>{t("monitoring.host.waiting")}</p>}</div><div className="card"><h2>GPU</h2>{gpu.capability === "unsupported" ? <p>{t("monitoring.gpu.unsupported")}</p> : gpu.capability !== "available" ? <p>{t("monitoring.gpu.unavailable", { capability: gpu.capability })}</p> : gpuUse.length ? <MetricChart title={t("monitoring.gpu.title")} points={gpuUse} /> : <p>{t("monitoring.gpu.waiting")}</p>}</div></div>;
}

export function SystemMonitorPage() {
  const { t } = useI18n();
  const host = useQuery({ queryKey: ["telemetry", "host"], queryFn: () => consoleApi.telemetry("host", "local", 800), refetchInterval: 10_000 });
  const gpu = useQuery({ queryKey: ["telemetry", "gpu"], queryFn: () => consoleApi.telemetry("gpu", "0", 800), refetchInterval: 10_000 });
  return <section><h1 className="page-title">{t("monitoring.title")}</h1><p className="subtitle">{t("monitoring.subtitle")}</p><SystemMonitorView host={host.data?.items ?? []} gpu={gpu.data ?? { capability: "unsupported", items: [] }} /></section>;
}
