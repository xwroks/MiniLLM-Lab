import { useState } from "react";
import { consoleApi } from "@/features/tasks/api";
import { TaskLaunchReview } from "@/features/lifecycle/TaskLaunchReview";

export function BenchmarkPage() {
  const [profile, setProfile] = useState("minimal"); const [cudaOnly, setCudaOnly] = useState(false); const [message, setMessage] = useState("");
  const submit = async (event: React.FormEvent) => { event.preventDefault(); try { await consoleApi.createTask({ type: "benchmark", profile, steps: 5, warmup: 1, cuda_only: cudaOnly, output_ref: `runs/benchmark-${profile}.json` }, `benchmark-${crypto.randomUUID()}`); setMessage("基准任务已创建"); } catch (error) { setMessage(error instanceof Error ? error.message : "创建失败"); } };
  return <section><h1 className="page-title">资源基准</h1><p className="subtitle">对比最小资源、均衡与吞吐配置，拒绝伪造不可用的 GPU 指标。</p><form className="card form-grid" onSubmit={submit}><label>档位<select value={profile} onChange={(e) => setProfile(e.target.value)}><option value="minimal">最小资源</option><option value="balanced">均衡</option><option value="throughput">吞吐优先</option></select></label><label><input type="checkbox" checked={cudaOnly} onChange={(e) => setCudaOnly(e.target.checked)} /> 仅 CUDA</label><TaskLaunchReview resource={cudaOnly ? "CUDA 必需" : "自动选择 CPU/GPU"} dependencies={["模型配置"]} /><button type="submit">运行基准</button><output>{message}</output></form></section>;
}
