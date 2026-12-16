import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { consoleApi } from "@/features/tasks/api";
import { TaskLaunchReview } from "@/features/lifecycle/TaskLaunchReview";
import { checkpointPath } from "@/features/checkpoints/checkpointPath";
import { noticeFromError, noticeKey, resolveNotice, useI18n, type Notice } from "@/i18n";

export function EvaluationPage() {
  const { t } = useI18n();
  const checkpoints = useQuery({ queryKey: ["checkpoints"], queryFn: () => consoleApi.checkpoints() });
  const [stage, setStage] = useState("pretrain"); const [checkpoint, setCheckpoint] = useState(""); const [message, setMessage] = useState<Notice | null>(null);
  const submit = async (event: React.FormEvent) => { event.preventDefault(); try { await consoleApi.createTask({ type: "evaluate", stage, checkpoint_id: checkpoint, output_ref: "runs/evaluation" }, `eval-${crypto.randomUUID()}`); setMessage(noticeKey("evaluation.created")); } catch (error) { setMessage(noticeFromError(error, "common.createFailed")); } };
  return <section><h1 className="page-title">{t("evaluation.title")}</h1><p className="subtitle">{t("evaluation.subtitle")}</p><form className="card form-grid" onSubmit={submit}><label>{t("common.stage")}<select value={stage} onChange={(e) => setStage(e.target.value)}><option value="pretrain">Pretrain</option><option value="sft">SFT</option><option value="dpo">DPO</option></select></label><label>{t("common.checkpoint")}<select required value={checkpoint} onChange={(e) => setCheckpoint(e.target.value)}><option value="">{t("common.selectCheckpoint")}</option>{checkpoints.data?.items.map((item) => <option key={item.id} value={checkpointPath(item)}>{checkpointPath(item)}</option>)}</select></label><TaskLaunchReview resource={t("evaluation.review.resource")} dependencies={[t("evaluation.review.checkpoint"), t("evaluation.review.dataset", { stage })]} /><button type="submit">{t("evaluation.submit")}</button><output>{resolveNotice(t, message)}</output></form></section>;
}
