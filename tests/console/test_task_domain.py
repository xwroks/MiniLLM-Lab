from __future__ import annotations

import pytest
from pydantic import TypeAdapter, ValidationError

from llm_lab.console.domain.models import (
    DoctorTaskSpec,
    PrepareTaskSpec,
    ResourceClass,
    TaskAction,
    TaskSpec,
    TaskState,
)
from llm_lab.console.domain.state_machine import (
    IllegalTransition,
    allowed_actions,
    transition,
)


def test_task_spec_rejects_unknown_type():
    with pytest.raises(ValidationError):
        TypeAdapter(TaskSpec).validate_python(
            {"type": "shell", "command": "whoami"}
        )


def test_task_spec_applies_fixed_resource_classes():
    assert DoctorTaskSpec().resource_class is ResourceClass.LIGHTWEIGHT
    assert PrepareTaskSpec().resource_class is ResourceClass.CPU_HEAVY


def test_running_training_can_pause_but_doctor_cannot():
    assert TaskAction.PAUSE in allowed_actions(
        TaskState.RUNNING, "train.pretrain"
    )
    assert TaskAction.PAUSE not in allowed_actions(TaskState.RUNNING, "doctor")


def test_illegal_transition_raises_conflict():
    with pytest.raises(IllegalTransition):
        transition(TaskState.COMPLETED, TaskAction.RETRY)


@pytest.mark.parametrize(
    ("state", "action", "expected"),
    [
        (TaskState.QUEUED, TaskAction.CANCEL, TaskState.CANCELING),
        (TaskState.RUNNING, TaskAction.PAUSE, TaskState.PAUSING),
        (TaskState.PAUSED, TaskAction.RESUME, TaskState.RESUMING),
        (TaskState.FAILED, TaskAction.RETRY, TaskState.RETRYING),
        (TaskState.INTERRUPTED, TaskAction.RESUME, TaskState.RESUMING),
    ],
)
def test_user_action_transitions_are_explicit(state, action, expected):
    assert transition(state, action) is expected
