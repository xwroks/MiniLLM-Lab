import type { Artifact, Bootstrap, ConsoleEvent, ServiceRecord, Task, TaskAction, TaskSpec } from "./types";

export class ApiError extends Error {
  constructor(
    public readonly status: number,
    public readonly code: string,
    message: string,
    public readonly fieldErrors?: unknown,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

export class ConsoleApi {
  constructor(private readonly token: string) {}

  private async request<T>(path: string, init: RequestInit = {}): Promise<T> {
    const response = await fetch(`/api/console/v1${path}`, {
      ...init,
      headers: {
        "Content-Type": "application/json",
        "X-Console-Token": this.token,
        ...init.headers,
      },
    });
    const payload = await response.json().catch(() => ({}));
    if (!response.ok) {
      throw new ApiError(
        response.status,
        String(payload.code ?? "request_failed"),
        String(payload.message ?? payload.detail ?? `HTTP ${response.status}`),
        payload.field_errors,
      );
    }
    return payload as T;
  }

  bootstrap(): Promise<Bootstrap> { return this.request("/bootstrap"); }
  listTasks(): Promise<{ items: Task[] }> { return this.request("/tasks"); }
  task(id: string): Promise<Task> { return this.request(`/tasks/${id}`); }
  createTask(spec: TaskSpec, idempotencyKey: string): Promise<Task> {
    return this.request("/tasks", {
      method: "POST",
      headers: { "Idempotency-Key": idempotencyKey },
      body: JSON.stringify(spec),
    });
  }
  act(id: string, action: TaskAction): Promise<Task> {
    return this.request(`/tasks/${id}/actions`, {
      method: "POST",
      body: JSON.stringify({ action, ...(action === "force_terminate" ? { confirmation: "force_terminate" } : {}) }),
    });
  }
  events(id: string, cursor: number, limit = 1000): Promise<{ items: ConsoleEvent[]; next_cursor: number }> {
    return this.request(`/tasks/${id}/events?cursor=${cursor}&limit=${limit}`);
  }
  logs(id: string, stream: "stdout" | "stderr", offset: number, limit = 65536) {
    return this.request<{ text: string; next_offset: number; eof: boolean }>(
      `/tasks/${id}/logs?stream=${stream}&offset=${offset}&limit=${limit}`,
    );
  }
  configs(): Promise<{ items: Array<{ id: string; name: string; yaml: string }> }> {
    return this.request("/configs");
  }
  validateConfig(config: Record<string, unknown>): Promise<Record<string, unknown>> {
    return this.request("/configs/validate", { method: "POST", body: JSON.stringify(config) });
  }
  resolveConfig(config: Record<string, unknown>): Promise<Record<string, unknown>> {
    return this.request("/configs/resolve", { method: "POST", body: JSON.stringify(config) });
  }
  validateConfigFile(id: string): Promise<Record<string, unknown>> {
    return this.request("/configs/file/validate", { method: "POST", body: JSON.stringify({ id }) });
  }
  resolveConfigFile(id: string): Promise<Record<string, unknown>> {
    return this.request("/configs/file/resolve", { method: "POST", body: JSON.stringify({ id }) });
  }
  data(): Promise<{ items: Array<Record<string, unknown> & { id: string; name: string; valid: boolean }> }> {
    return this.request("/data");
  }
  checkpoints(): Promise<{ items: Artifact[] }> { return this.request("/checkpoints"); }
  validateCheckpoint(id: string): Promise<{ valid: boolean; metadata?: Record<string, unknown> }> {
    return this.request(`/checkpoints/${id}/validate`, { method: "POST" });
  }
  deleteCheckpoint(id: string): Promise<{ deleted: boolean; recoverable_path: string }> {
    return this.request(`/checkpoints/${id}`, { method: "DELETE", body: JSON.stringify({ confirmation: "delete" }) });
  }
  artifacts(): Promise<{ items: Artifact[] }> { return this.request("/artifacts"); }
  services(): Promise<{ items: ServiceRecord[] }> { return this.request("/services"); }
  stopService(id: string): Promise<{ id: string; state: string }> {
    return this.request(`/services/${id}/stop`, { method: "POST" });
  }
  telemetry(scope: string, scopeId: string, maxPoints: number): Promise<{ capability: string; items: Array<{ occurred_at: string; metrics: Record<string, number | null>; capabilities: string[] }> }> {
    return this.request(`/system/telemetry?scope=${encodeURIComponent(scope)}&scope_id=${encodeURIComponent(scopeId)}&max_points=${maxPoints}`);
  }
  alerts(): Promise<{ items: Array<{ id: string; code: string; severity: string; state: string; first_seen_at: string; last_seen_at: string; details: Record<string, unknown> }> }> {
    return this.request("/alerts");
  }
}

export function readSessionToken(): string {
  const url = new URL(window.location.href);
  const fromUrl = url.searchParams.get("token");
  if (fromUrl) {
    sessionStorage.setItem("llm-lab.session-token", fromUrl);
    url.searchParams.delete("token");
    window.history.replaceState({}, "", url);
    return fromUrl;
  }
  return sessionStorage.getItem("llm-lab.session-token") ?? "";
}
