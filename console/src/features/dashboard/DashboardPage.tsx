import { useRef, useState } from "react";

import type { TaskSpec } from "@/api/types";
import { consoleApi } from "@/features/tasks/api";
import { DoctorResult } from "@/features/doctor/DoctorResult";
import { OnboardingPanel } from "@/features/onboarding/OnboardingPanel";
import { noticeFromError, resolveNotice, useI18n, type Notice } from "@/i18n";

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
  const { t } = useI18n();
  const doctorKey = useRef(newKey("doctor"));
  const prepareKey = useRef(newKey("prepare"));
  const [status, setStatus] = useState<"idle" | "running" | "done" | "error">("idle");
  const [error, setError] = useState<Notice | null>(null);
  const launch = async (spec: TaskSpec, key: string) => {
    setStatus("running");
    try {
      await api.createTask(spec, key);
      setStatus("done");
    } catch (reason) {
      setStatus("error");
      setError(noticeFromError(reason, "common.createFailed"));
    }
  };
  return (
    <section>
      <h1 className="page-title">{t("dashboard.title")}</h1>
      <p className="subtitle">{t("dashboard.subtitle")}</p>
      {firstRun && (
        <OnboardingPanel
          busy={status === "running"}
          onDoctor={() => void launch({ type: "doctor" }, doctorKey.current)}
          onPrepare={() => void launch({ type: "prepare", offline: false }, prepareKey.current)}
        />
      )}
      <div className="dashboard-grid">
        <DoctorResult status={status} message={resolveNotice(t, error, t("dashboard.doctorReady"))} />
        <div className="card"><h3>{t("dashboard.currentTasks.title")}</h3><p>{t("dashboard.currentTasks.body")}</p></div>
        <div className="card"><h3>{t("dashboard.resources.title")}</h3><p>{t("dashboard.resources.body")}</p></div>
        <div className="card"><h3>{t("dashboard.alerts.title")}</h3><p>{t("dashboard.alerts.body")}</p></div>
      </div>
    </section>
  );
}
