import { useEffect, useState } from "react";
import { AppRoutes } from "./routes";
import { AppShell } from "@/components/layout/AppShell";
import { EventStream, type ConnectionState } from "@/api/eventStream";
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
          if (state === "offline" && !disposed) retry = setTimeout(connect, 2000);
        },
      );
    };
    connect();
    return () => { disposed = true; if (retry) clearTimeout(retry); disconnect(); };
  }, []);
  return (
    <AppShell connection={connection}>
      <AppRoutes />
    </AppShell>
  );
}
