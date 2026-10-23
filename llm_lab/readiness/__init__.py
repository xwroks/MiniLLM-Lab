"""跨平台环境诊断与训练就绪检查。"""
from .doctor import collect_doctor_report, run_doctor
from .models import CheckResult, ReadinessReport
from .render import emit_report, render_report, write_console_text, write_report_atomic
from .checks import validate_stage_data
from .ready import collect_ready_report, run_ready
__all__ = ["CheckResult", "ReadinessReport", "collect_doctor_report", "emit_report",
           "render_report", "run_doctor", "write_console_text", "write_report_atomic",
           "collect_ready_report", "run_ready", "validate_stage_data"]
