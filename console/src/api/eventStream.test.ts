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
});
