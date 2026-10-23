import type { Task, TaskAction } from "@/api/types";
import type { ConnectionState } from "@/components/layout/AppShell";
import { useEffect, useRef, useState } from "react";

const LABELS: Record<TaskAction, string> = {
  pause: "安全暂停",
  resume: "恢复训练",
  terminate: "终止任务",
  force_terminate: "强制终止",
  retry: "重试",
  cancel: "取消任务",
};

export function TaskActions({
  task,
  connection,
  onAction,
}: {
  task: Task;
  connection: ConnectionState;
  onAction: (action: TaskAction) => void;
}) {
  const [confirmingForce, setConfirmingForce] = useState(false);
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const confirmRef = useRef<HTMLButtonElement | null>(null);
  useEffect(() => {
    if (confirmingForce) confirmRef.current?.focus();
  }, [confirmingForce]);
  const request = (action: TaskAction) => {
    const warning = action === "pause"
      ? "训练会在下一个完整更新边界保存 checkpoint 后暂停。"
      : action === "force_terminate"
        ? null
        : null;
    if (action === "force_terminate") {
      setConfirmingForce(true);
      return;
    }
    if (!warning || window.confirm(warning)) onAction(action);
  };
  return (
    <div aria-label="任务操作">
      <span className={`status status-${task.state}`}>{task.state}</span>
      {task.allowed_actions.map((action) => (
        <button
          key={action}
          type="button"
          disabled={connection !== "online"}
          ref={action === "force_terminate" ? triggerRef : undefined}
          onClick={() => request(action)}
        >
          {LABELS[action]}
        </button>
      ))}
      {confirmingForce && (
        <div className="modal-backdrop" onKeyDown={(event) => { if (event.key === "Escape") { setConfirmingForce(false); triggerRef.current?.focus(); } }}>
          <section role="dialog" aria-modal="true" aria-label="可能丢失当前未保存进度" className="card confirm-dialog">
            <h2>可能丢失当前未保存进度</h2>
            <p>仅在安全暂停长期无响应时使用；最近 checkpoint 之前的进度不可恢复。</p>
            <div className="actions">
              <button type="button" onClick={() => setConfirmingForce(false)}>返回</button>
              <button ref={confirmRef} type="button" className="danger" onClick={() => { setConfirmingForce(false); onAction("force_terminate"); }}>
                确认强制终止
              </button>
            </div>
          </section>
        </div>
      )}
    </div>
  );
}
