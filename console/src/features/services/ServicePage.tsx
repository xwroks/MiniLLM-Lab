import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { consoleApi } from "@/features/tasks/api";
import { checkpointPath } from "@/features/checkpoints/checkpointPath";
import { noticeFromError, noticeKey, resolveNotice, useI18n, type Notice } from "@/i18n";

export function ServicePage() {
  const { t } = useI18n();
  const client = useQueryClient(); const services = useQuery({ queryKey: ["services"], queryFn: () => consoleApi.services(), refetchInterval: 2000 }); const checkpoints = useQuery({ queryKey: ["checkpoints"], queryFn: () => consoleApi.checkpoints() });
  const [checkpoint, setCheckpoint] = useState(""); const [port, setPort] = useState(8998); const [message, setMessage] = useState<Notice | null>(null);
  const stop = useMutation({ mutationFn: (id: string) => consoleApi.stopService(id), onSuccess: () => client.invalidateQueries({ queryKey: ["services"] }) });
  const start = async (event: React.FormEvent) => { event.preventDefault(); try { await consoleApi.createTask({ type: "serve", checkpoint_id: checkpoint, host: "127.0.0.1", port, max_concurrency: 1 }, `serve-${crypto.randomUUID()}`); setMessage(noticeKey("services.created")); void client.invalidateQueries({ queryKey: ["services"] }); } catch (error) { setMessage(noticeFromError(error, "services.startFailed")); } };
  return <section><h1 className="page-title">{t("services.title")}</h1><p className="subtitle">{t("services.subtitle")}</p><form className="card form-grid" onSubmit={start}><label>{t("common.checkpoint")}<select required value={checkpoint} onChange={(e) => setCheckpoint(e.target.value)}><option value="">{t("common.selectCheckpoint")}</option>{checkpoints.data?.items.map((item) => <option key={item.id} value={checkpointPath(item)}>{checkpointPath(item)}</option>)}</select></label><label>{t("services.port")}<input type="number" min="1" max="65535" value={port} onChange={(e) => setPort(Number(e.target.value))} /></label><button type="submit">{t("services.submit")}</button><output>{resolveNotice(t, message)}</output></form><div className="card table-scroll"><table><thead><tr><th>{t("services.col.url")}</th><th>{t("common.state")}</th><th>{t("services.col.example")}</th><th>{t("common.actions")}</th></tr></thead><tbody>{services.data?.items.map((item) => <tr key={item.id}><td>{item.url}</td><td>{item.state}</td><td><code>POST {item.url}/v1/chat/completions</code></td><td><button disabled={item.state !== "running"} onClick={() => stop.mutate(item.id)}>{t("services.stop")}</button></td></tr>)}</tbody></table></div></section>;
}
