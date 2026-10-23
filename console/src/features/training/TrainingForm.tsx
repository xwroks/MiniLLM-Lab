import { useState } from "react";
import { consoleApi } from "@/features/tasks/api";
import { TaskLaunchReview } from "@/features/lifecycle/TaskLaunchReview";

export function TrainingForm({ onCreated }: { onCreated?: () => void }) {
  const [stage, setStage] = useState("pretrain");
  const [profile, setProfile] = useState("minimal");
  const [message, setMessage] = useState("");
  const submit = async (event: React.FormEvent) => {
    event.preventDefault();
    setMessage("正在创建…");
    try {
      await consoleApi.createTask(
        { type: `train.${stage}`, profile, display_name: `${stage.toUpperCase()} 训练` },
        `train-${crypto.randomUUID()}`,
      );
      setMessage("训练任务已创建");
      onCreated?.();
    } catch (error) { setMessage(error instanceof Error ? error.message : "创建失败"); }
  };
  return (
    <form className="card form-grid" onSubmit={submit}>
      <h2>新建训练</h2>
      <label>阶段<select value={stage} onChange={(e) => setStage(e.target.value)}><option value="pretrain">Pretrain</option><option value="sft">SFT</option><option value="dpo">DPO</option></select></label>
      <label>资源档位<select value={profile} onChange={(e) => setProfile(e.target.value)}><option value="minimal">最小资源</option><option value="balanced">均衡</option><option value="throughput">吞吐优先</option></select></label>
      <TaskLaunchReview resource="GPU 独占；无 CUDA 时按运行计划回退 CPU" dependencies={stage === "pretrain" ? ["预处理数据"] : ["预处理数据", "上游 checkpoint"]} />
      <button type="submit">创建训练任务</button><output>{message}</output>
    </form>
  );
}
