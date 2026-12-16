import type { Task } from "@/api/types";
import { useTaskEvents, useTasks } from "@/features/tasks/api";
import { useI18n, type MessageKey } from "@/i18n";
import type { TrainingPoint } from "./TrainingCharts";
import { TrainingCharts } from "./TrainingCharts";
import { TrainingForm } from "./TrainingForm";

const STATUS_KEYS: Partial<Record<Task["state"], MessageKey>> = {
  pausing: "training.status.pausing",
  paused: "training.status.paused",
  resuming: "training.status.resuming",
  running: "training.status.running",
};
export function TrainingStatus({ task }: { task: Task }) {
  const { t } = useI18n();
  const key = STATUS_KEYS[task.state];
  return <span className={`status status-${task.state}`}>{key ? t(key) : task.state}</span>;
}

export function TrainingPage() {
  const { t } = useI18n();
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
      <h1 className="page-title">{t("training.title")}</h1>
      <p className="subtitle">{t("training.subtitle")}</p>
      <TrainingForm />
      <div className="card table-scroll">
        <h2>{t("training.tasksTitle")}</h2>
        <table>
          <thead><tr><th>{t("common.name")}</th><th>{t("common.stage")}</th><th>{t("common.state")}</th></tr></thead>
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
