import type { ConsoleEvent } from "./types";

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

export type ConnectionState = "connecting" | "online" | "offline";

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
      if (classification === "gap") return onResync();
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
