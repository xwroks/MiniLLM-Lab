import { useQuery } from "@tanstack/react-query";
import { consoleApi } from "@/features/tasks/api";
import { MetricChart } from "./MetricChart";

export interface TelemetryItem { occurred_at: string; metrics: Record<string, number | null>; capabilities: string[] }
export interface TelemetryResponse { capability: string; items: TelemetryItem[] }

export function SystemMonitorView({ host, gpu }: { host: TelemetryItem[]; gpu: TelemetryResponse }) {
  const disk = host.map((item) => ({ x: Date.parse(item.occurred_at), y: item.metrics.disk_used_percent ?? null }));
  const gpuUse = gpu.items.map((item) => ({ x: Date.parse(item.occurred_at), y: item.metrics.gpu_percent ?? null }));
  return <div className="monitor-grid"><div className="card"><h2>主机与磁盘</h2>{disk.length ? <MetricChart title="磁盘使用率" points={disk} /> : <p>正在等待主机遥测样本</p>}</div><div className="card"><h2>GPU</h2>{gpu.capability === "unsupported" ? <p>当前环境不支持 GPU 遥测</p> : gpu.capability !== "available" ? <p>GPU 遥测不可用：{gpu.capability}</p> : gpuUse.length ? <MetricChart title="GPU 使用率" points={gpuUse} /> : <p>正在等待 GPU 遥测样本</p>}</div></div>;
}

export function SystemMonitorPage() {
  const host = useQuery({ queryKey: ["telemetry", "host"], queryFn: () => consoleApi.telemetry("host", "local", 800), refetchInterval: 10_000 });
  const gpu = useQuery({ queryKey: ["telemetry", "gpu"], queryFn: () => consoleApi.telemetry("gpu", "0", 800), refetchInterval: 10_000 });
  return <section><h1 className="page-title">系统监控</h1><p className="subtitle">主机、磁盘、GPU、进程与服务的有界十秒汇总。</p><SystemMonitorView host={host.data?.items ?? []} gpu={gpu.data ?? { capability: "unsupported", items: [] }} /></section>;
}
