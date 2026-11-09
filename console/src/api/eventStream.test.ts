import { afterEach, describe, expect, it, vi } from "vitest";

import { applyIncomingCursor, classifyCursor, EventStream } from "./eventStream";

describe("event cursor ordering", () => {
  it("ignores an event at or below the applied cursor", () => {
    expect(applyIncomingCursor(9, 8)).toEqual({ cursor: 9, accepted: false });
  });

  it("accepts the immediately following cursor", () => {
    expect(applyIncomingCursor(9, 10)).toEqual({ cursor: 10, accepted: true });
  });

  it("requests resync when cursor jumps", () => {
    expect(classifyCursor(4, 7)).toBe("gap");
  });
});

describe("event stream connection lifecycle", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("reports one offline transition when error is followed by close", () => {
    class FakeWebSocket {
      static instance: FakeWebSocket;
      onopen: (() => void) | null = null;
      onclose: (() => void) | null = null;
      onerror: (() => void) | null = null;
      onmessage: ((message: { data: string }) => void) | null = null;

      constructor(_url: string) {
        FakeWebSocket.instance = this;
      }

      close() {}
    }

    vi.stubGlobal("WebSocket", FakeWebSocket);
    const states: string[] = [];
    new EventStream("test-token").connect(
      0,
      () => undefined,
      () => undefined,
      (state) => states.push(state),
    );

    FakeWebSocket.instance.onerror?.();
    FakeWebSocket.instance.onclose?.();

    expect(states).toEqual(["connecting", "offline"]);
  });

  it("advances past a gap so the following event is not stuck in resync", () => {
    class FakeWebSocket {
      static instance: FakeWebSocket;
      onopen: (() => void) | null = null;
      onclose: (() => void) | null = null;
      onerror: (() => void) | null = null;
      onmessage: ((message: { data: string }) => void) | null = null;

      constructor(_url: string) {
        FakeWebSocket.instance = this;
      }

      close() {}
    }

    vi.stubGlobal("WebSocket", FakeWebSocket);
    const received: number[] = [];
    let resyncs = 0;
    new EventStream("test-token").connect(
      0,
      (cursor) => received.push(cursor),
      () => { resyncs += 1; },
      () => undefined,
    );

    const send = (cursor: number) =>
      FakeWebSocket.instance.onmessage?.({
        data: JSON.stringify({ type: "event", cursor, event: { id: cursor } }),
      });

    send(5); // 0 -> 5 是空洞：触发一次 resync，并把 cursor 推进到 5
    send(6); // 空洞之后必须能继续接收

    expect(resyncs).toBe(1);
    expect(received).toEqual([6]);
  });
});
