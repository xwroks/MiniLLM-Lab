"""类型化任务的隔离 worker 入口。"""

from __future__ import annotations

import argparse
import json
import os
import time
import traceback
from pathlib import Path

from pydantic import TypeAdapter

from llm_lab.console.domain.models import (
    BenchmarkTaskSpec,
    DoctorTaskSpec,
    EvaluateTaskSpec,
    GenerateTaskSpec,
    PrepareTaskSpec,
    ServeTaskSpec,
    TaskSpec,
    TrainTaskSpec,
)

from .control import _write_atomic_json
from .event_io import JsonlEventWriter


def _run_doctor(_spec: DoctorTaskSpec) -> None:
    from llm_lab.readiness import run_doctor

    exit_code = run_doctor()
    if exit_code != 0:
        raise RuntimeError("环境诊断未通过，请根据诊断报告修复后重试")


def _run_prepare(spec: PrepareTaskSpec) -> None:
    from core.config import load_config
    from pipeline.data.prepare import prepare_all

    from .paths import resolve_config_ref

    config = load_config(resolve_config_ref(spec.config_ref))
    prepare_all(
        dataset_size=config.dataset_size,
        seq_lens={
            stage: getattr(config, stage).seq_len
            for stage in ("pretrain", "sft", "dpo")
        },
        offline=spec.offline,
        dataset_files=config.data.files,
        raw_dir=config.data.raw_dir,
    )


def run_task(task_path: Path, attempt_dir: Path) -> int:
    wrapper = json.loads(task_path.read_text(encoding="utf-8"))
    task_id = str(wrapper["task_id"])
    attempt = int(wrapper["attempt"])
    spec = TypeAdapter(TaskSpec).validate_python(wrapper["spec"])
    writer = JsonlEventWriter(attempt_dir / "events.jsonl", task_id, attempt)
    _write_atomic_json(
        attempt_dir / "heartbeat.json",
        {
            "pid": os.getpid(),
            "marker": os.environ.get("LLM_LAB_WORKER_MARKER", ""),
            "updated_at": time.time(),
            "phase": "starting",
        },
    )
    writer.emit("worker.started", "info", {"pid": os.getpid()})
    try:
        if isinstance(spec, DoctorTaskSpec):
            _run_doctor(spec)
        elif isinstance(spec, PrepareTaskSpec):
            _run_prepare(spec)
        elif isinstance(spec, TrainTaskSpec):
            from .train import run_train_worker

            result = run_train_worker(
                spec,
                attempt_dir,
                event_sink=lambda event: writer.emit(
                    event.name, "info", event.payload
                ),
            )
            payload = result.to_dict()
            _write_atomic_json(attempt_dir / "result.json", payload)
            writer.emit(
                f"worker.{result.status}",
                "critical" if result.status == "failed" else "info",
                payload,
            )
            return 0 if result.status in {"completed", "paused", "terminated"} else 1
        elif isinstance(spec, EvaluateTaskSpec):
            from .evaluate import run_evaluate_worker

            result = run_evaluate_worker(spec)
            payload = result.to_dict()
            _write_atomic_json(attempt_dir / "result.json", payload)
            writer.emit(f"worker.{result.status}", "info", payload)
            return 0 if result.status == "completed" else 1
        elif isinstance(spec, BenchmarkTaskSpec):
            from .benchmark import run_benchmark_worker

            result = run_benchmark_worker(spec)
            payload = result.to_dict()
            _write_atomic_json(attempt_dir / "result.json", payload)
            writer.emit(f"worker.{result.status}", "info", payload)
            return 0 if result.status == "completed" else 1
        elif isinstance(spec, GenerateTaskSpec):
            from .control import ControlReader
            from .generate import GenerationWorkerContext, run_generate_worker

            reader = ControlReader(attempt_dir / "control.json")
            revision = 0

            def should_terminate():
                nonlocal revision
                request = reader.read_if_new(revision)
                if request is None:
                    return False
                revision = request.revision
                return request.action in {"terminate", "force_terminate", "cancel"}

            result = run_generate_worker(
                spec,
                GenerationWorkerContext(
                    should_terminate=should_terminate,
                    emit=lambda name, payload: writer.emit(name, "info", payload),
                ),
            )
            payload = result.to_dict()
            _write_atomic_json(attempt_dir / "result.json", payload)
            writer.emit(f"worker.{result.status}", "info", payload)
            return 0 if result.status in {"completed", "terminated"} else 1
        elif isinstance(spec, ServeTaskSpec):
            from .control import ControlReader
            from .serve import run_serve_worker

            reader = ControlReader(attempt_dir / "control.json")
            revision = 0

            def should_stop_service():
                nonlocal revision
                request = reader.read_if_new(revision)
                if request is None:
                    return False
                revision = request.revision
                return request.action in {"terminate", "force_terminate", "cancel"}

            result = run_serve_worker(
                spec,
                should_stop=should_stop_service,
                on_ready=lambda payload: writer.emit("serve.ready", "info", payload),
            )
            payload = result.to_dict()
            _write_atomic_json(attempt_dir / "result.json", payload)
            writer.emit(f"worker.{result.status}", "info", payload)
            return 0 if result.status in {"completed", "canceled"} else 1
        else:
            raise ValueError(f"未注册任务类型: {spec.type}")
    except SystemExit as exc:
        if int(exc.code or 0) == 0:
            pass
        else:
            error = {"type": "SystemExit", "message": str(exc.code)}
            _write_atomic_json(
                attempt_dir / "result.json",
                {"status": "failed", "error": error},
            )
            writer.emit("worker.failed", "critical", {"error": error})
            return int(exc.code or 1)
    except BaseException as exc:
        error = {
            "type": type(exc).__name__,
            "message": str(exc),
            "traceback": traceback.format_exc(limit=20),
        }
        _write_atomic_json(
            attempt_dir / "result.json",
            {"status": "failed", "error": error},
        )
        writer.emit("worker.failed", "critical", {"error": error})
        return 1

    _write_atomic_json(attempt_dir / "result.json", {"status": "completed"})
    _write_atomic_json(
        attempt_dir / "heartbeat.json",
        {
            "pid": os.getpid(),
            "marker": os.environ.get("LLM_LAB_WORKER_MARKER", ""),
            "updated_at": time.time(),
            "phase": "completed",
        },
    )
    writer.emit("worker.completed", "info", {})
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser()
    parser.add_argument("--task", type=Path, required=True)
    parser.add_argument("--attempt-dir", type=Path, required=True)
    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    return run_task(args.task, args.attempt_dir)


if __name__ == "__main__":
    raise SystemExit(main())
