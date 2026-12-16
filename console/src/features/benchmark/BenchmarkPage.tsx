import { useState } from "react";
import { consoleApi } from "@/features/tasks/api";
import { TaskLaunchReview } from "@/features/lifecycle/TaskLaunchReview";
import { noticeFromError, noticeKey, resolveNotice, useI18n, type Notice } from "@/i18n";

export function BenchmarkPage() {
  const { t } = useI18n();
  const [profile, setProfile] = useState("minimal"); const [cudaOnly, setCudaOnly] = useState(false); const [message, setMessage] = useState<Notice | null>(null);
  const submit = async (event: React.FormEvent) => { event.preventDefault(); try { await consoleApi.createTask({ type: "benchmark", profile, steps: 5, warmup: 1, cuda_only: cudaOnly, output_ref: `runs/benchmark-${profile}.json` }, `benchmark-${crypto.randomUUID()}`); setMessage(noticeKey("benchmark.created")); } catch (error) { setMessage(noticeFromError(error, "common.createFailed")); } };
  return <section><h1 className="page-title">{t("benchmark.title")}</h1><p className="subtitle">{t("benchmark.subtitle")}</p><form className="card form-grid" onSubmit={submit}><label>{t("benchmark.profile")}<select value={profile} onChange={(e) => setProfile(e.target.value)}><option value="minimal">{t("training.form.profile.minimal")}</option><option value="balanced">{t("training.form.profile.balanced")}</option><option value="throughput">{t("training.form.profile.throughput")}</option></select></label><label><input type="checkbox" checked={cudaOnly} onChange={(e) => setCudaOnly(e.target.checked)} /> {t("benchmark.cudaOnly")}</label><TaskLaunchReview resource={cudaOnly ? t("benchmark.resource.cuda") : t("benchmark.resource.auto")} dependencies={[t("benchmark.dep.modelConfig")]} /><button type="submit">{t("benchmark.submit")}</button><output>{resolveNotice(t, message)}</output></form></section>;
}
