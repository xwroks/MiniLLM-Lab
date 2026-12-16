import { useState } from "react";

import { useConnection } from "@/api/connection";
import { useI18n } from "@/i18n";
import { TaskDetailDrawer } from "./TaskDetailDrawer";
import { useTaskAction, useTasks } from "./api";

export function TaskListPage() {
  const { t } = useI18n();
  const tasks = useTasks();
  const action = useTaskAction();
  const connection = useConnection();
  // 只存 id：动作后列表会刷新，抽屉必须跟着拿到最新状态与可用按钮，
  // 而不是停留在点击瞬间的快照。
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const selected = tasks.data?.items.find((task) => task.id === selectedId) ?? null;
  if (tasks.isLoading) return <p role="status">{t("tasks.loading")}</p>;
  if (tasks.isError) return <p role="alert">{t("tasks.loadError", { message: tasks.error.message })}</p>;
  return (
    <section>
      <h1 className="page-title">{t("tasks.title")}</h1>
      <p className="subtitle">{t("tasks.subtitle")}</p>
      <div className="card table-scroll">
        <table>
          <thead><tr><th>{t("common.name")}</th><th>{t("common.type")}</th><th>{t("common.state")}</th><th>{t("common.resource")}</th><th>{t("common.actions")}</th></tr></thead>
          <tbody>
            {tasks.data?.items.map((task) => (
              <tr key={task.id}>
                <td>{task.display_name}</td><td>{task.type}</td><td>{task.state}</td>
                <td>{task.resource_class}</td>
                <td><button type="button" onClick={() => setSelectedId(task.id)}>{t("tasks.details")}</button></td>
              </tr>
            ))}
          </tbody>
        </table>
        {!tasks.data?.items.length && <p>{t("tasks.empty")}</p>}
      </div>
      {selected && (
        <TaskDetailDrawer
          task={selected}
          connection={connection}
          onClose={() => setSelectedId(null)}
          onAction={(next) => action.mutate({ id: selected.id, action: next })}
        />
      )}
    </section>
  );
}
