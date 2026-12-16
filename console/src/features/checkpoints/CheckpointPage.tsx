import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { consoleApi } from "@/features/tasks/api";
import { useI18n } from "@/i18n";

export function CheckpointPage() {
  const { t } = useI18n();
  const client = useQueryClient();
  const query = useQuery({ queryKey: ["checkpoints"], queryFn: () => consoleApi.checkpoints() });
  const validate = useMutation({ mutationFn: (id: string) => consoleApi.validateCheckpoint(id) });
  const remove = useMutation({ mutationFn: (id: string) => consoleApi.deleteCheckpoint(id), onSuccess: () => client.invalidateQueries({ queryKey: ["checkpoints"] }) });
  return <section><h1 className="page-title">{t("checkpoints.title")}</h1><p className="subtitle">{t("checkpoints.subtitle")}</p><div className="card table-scroll"><table><thead><tr><th>{t("checkpoints.col.file")}</th><th>{t("checkpoints.col.size")}</th><th>{t("checkpoints.col.fingerprint")}</th><th>{t("common.actions")}</th></tr></thead><tbody>{query.data?.items.map((item) => <tr key={item.id}><td>{item.name}</td><td>{item.metadata.size ?? "-"}</td><td><code>{item.fingerprint?.slice(0, 12)}</code></td><td><button onClick={() => validate.mutate(item.id)}>{t("checkpoints.validate")}</button><button className="danger" onClick={() => { if (window.confirm(t("checkpoints.deleteConfirm"))) remove.mutate(item.id); }}>{t("checkpoints.delete")}</button></td></tr>)}</tbody></table></div>{validate.data && <pre className="card">{JSON.stringify(validate.data, null, 2)}</pre>}</section>;
}
