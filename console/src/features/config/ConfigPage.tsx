import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { consoleApi } from "@/features/tasks/api";

export function ConfigPage() {
  const configs = useQuery({ queryKey: ["configs"], queryFn: () => consoleApi.configs() });
  const [selected, setSelected] = useState("user");
  const active = configs.data?.items.find((item) => item.id === selected) ?? configs.data?.items[0];
  return (
    <section>
      <h1 className="page-title">配置中心</h1>
      <p className="subtitle">查看类型化配置、字段来源和最终运行值。</p>
      {configs.isError && <p role="alert">配置加载失败：{configs.error.message}</p>}
      <div className="card">
        <label>配置文件 <select value={active?.id ?? ""} onChange={(event) => setSelected(event.target.value)}>
          {configs.data?.items.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
        </select></label>
        <h2>YAML 只读预览</h2>
        <pre className="virtual-log">{active?.yaml ?? "正在加载"}</pre>
      </div>
    </section>
  );
}

