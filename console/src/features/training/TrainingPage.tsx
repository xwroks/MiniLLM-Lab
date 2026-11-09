import type { Task } from "@/api/types";
import { useTaskEvents, useTasks } from "@/features/tasks/api";
import type { TrainingPoint } from "./TrainingCharts";
import { TrainingCharts } from "./TrainingCharts";
import { TrainingForm } from "./TrainingForm";

const STATUS: Partial<Record<Task["state"], string>> = {
  pausing: "正在安全暂停，等待更新边界并保存 checkpoint",
  paused: "已安全暂停，可从当前 checkpoint 恢复",
  resuming: "正在校验 checkpoint 并恢复训练",
  running: "训练运行中",
};
export function TrainingStatus({ task }: { task: Task }) { return <span className={`status status-${task.state}`}>{STATUS[task.state] ?? task.state}</span>; }

export function TrainingPage() {
  const query = useTasks();
  const tasks = query.data?.items.filter((task) => task.type.startsWith("train.")) ?? [];
  // 优先展示正在跑的训练，否则展示最近创建的一条。
  const active = tasks.find((task) => ["running", "pausing", "resuming"].includes(task.state))
    ?? tasks[tasks.length - 1];
  const events = useTaskEvents(active?.id ?? "", Boolean(active));
  const points: TrainingPoint[] = (events.data?.items ?? [])
    .filter((event) => event.event_type === "train.progress" && typeof event.payload.loss === "number")
    .map((event) => ({
      step: Number(event.payload.update_step ?? event.sequence),
      loss: Number(event.payload.loss),
    }));
  return (
    <section>
      <h1 className="page-title">训练实验</h1>
      <p className="subtitle">Pretrain、SFT、DPO 的创建、暂停、恢复与指标。</p>
      <TrainingForm />
      <div className="card table-scroll">
        <h2>训练任务</h2>
        <table>
          <thead><tr><th>名称</th><th>阶段</th><th>状态</th></tr></thead>
          <tbody>
            {tasks.map((task) => (
              <tr key={task.id}>
                <td>{task.display_name}</td><td>{task.type}</td><td><TrainingStatus task={task} /></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <TrainingCharts points={points} />
    </section>
  );
}
