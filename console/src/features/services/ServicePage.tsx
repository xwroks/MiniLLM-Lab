import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { consoleApi } from "@/features/tasks/api";
import { checkpointPath } from "@/features/checkpoints/checkpointPath";

export function ServicePage() {
  const client = useQueryClient(); const services = useQuery({ queryKey: ["services"], queryFn: () => consoleApi.services(), refetchInterval: 2000 }); const checkpoints = useQuery({ queryKey: ["checkpoints"], queryFn: () => consoleApi.checkpoints() });
  const [checkpoint, setCheckpoint] = useState(""); const [port, setPort] = useState(8998); const [message, setMessage] = useState("");
  const stop = useMutation({ mutationFn: (id: string) => consoleApi.stopService(id), onSuccess: () => client.invalidateQueries({ queryKey: ["services"] }) });
  const start = async (event: React.FormEvent) => { event.preventDefault(); try { await consoleApi.createTask({ type: "serve", checkpoint_id: checkpoint, host: "127.0.0.1", port, max_concurrency: 1 }, `serve-${crypto.randomUUID()}`); setMessage("服务启动任务已创建"); void client.invalidateQueries({ queryKey: ["services"] }); } catch (error) { setMessage(error instanceof Error ? error.message : "启动失败"); } };
  return <section><h1 className="page-title">推理服务</h1><p className="subtitle">仅监听回环地址，保留兼容 OpenAI 的 Chat Completions 接口。</p><form className="card form-grid" onSubmit={start}><label>Checkpoint<select required value={checkpoint} onChange={(e) => setCheckpoint(e.target.value)}><option value="">请选择</option>{checkpoints.data?.items.map((item) => <option key={item.id} value={checkpointPath(item)}>{checkpointPath(item)}</option>)}</select></label><label>端口<input type="number" min="1" max="65535" value={port} onChange={(e) => setPort(Number(e.target.value))} /></label><button type="submit">启动服务</button><output>{message}</output></form><div className="card table-scroll"><table><thead><tr><th>地址</th><th>状态</th><th>调用示例</th><th>操作</th></tr></thead><tbody>{services.data?.items.map((item) => <tr key={item.id}><td>{item.url}</td><td>{item.state}</td><td><code>POST {item.url}/v1/chat/completions</code></td><td><button disabled={item.state !== "running"} onClick={() => stop.mutate(item.id)}>停止</button></td></tr>)}</tbody></table></div></section>;
}
