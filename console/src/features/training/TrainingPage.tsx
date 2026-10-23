import type { Task } from "@/api/types";
import { useTasks } from "@/features/tasks/api";
import { TrainingForm } from "./TrainingForm";
import { TrainingCharts } from "./TrainingCharts";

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
  return <section><h1 className="page-title">训练实验</h1><p className="subtitle">Pretrain、SFT、DPO 的创建、暂停、恢复与指标。</p><TrainingForm /><div className="card table-scroll"><h2>训练任务</h2><table><thead><tr><th>名称</th><th>阶段</th><th>状态</th></tr></thead><tbody>{tasks.map((task) => <tr key={task.id}><td>{task.display_name}</td><td>{task.type}</td><td><TrainingStatus task={task} /></td></tr>)}</tbody></table></div><TrainingCharts points={[]} /></section>;
}
