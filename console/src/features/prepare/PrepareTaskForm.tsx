import { useState } from "react";

export function PrepareTaskForm({ onSubmit }: { onSubmit: (offline: boolean) => void }) {
  const [offline, setOffline] = useState(false);
  return (
    <form onSubmit={(event) => { event.preventDefault(); onSubmit(offline); }}>
      <label><input type="checkbox" checked={offline} onChange={(event) => setOffline(event.target.checked)} /> 离线模式</label>
      <button type="submit">创建数据准备任务</button>
    </form>
  );
}

