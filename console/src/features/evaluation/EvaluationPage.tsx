import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { consoleApi } from "@/features/tasks/api";
import { TaskLaunchReview } from "@/features/lifecycle/TaskLaunchReview";
import { checkpointPath } from "@/features/checkpoints/checkpointPath";

export function EvaluationPage() {
  const checkpoints = useQuery({ queryKey: ["checkpoints"], queryFn: () => consoleApi.checkpoints() });
  const [stage, setStage] = useState("pretrain"); const [checkpoint, setCheckpoint] = useState(""); const [message, setMessage] = useState("");
  const submit = async (event: React.FormEvent) => { event.preventDefault(); try { await consoleApi.createTask({ type: "evaluate", stage, checkpoint_id: checkpoint, output_ref: "runs/evaluation" }, `eval-${crypto.randomUUID()}`); setMessage("评估任务已创建"); } catch (error) { setMessage(error instanceof Error ? error.message : "创建失败"); } };
  return <section><h1 className="page-title">评估中心</h1><p className="subtitle">选择阶段与 checkpoint，生成可复现指标及样本报告。</p><form className="card form-grid" onSubmit={submit}><label>阶段<select value={stage} onChange={(e) => setStage(e.target.value)}><option value="pretrain">Pretrain</option><option value="sft">SFT</option><option value="dpo">DPO</option></select></label><label>Checkpoint<select required value={checkpoint} onChange={(e) => setCheckpoint(e.target.value)}><option value="">请选择</option>{checkpoints.data?.items.map((item) => <option key={item.id} value={checkpointPath(item)}>{checkpointPath(item)}</option>)}</select></label><TaskLaunchReview resource="GPU 独占" dependencies={["有效 checkpoint", `${stage} 数据集`]} /><button type="submit">开始评估</button><output>{message}</output></form></section>;
}
