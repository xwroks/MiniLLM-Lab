import type { Task, TaskAction } from "@/api/types";
import type { ConnectionState } from "@/api/connection";
import { useEffect, useRef, useState } from "react";

import { useI18n, type MessageKey } from "@/i18n";

const ACTION_LABEL_KEYS: Record<TaskAction, MessageKey> = {
  pause: "tasks.action.pause",
  resume: "tasks.action.resume",
  terminate: "tasks.action.terminate",
  force_terminate: "tasks.action.force_terminate",
  retry: "tasks.action.retry",
  cancel: "tasks.action.cancel",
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
  const { t } = useI18n();
  const [confirmingForce, setConfirmingForce] = useState(false);
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const confirmRef = useRef<HTMLButtonElement | null>(null);
  useEffect(() => {
    if (confirmingForce) confirmRef.current?.focus();
  }, [confirmingForce]);
  const request = (action: TaskAction) => {
    if (action === "force_terminate") {
      setConfirmingForce(true);
      return;
    }
    if (action === "pause" && !window.confirm(t("tasks.pauseWarning"))) return;
    onAction(action);
  };
  return (
    <div aria-label={t("tasks.actions.aria")}>
      <span className={`status status-${task.state}`}>{task.state}</span>
      {task.allowed_actions.map((action) => (
        <button
          key={action}
          type="button"
          disabled={connection !== "online"}
          ref={action === "force_terminate" ? triggerRef : undefined}
          onClick={() => request(action)}
        >
          {t(ACTION_LABEL_KEYS[action])}
        </button>
      ))}
      {confirmingForce && (
        <div className="modal-backdrop" onKeyDown={(event) => { if (event.key === "Escape") { setConfirmingForce(false); triggerRef.current?.focus(); } }}>
          <section role="dialog" aria-modal="true" aria-label={t("tasks.forceDialog.title")} className="card confirm-dialog">
            <h2>{t("tasks.forceDialog.title")}</h2>
            <p>{t("tasks.forceDialog.body")}</p>
            <div className="actions">
              <button type="button" onClick={() => setConfirmingForce(false)}>{t("tasks.forceDialog.back")}</button>
              <button ref={confirmRef} type="button" className="danger" onClick={() => { setConfirmingForce(false); onAction("force_terminate"); }}>
                {t("tasks.forceDialog.confirm")}
              </button>
            </div>
          </section>
        </div>
      )}
    </div>
  );
}
