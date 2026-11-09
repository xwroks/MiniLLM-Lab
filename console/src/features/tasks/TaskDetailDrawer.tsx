import { useQuery } from "@tanstack/react-query";

import type { Task } from "@/api/types";
import type { ConnectionState } from "@/api/connection";
import { consoleApi } from "@/features/tasks/api";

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
  const active = task.state === "running" || task.state === "pausing" || task.state === "resuming";
  const logs = useQuery({
    queryKey: ["logs", task.id],
    queryFn: () => consoleApi.logs(task.id, "stdout", 0, 65536),
    refetchInterval: active ? 2000 : false,
  });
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
      <h3>运行日志</h3>
      <VirtualLog lines={(logs.data?.text ?? "").split("\n").filter(Boolean)} />
    </aside>
  );
}
