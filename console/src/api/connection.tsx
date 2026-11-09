import { createContext, useContext } from "react";

export type ConnectionState = "connecting" | "online" | "offline";

/** 控制面 WebSocket 连接状态：页面用它决定是否允许触发写操作。 */
export const ConnectionContext = createContext<ConnectionState>("connecting");

export function useConnection(): ConnectionState {
  return useContext(ConnectionContext);
}
