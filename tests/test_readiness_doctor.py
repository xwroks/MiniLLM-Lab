from __future__ import annotations

import io
import json
import sys


def test_doctor_report_serializes_stable_json():
    from llm_lab.readiness import CheckResult, ReadinessReport, render_report

    report = ReadinessReport(
        scope="doctor",
        checks=(CheckResult("python", "pass", "ok"),),
    )

    payload = json.loads(render_report(report, "json"))
    assert payload["schema_version"] == 1
    assert payload["scope"] == "doctor"
    assert payload["checks"][0] == {
        "id": "python",
        "status": "pass",
        "message": "ok",
        "details": {},
        "remediation": None,
    }


def test_json_report_is_ascii_safe_for_windows_pipes():
    from llm_lab.readiness import CheckResult, ReadinessReport, render_report

    rendered = render_report(
        ReadinessReport("doctor", (CheckResult("gpu", "pass", "显存可用"),)),
        "json",
    )
    assert rendered.encode("ascii")


def test_safe_text_can_be_written_to_ascii_stream():
    from llm_lab.readiness import write_console_text

    buffer = io.BytesIO()
    stream = io.TextIOWrapper(buffer, encoding="ascii", errors="strict")
    write_console_text(stream, "通过 ✓")
    stream.flush()
    assert buffer.getvalue().decode("ascii").splitlines() == ["?? ?"]


def test_cli_doctor_does_not_import_root_check_env(monkeypatch, capsys):
    from llm_lab.cli import main

    monkeypatch.setitem(sys.modules, "check_env", None)
    assert main(["doctor", "--format", "json"]) == 0
    assert json.loads(capsys.readouterr().out)["scope"] == "doctor"


def test_console_worker_doctor_does_not_import_root_check_env(monkeypatch):
    import llm_lab.readiness as readiness
    from llm_lab.console.domain.models import DoctorTaskSpec
    from llm_lab.console.workers.runner import _run_doctor

    monkeypatch.setitem(sys.modules, "check_env", None)
    monkeypatch.setattr(readiness, "run_doctor", lambda: 0)

    _run_doctor(DoctorTaskSpec())


def test_doctor_returns_failure_when_transformers_is_missing(monkeypatch, capsys):
    from importlib import metadata

    from llm_lab.readiness import doctor

    real_version = metadata.version

    def version(name: str):
        if name == "transformers":
            raise metadata.PackageNotFoundError(name)
        return real_version(name)

    monkeypatch.setattr(doctor.metadata, "version", version)
    assert doctor.run_doctor(output_format="json") == 1
    assert json.loads(capsys.readouterr().out)["ready"] is False


def test_driver_requirement_rejects_versions_below_570():
    from llm_lab.readiness.doctor import driver_result

    assert driver_result("569.99").status == "fail"
    assert driver_result("570.00").status == "pass"
