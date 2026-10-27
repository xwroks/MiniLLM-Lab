import { useRef, useState } from "react";

import type { TaskSpec } from "@/api/types";
import { consoleApi } from "@/features/tasks/api";
import { DoctorResult } from "@/features/doctor/DoctorResult";
import { OnboardingPanel } from "@/features/onboarding/OnboardingPanel";

interface DashboardApi {
  createTask(spec: TaskSpec, idempotencyKey: string): Promise<unknown>;
}

function newKey(prefix: string): string {
  const suffix = globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random()}`;
  return `${prefix}-${suffix}`;
}

export function DashboardPage({
  api = consoleApi,
  firstRun = true,
}: {
  api?: DashboardApi;
  firstRun?: boolean;
}) {
  const doctorKey = useRef(newKey("doctor"));
  const prepareKey = useRef(newKey("prepare"));
  const [status, setStatus] = useState<"idle" | "running" | "done" | "error">("idle");
  const [error, setError] = useState("");
  const launch = async (spec: TaskSpec, key: string) => {
    setStatus("running");
    try {
      await api.createTask(spec, key);
      setStatus("done");
    } catch (reason) {
      setStatus("error");
      setError(reason instanceof Error ? reason.message : "任务创建失败");
    }
  };
  return (
    <section>
      <h1 className="page-title">总览</h1>
      <p className="subtitle">环境、任务、资源和最近实验的统一入口。</p>
      {firstRun && (
        <OnboardingPanel
          busy={status === "running"}
          onDoctor={() => void launch({ type: "doctor" }, doctorKey.current)}
          onPrepare={() => void launch({ type: "prepare", offline: false }, prepareKey.current)}
        />
      )}
      <div className="dashboard-grid">
        <DoctorResult status={status} message={error || "任务创建完成，可在任务中心查看"} />
        <div className="card"><h3>当前任务</h3><p>通过任务中心查看实时状态。</p></div>
        <div className="card"><h3>资源状态</h3><p>实时采样见「系统监控」页。</p></div>
        <div className="card"><h3>告警</h3><p>在「事件与告警」页查看。</p></div>
      </div>
    </section>
  );
}

