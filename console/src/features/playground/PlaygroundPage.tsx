import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { consoleApi } from "@/features/tasks/api";
import { checkpointPath } from "@/features/checkpoints/checkpointPath";

export function PlaygroundPage() {
  const checkpoints = useQuery({ queryKey: ["checkpoints"], queryFn: () => consoleApi.checkpoints() });
  const [checkpoint, setCheckpoint] = useState(""); const [prompt, setPrompt] = useState(""); const [status, setStatus] = useState("");
  const submit = async (event: React.FormEvent) => { event.preventDefault(); const started = performance.now(); try { const task = await consoleApi.createTask({ type: "generate", checkpoint_id: checkpoint, prompt, max_tokens: 128 }, `generate-${crypto.randomUUID()}`); setStatus(`任务 ${task.id} 已创建；提交延迟 ${Math.round(performance.now() - started)} ms，可在任务中心查看流式块。`); } catch (error) { setStatus(error instanceof Error ? error.message : "创建失败"); } };
  return <section><h1 className="page-title">模型试验场</h1><p className="subtitle">安全提交流式生成任务；长文本保存在产物中，事件仅传输有界预览。</p><form className="card form-grid" onSubmit={submit}><label>Checkpoint<select required value={checkpoint} onChange={(e) => setCheckpoint(e.target.value)}><option value="">请选择</option>{checkpoints.data?.items.map((item) => <option key={item.id} value={checkpointPath(item)}>{checkpointPath(item)}</option>)}</select></label><label>提示词<textarea required rows={8} value={prompt} onChange={(e) => setPrompt(e.target.value)} /></label><button type="submit">开始生成</button><output>{status}</output></form></section>;
}
