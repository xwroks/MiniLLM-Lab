export type TaskState =
  | "queued" | "preparing" | "running" | "pausing" | "paused"
  | "resuming" | "canceling" | "canceled" | "completed" | "failed"
  | "retrying" | "interrupted";

export type TaskAction =
  | "pause" | "resume" | "terminate" | "force_terminate" | "retry" | "cancel";

export interface Task {
  id: string;
  type: string;
  display_name: string;
  state: TaskState;
  resource_class: "lightweight" | "cpu_heavy" | "gpu_exclusive";
  spec: Record<string, unknown>;
  run_id: string | null;
  created_at: string;
  updated_at: string;
  allowed_actions: TaskAction[];
}

export interface ConsoleEvent {
  id: number;
  task_id: string;
  attempt_id: string;
  sequence: number;
  event_type: string;
  level: "info" | "warning" | "critical";
  occurred_at: string;
  payload: Record<string, unknown>;
}

export interface Bootstrap {
  version: number;
  protocol_version: number;
  capabilities: { task_types: string[]; websocket: boolean };
  summary: { task_count: number; max_event_cursor: number };
}

export interface Artifact {
  id: string;
  kind: string;
  canonical_path: string;
  relative_path?: string | null;
  fingerprint: string | null;
  metadata: { size?: number; root?: string };
  observed_at: string;
  name: string;
}

export interface ServiceRecord {
  id: string;
  state: TaskState;
  url: string;
  checkpoint_id: string;
  max_concurrency: number;
}

export type TaskSpec =
  | { type: "doctor"; display_name?: string }
  | { type: "prepare"; display_name?: string; config_ref?: string | null; offline?: boolean }
  | ({ type: string } & Record<string, unknown>);
