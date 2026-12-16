import { useQuery } from "@tanstack/react-query";
import { consoleApi } from "@/features/tasks/api";
import { useI18n } from "@/i18n";

export function AlertsPage() {
  const { t } = useI18n();
  const query = useQuery({ queryKey: ["alerts"], queryFn: () => consoleApi.alerts(), refetchInterval: 5000 });
  return <section><h1 className="page-title">{t("alerts.title")}</h1><p className="subtitle">{t("alerts.subtitle")}</p><div className="card table-scroll"><table><thead><tr><th>{t("alerts.col.severity")}</th><th>{t("alerts.col.code")}</th><th>{t("common.state")}</th><th>{t("alerts.col.scope")}</th><th>{t("alerts.col.lastSeen")}</th></tr></thead><tbody>{query.data?.items.map((alert) => <tr key={alert.id}><td>{alert.severity}</td><td>{alert.code}</td><td>{alert.state}</td><td>{String(alert.details.scope ?? "-")}/{String(alert.details.scope_id ?? "-")}</td><td>{new Date(alert.last_seen_at).toLocaleString()}</td></tr>)}</tbody></table></div></section>;
}
