import type { PropsWithChildren } from "react";
import { NavLink } from "react-router-dom";

import type { ConnectionState } from "@/api/connection";
import { useThemeStore, type ThemePreference } from "@/theme/themeStore";

export type { ConnectionState } from "@/api/connection";

export const NAV_ITEMS = [
  ["总览", "/"],
  ["任务中心", "/tasks"],
  ["数据中心", "/data"],
  ["配置中心", "/config"],
  ["训练实验", "/training"],
  ["Checkpoint", "/checkpoints"],
  ["评估中心", "/evaluation"],
  ["模型试验场", "/playground"],
  ["推理服务", "/services"],
  ["资源基准", "/benchmark"],
  ["系统监控", "/monitoring"],
  ["事件与告警", "/alerts"],
] as const;

const CONNECTION_TEXT: Record<ConnectionState, string> = {
  online: "控制平面已连接",
  connecting: "正在连接控制平面",
  offline: "控制平面已断开",
};

export function AppShell({
  children,
  connection,
}: PropsWithChildren<{ connection: ConnectionState }>) {
  const preference = useThemeStore((state) => state.preference);
  const setPreference = useThemeStore((state) => state.setPreference);
  return (
    <div className="app-shell">
      <a className="skip-link" href="#main-content">跳到主要内容</a>
      <header className="topbar">
        <span className="brand">MiniLLM-Lab</span>
        <span>单机训练控制台</span>
        <span className={`connection ${connection}`} role="status" aria-live="polite">
          {CONNECTION_TEXT[connection]}
        </span>
        <label>
          <span className="sr-only">主题</span>
          <select
            aria-label="主题"
            value={preference}
            onChange={(event) => setPreference(event.target.value as ThemePreference)}
          >
            <option value="system">跟随系统</option>
            <option value="dark">深色</option>
            <option value="light">明亮</option>
          </select>
        </label>
      </header>
      <aside className="sidebar">
        <nav aria-label="主导航">
          {NAV_ITEMS.map(([label, href]) => (
            <NavLink key={href} to={href} end={href === "/"}>
              {label}
            </NavLink>
          ))}
        </nav>
      </aside>
      <main className="main-content" id="main-content">{children}</main>
    </div>
  );
}

