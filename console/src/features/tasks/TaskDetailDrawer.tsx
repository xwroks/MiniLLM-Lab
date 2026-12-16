import { useQuery } from "@tanstack/react-query";

import type { Task } from "@/api/types";
import type { ConnectionState } from "@/api/connection";
import { consoleApi } from "@/features/tasks/api";
import { useI18n } from "@/i18n";

import { TaskActions } from "./TaskActions";
import { VirtualLog } from "./VirtualLog";

export function TaskDetailDrawer({
  task,
  connection,
  onClose,
  onAction,
}: {
  task: Task;
  connection: ConnectionState;
  onClose: () => void;
  onAction: Parameters<typeof TaskActions>[0]["onAction"];
}) {
  const { t } = useI18n();
  const active = task.state === "running" || task.state === "pausing" || task.state === "resuming";
  const logs = useQuery({
    queryKey: ["logs", task.id],
    queryFn: () => consoleApi.logs(task.id, "stdout", 0, 65536),
    refetchInterval: active ? 2000 : false,
  });
  return (
    <aside className="detail-drawer" aria-label={t("tasks.drawer.aria")}>
      <button type="button" onClick={onClose}>{t("tasks.drawer.close")}</button>
      <h2>{task.display_name}</h2>
      <dl>
        <dt>{t("tasks.drawer.id")}</dt><dd>{task.id}</dd>
        <dt>{t("common.type")}</dt><dd>{task.type}</dd>
        <dt>{t("common.resource")}</dt><dd>{task.resource_class}</dd>
        <dt>{t("tasks.drawer.updated")}</dt><dd>{new Date(task.updated_at).toLocaleString()}</dd>
      </dl>
      <TaskActions task={task} connection={connection} onAction={onAction} />
      <h3>{t("tasks.drawer.logs")}</h3>
      <VirtualLog lines={(logs.data?.text ?? "").split("\n").filter(Boolean)} />
    </aside>
  );
}
