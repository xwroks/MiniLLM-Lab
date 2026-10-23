import { useState } from "react";

import type { Task } from "@/api/types";
import { TaskDetailDrawer } from "./TaskDetailDrawer";
import { useTaskAction, useTasks } from "./api";

export function TaskListPage() {
  const tasks = useTasks();
  const action = useTaskAction();
  const [selected, setSelected] = useState<Task | null>(null);
  if (tasks.isLoading) return <p role="status">正在加载任务</p>;
  if (tasks.isError) return <p role="alert">任务加载失败：{tasks.error.message}</p>;
  return (
    <section>
      <h1 className="page-title">任务中心</h1>
      <p className="subtitle">查看本机任务、状态、运行记录与控制动作。</p>
      <div className="card table-scroll">
        <table>
          <thead><tr><th>名称</th><th>类型</th><th>状态</th><th>资源</th><th>操作</th></tr></thead>
          <tbody>
            {tasks.data?.items.map((task) => (
              <tr key={task.id}>
                <td>{task.display_name}</td><td>{task.type}</td><td>{task.state}</td>
                <td>{task.resource_class}</td>
                <td><button type="button" onClick={() => setSelected(task)}>详情</button></td>
              </tr>
            ))}
          </tbody>
        </table>
        {!tasks.data?.items.length && <p>当前没有任务。</p>}
      </div>
      {selected && (
        <TaskDetailDrawer
          task={selected}
          connection="online"
          onClose={() => setSelected(null)}
          onAction={(next) => action.mutate({ id: selected.id, action: next })}
        />
      )}
    </section>
  );
}

