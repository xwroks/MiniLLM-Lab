import { afterEach, describe, expect, it, vi } from "vitest";

import { ConsoleApi } from "./http";

describe("ConsoleApi", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("sends idempotency and session keys on task creation", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify({ id: "task-1" }), {
        status: 201,
        headers: { "Content-Type": "application/json" },
      }),
    );
    vi.stubGlobal("fetch", fetchMock);
    const api = new ConsoleApi("token-1");

    await api.createTask({ type: "doctor" }, "key-1");

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/console/v1/tasks",
      expect.objectContaining({
        headers: expect.objectContaining({
          "Idempotency-Key": "key-1",
          "X-Console-Token": "token-1",
        }),
      }),
    );
  });

  it("maps non-success responses to ApiError", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ code: "bad", message: "错误" }), {
          status: 409,
          headers: { "Content-Type": "application/json" },
        }),
      ),
    );
    const api = new ConsoleApi("token-1");
    await expect(api.listTasks()).rejects.toMatchObject({ status: 409, code: "bad" });
  });
});
