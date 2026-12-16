import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { consoleApi } from "@/features/tasks/api";
import { checkpointPath } from "@/features/checkpoints/checkpointPath";
import { noticeFromError, noticeKey, resolveNotice, useI18n, type Notice } from "@/i18n";

export function PlaygroundPage() {
  const { t } = useI18n();
  const checkpoints = useQuery({ queryKey: ["checkpoints"], queryFn: () => consoleApi.checkpoints() });
  const [checkpoint, setCheckpoint] = useState(""); const [prompt, setPrompt] = useState(""); const [status, setStatus] = useState<Notice | null>(null);
  const submit = async (event: React.FormEvent) => { event.preventDefault(); const started = performance.now(); try { const task = await consoleApi.createTask({ type: "generate", checkpoint_id: checkpoint, prompt, max_tokens: 128 }, `generate-${crypto.randomUUID()}`); setStatus(noticeKey("playground.created", { id: task.id, ms: Math.round(performance.now() - started) })); } catch (error) { setStatus(noticeFromError(error, "common.createFailed")); } };
  return <section><h1 className="page-title">{t("playground.title")}</h1><p className="subtitle">{t("playground.subtitle")}</p><form className="card form-grid" onSubmit={submit}><label>{t("common.checkpoint")}<select required value={checkpoint} onChange={(e) => setCheckpoint(e.target.value)}><option value="">{t("common.selectCheckpoint")}</option>{checkpoints.data?.items.map((item) => <option key={item.id} value={checkpointPath(item)}>{checkpointPath(item)}</option>)}</select></label><label>{t("playground.prompt")}<textarea required rows={8} value={prompt} onChange={(e) => setPrompt(e.target.value)} /></label><button type="submit">{t("playground.submit")}</button><output>{resolveNotice(t, status)}</output></form></section>;
}
