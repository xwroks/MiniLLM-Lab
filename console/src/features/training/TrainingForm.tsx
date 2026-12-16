import { useState } from "react";
import { consoleApi } from "@/features/tasks/api";
import { TaskLaunchReview } from "@/features/lifecycle/TaskLaunchReview";
import { noticeFromError, noticeKey, resolveNotice, useI18n, type Notice } from "@/i18n";

export function TrainingForm({ onCreated }: { onCreated?: () => void }) {
  const { t } = useI18n();
  const [stage, setStage] = useState("pretrain");
  const [profile, setProfile] = useState("minimal");
  const [message, setMessage] = useState<Notice | null>(null);
  const submit = async (event: React.FormEvent) => {
    event.preventDefault();
    setMessage(noticeKey("training.form.creating"));
    try {
      await consoleApi.createTask(
        { type: `train.${stage}`, profile, display_name: t("training.form.displayName", { stage: stage.toUpperCase() }) },
        `train-${crypto.randomUUID()}`,
      );
      setMessage(noticeKey("training.form.created"));
      onCreated?.();
    } catch (error) { setMessage(noticeFromError(error, "common.createFailed")); }
  };
  return (
    <form className="card form-grid" onSubmit={submit}>
      <h2>{t("training.form.title")}</h2>
      <label>{t("common.stage")}<select value={stage} onChange={(e) => setStage(e.target.value)}><option value="pretrain">Pretrain</option><option value="sft">SFT</option><option value="dpo">DPO</option></select></label>
      <label>{t("training.form.profile")}<select value={profile} onChange={(e) => setProfile(e.target.value)}><option value="minimal">{t("training.form.profile.minimal")}</option><option value="balanced">{t("training.form.profile.balanced")}</option><option value="throughput">{t("training.form.profile.throughput")}</option></select></label>
      <TaskLaunchReview resource={t("training.form.resource")} dependencies={stage === "pretrain" ? [t("training.form.dep.processed")] : [t("training.form.dep.processed"), t("training.form.dep.upstream")]} />
      <button type="submit">{t("training.form.submit")}</button><output>{resolveNotice(t, message)}</output>
    </form>
  );
}
