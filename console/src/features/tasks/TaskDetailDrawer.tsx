import type { Task } from "@/api/types";

import { TaskActions } from "./TaskActions";
import type { ConnectionState } from "@/components/layout/AppShell";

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
  return (
    <aside className="detail-drawer" aria-label="任务详情">
      <button type="button" onClick={onClose}>关闭</button>
      <h2>{task.display_name}</h2>
      <dl>
        <dt>任务 ID</dt><dd>{task.id}</dd>
        <dt>类型</dt><dd>{task.type}</dd>
        <dt>资源</dt><dd>{task.resource_class}</dd>
        <dt>更新时间</dt><dd>{new Date(task.updated_at).toLocaleString()}</dd>
      </dl>
      <TaskActions task={task} connection={connection} onAction={onAction} />
    </aside>
  );
}

