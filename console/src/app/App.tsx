import { useEffect, useState } from "react";
import { AppRoutes } from "./routes";
import { AppShell } from "@/components/layout/AppShell";
import { EventStream } from "@/api/eventStream";
import { ConnectionContext, type ConnectionState } from "@/api/connection";
import { readSessionToken } from "@/api/http";

export function App() {
  const [connection, setConnection] = useState<ConnectionState>("connecting");
  useEffect(() => {
    let disposed = false;
    let disconnect: () => void = () => undefined;
    let retry: ReturnType<typeof setTimeout> | undefined;
    const connect = () => {
      if (disposed) return;
      const cursor = Number(sessionStorage.getItem("llm-lab.event-cursor") ?? 0);
      disconnect = new EventStream(readSessionToken()).connect(
        cursor,
        () => undefined,
        () => sessionStorage.setItem("llm-lab.event-cursor", "0"),
        (state) => {
          setConnection(state);
          // 没有会话令牌时重连永远不会成功（服务端会一直 403），
          // 直接停在 offline，避免无限重试把控制台日志刷满。
          if (state === "offline" && !disposed && readSessionToken()) {
            retry = setTimeout(connect, 2000);
          }
        },
      );
    };
    connect();
    return () => { disposed = true; if (retry) clearTimeout(retry); disconnect(); };
  }, []);
  return (
    <ConnectionContext.Provider value={connection}>
      <AppShell connection={connection}>
        <AppRoutes />
      </AppShell>
    </ConnectionContext.Provider>
  );
}
