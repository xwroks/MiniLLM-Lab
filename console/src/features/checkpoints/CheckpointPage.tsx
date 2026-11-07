import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { consoleApi } from "@/features/tasks/api";

export function CheckpointPage() {
  const client = useQueryClient();
  const query = useQuery({ queryKey: ["checkpoints"], queryFn: () => consoleApi.checkpoints() });
  const validate = useMutation({ mutationFn: (id: string) => consoleApi.validateCheckpoint(id) });
  const remove = useMutation({ mutationFn: (id: string) => consoleApi.deleteCheckpoint(id), onSuccess: () => client.invalidateQueries({ queryKey: ["checkpoints"] }) });
  return <section><h1 className="page-title">Checkpoint</h1><p className="subtitle">验证兼容性、查看指纹并执行可恢复删除。</p><div className="card table-scroll"><table><thead><tr><th>文件</th><th>大小</th><th>指纹</th><th>操作</th></tr></thead><tbody>{query.data?.items.map((item) => <tr key={item.id}><td>{item.name}</td><td>{item.metadata.size ?? "-"}</td><td><code>{item.fingerprint?.slice(0, 12)}</code></td><td><button onClick={() => validate.mutate(item.id)}>隔离校验</button><button className="danger" onClick={() => { if (window.confirm("删除后将移入项目回收区，是否继续？")) remove.mutate(item.id); }}>删除</button></td></tr>)}</tbody></table></div>{validate.data && <pre className="card">{JSON.stringify(validate.data, null, 2)}</pre>}</section>;
}
