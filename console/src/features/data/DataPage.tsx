import { useQuery } from "@tanstack/react-query";

import { consoleApi } from "@/features/tasks/api";

export function DataPage() {
  const data = useQuery({ queryKey: ["data"], queryFn: () => consoleApi.data() });
  return (
    <section>
      <h1 className="page-title">数据中心</h1>
      <p className="subtitle">只读查看预处理 manifest、样本数量和兼容性。</p>
      {data.isError && <p role="alert">数据索引失败：{data.error.message}</p>}
      <div className="card table-scroll">
        <table><thead><tr><th>Manifest</th><th>阶段</th><th>样本</th><th>序列长度</th><th>状态</th></tr></thead>
          <tbody>{data.data?.items.map((item) => <tr key={item.id}>
            <td>{item.name}</td><td>{String(item.stage ?? "-")}</td><td>{String(item.count ?? "-")}</td>
            <td>{String(item.seq_len ?? "-")}</td><td>{item.valid ? "有效" : "损坏"}</td>
          </tr>)}</tbody></table>
        {!data.data?.items.length && <p>尚无预处理数据。</p>}
      </div>
    </section>
  );
}

