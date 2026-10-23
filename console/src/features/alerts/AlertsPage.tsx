import { useQuery } from "@tanstack/react-query";
import { consoleApi } from "@/features/tasks/api";

export function AlertsPage() {
  const query = useQuery({ queryKey: ["alerts"], queryFn: () => consoleApi.alerts(), refetchInterval: 5000 });
  return <section><h1 className="page-title">事件与告警</h1><p className="subtitle">按严重度、状态和作用域查看可执行告警。</p><div className="card table-scroll"><table><thead><tr><th>严重度</th><th>代码</th><th>状态</th><th>作用域</th><th>最近出现</th></tr></thead><tbody>{query.data?.items.map((alert) => <tr key={alert.id}><td>{alert.severity}</td><td>{alert.code}</td><td>{alert.state}</td><td>{String(alert.details.scope ?? "-")}/{String(alert.details.scope_id ?? "-")}</td><td>{new Date(alert.last_seen_at).toLocaleString()}</td></tr>)}</tbody></table></div></section>;
}
