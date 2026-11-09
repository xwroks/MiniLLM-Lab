import type { ConsoleEvent } from "./types";
import type { ConnectionState } from "./connection";

export type CursorClassification = "stale" | "next" | "gap";

export function classifyCursor(current: number, incoming: number): CursorClassification {
  if (incoming <= current) return "stale";
  if (incoming === current + 1) return "next";
  return "gap";
}

export function applyIncomingCursor(current: number, incoming: number) {
  const accepted = classifyCursor(current, incoming) === "next";
  return { cursor: accepted ? incoming : current, accepted };
}

export class EventStream {
  private socket: WebSocket | null = null;

  constructor(private readonly token: string) {}

  connect(
    cursor: number,
    onEvent: (cursor: number, event: ConsoleEvent) => void,
    onResync: () => void,
    onConnection: (state: ConnectionState) => void,
  ): () => void {
    onConnection("connecting");
    const protocol = location.protocol === "https:" ? "wss" : "ws";
    const url = `${protocol}://${location.host}/ws/console/v1/events?cursor=${cursor}&token=${encodeURIComponent(this.token)}`;
    const socket = new WebSocket(url);
    let offlineReported = false;
    let disposed = false;
    const reportOffline = () => {
      if (disposed || offlineReported) return;
      offlineReported = true;
      onConnection("offline");
    };
    this.socket = socket;
    socket.onopen = () => onConnection("online");
    socket.onclose = reportOffline;
    socket.onerror = reportOffline;
    socket.onmessage = (message) => {
      const payload = JSON.parse(String(message.data));
      if (payload.type === "resync_required") return onResync();
      if (payload.type !== "event") return;
      const classification = classifyCursor(cursor, Number(payload.cursor));
      if (classification === "gap") {
        // 后端事件 id 可能出现空洞（例如历史重复插入曾消耗 AUTOINCREMENT）。
        // 必须把内部 cursor 推进到当前 id，否则之后每条事件都仍是 gap，
        // 会无限触发 resync；跳过的区间由 onResync 走 REST 补拉。
        cursor = Number(payload.cursor);
        sessionStorage.setItem("llm-lab.event-cursor", String(cursor));
        onResync();
        return;
      }
      if (classification === "next") {
        cursor = Number(payload.cursor);
        sessionStorage.setItem("llm-lab.event-cursor", String(cursor));
        onEvent(cursor, payload.event as ConsoleEvent);
      }
    };
    return () => {
      disposed = true;
      socket.close();
      if (this.socket === socket) this.socket = null;
    };
  }
}
