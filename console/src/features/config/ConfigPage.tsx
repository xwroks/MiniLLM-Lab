import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { consoleApi } from "@/features/tasks/api";

export function ConfigPage() {
  const configs = useQuery({ queryKey: ["configs"], queryFn: () => consoleApi.configs() });
  const [selected, setSelected] = useState("user");
  const active = configs.data?.items.find((item) => item.id === selected) ?? configs.data?.items[0];
  const validate = useMutation({ mutationFn: (id: string) => consoleApi.validateConfigFile(id) });
  const resolve = useMutation({ mutationFn: (id: string) => consoleApi.resolveConfigFile(id) });
  const error = validate.error ?? resolve.error;
  return (
    <section>
      <h1 className="page-title">配置中心</h1>
      <p className="subtitle">查看类型化配置、校验字段并解析最终运行计划。</p>
      {configs.isError && <p role="alert">配置加载失败：{configs.error.message}</p>}
      <div className="card">
        <label>配置文件 <select value={active?.id ?? ""} onChange={(event) => setSelected(event.target.value)}>
          {configs.data?.items.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
        </select></label>
        <div className="actions">
          <button type="button" disabled={!active} onClick={() => active && validate.mutate(active.id)}>
            校验配置
          </button>
          <button type="button" disabled={!active} onClick={() => active && resolve.mutate(active.id)}>
            解析运行计划
          </button>
        </div>
        <h2>YAML 只读预览</h2>
        <pre className="virtual-log">{active?.yaml ?? "正在加载"}</pre>
        {error && <p role="alert">配置处理失败：{error.message}</p>}
        {(validate.data || resolve.data) && (
          <pre className="card">{JSON.stringify(resolve.data ?? validate.data, null, 2)}</pre>
        )}
      </div>
    </section>
  );
}
