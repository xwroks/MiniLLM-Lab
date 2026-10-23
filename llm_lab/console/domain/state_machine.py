"""显式任务状态机。"""

from __future__ import annotations

from .models import TaskAction, TaskState


class IllegalTransition(ValueError):
    """动作与当前任务状态不兼容。"""


_ACTION_TRANSITIONS: dict[tuple[TaskState, TaskAction], TaskState] = {
    (TaskState.QUEUED, TaskAction.CANCEL): TaskState.CANCELING,
    (TaskState.PREPARING, TaskAction.CANCEL): TaskState.CANCELING,
    (TaskState.RUNNING, TaskAction.PAUSE): TaskState.PAUSING,
    (TaskState.RUNNING, TaskAction.TERMINATE): TaskState.CANCELING,
    (TaskState.PAUSING, TaskAction.FORCE_TERMINATE): TaskState.CANCELING,
    # CANCELING 卡死（worker 不响应取消）时的逃生门：
    # 强杀进程树，任务仍停在 CANCELING，由 watchdog/worker 结果收尾为 CANCELED
    (TaskState.CANCELING, TaskAction.FORCE_TERMINATE): TaskState.CANCELING,
    (TaskState.RESUMING, TaskAction.TERMINATE): TaskState.CANCELING,
    (TaskState.PAUSED, TaskAction.RESUME): TaskState.RESUMING,
    (TaskState.PAUSED, TaskAction.CANCEL): TaskState.CANCELING,
    (TaskState.FAILED, TaskAction.RETRY): TaskState.RETRYING,
    (TaskState.INTERRUPTED, TaskAction.RESUME): TaskState.RESUMING,
    (TaskState.INTERRUPTED, TaskAction.CANCEL): TaskState.CANCELING,
}

_INTERNAL_TRANSITIONS: frozenset[tuple[TaskState, TaskState]] = frozenset(
    {
        (TaskState.QUEUED, TaskState.PREPARING),
        (TaskState.PREPARING, TaskState.RUNNING),
        (TaskState.PREPARING, TaskState.FAILED),
        (TaskState.RUNNING, TaskState.COMPLETED),
        (TaskState.RUNNING, TaskState.FAILED),
        (TaskState.RUNNING, TaskState.INTERRUPTED),
        (TaskState.PAUSING, TaskState.PAUSED),
        (TaskState.PAUSING, TaskState.FAILED),
        (TaskState.PAUSING, TaskState.INTERRUPTED),
        (TaskState.RESUMING, TaskState.RUNNING),
        (TaskState.RESUMING, TaskState.FAILED),
        (TaskState.RESUMING, TaskState.RUNNING),
        (TaskState.RETRYING, TaskState.QUEUED),
        (TaskState.CANCELING, TaskState.CANCELED),
        (TaskState.CANCELING, TaskState.INTERRUPTED),
    }
)


def transition(state: TaskState, action: TaskAction) -> TaskState:
    try:
        return _ACTION_TRANSITIONS[(state, action)]
    except KeyError as exc:
        raise IllegalTransition(f"{state.value} 不允许执行 {action.value}") from exc


def advance(current: TaskState, target: TaskState) -> TaskState:
    if (current, target) not in _INTERNAL_TRANSITIONS:
        raise IllegalTransition(f"{current.value} 不能推进到 {target.value}")
    return target


def allowed_actions(state: TaskState, task_type: str) -> frozenset[TaskAction]:
    actions = {
        action
        for (source, action), _target in _ACTION_TRANSITIONS.items()
        if source is state
    }
    if not task_type.startswith("train."):
        actions.discard(TaskAction.PAUSE)
        actions.discard(TaskAction.RESUME)
    return frozenset(actions)
