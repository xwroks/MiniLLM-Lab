"""可打包的环境诊断入口。"""

from __future__ import annotations

import platform
import re
import shutil
import subprocess
import sys
from importlib import metadata

from .models import CheckResult, ReadinessReport
from .render import emit_report


def driver_result(version_text: str) -> CheckResult:
    """把 `nvidia-smi` 的驱动版本文本解析成检查结果（cu128 需要 >= 570）。"""
    match = re.search(r"(\d+)(?:\.(\d+))?", version_text)
    if not match:
        return CheckResult(
            "hardware.driver",
            "fail",
            f"无法解析 NVIDIA 驱动版本: {version_text}",
            remediation="运行 nvidia-smi 并更新 NVIDIA 驱动",
        )
    version = (int(match.group(1)), int(match.group(2) or 0))
    supported = version >= (570, 0)
    return CheckResult(
        "hardware.driver",
        "pass" if supported else "fail",
        f"NVIDIA 驱动 {version[0]}.{version[1]:02d}",
        details={"minimum": "570.00"},
        remediation=None if supported else "升级 NVIDIA 驱动到 570.00 或更高版本",
    )


def _collect_driver_result() -> CheckResult:
    executable = shutil.which("nvidia-smi")
    if not executable:
        return CheckResult("hardware.driver", "warn", "未找到 nvidia-smi，无法读取驱动版本")
    try:
        completed = subprocess.run(
            [executable, "--query-gpu=driver_version", "--format=csv,noheader"],
            capture_output=True,
            text=True,
            timeout=10,
            check=True,
        )
        versions = [line.strip() for line in completed.stdout.splitlines() if line.strip()]
        if not versions:
            raise ValueError("nvidia-smi 未返回驱动版本")
        results = [driver_result(version) for version in versions]
        return next((result for result in results if result.status == "fail"), results[0])
    except (OSError, subprocess.SubprocessError, ValueError) as exc:
        return CheckResult("hardware.driver", "warn", f"驱动查询失败: {exc}")


def _package_check(name: str) -> CheckResult:
    try:
        return CheckResult(f"dependency.{name}", "pass", f"{name} {metadata.version(name)}")
    except metadata.PackageNotFoundError:
        return CheckResult(
            f"dependency.{name}", "fail", f"缺少依赖 {name}", remediation="运行 uv sync --frozen"
        )


def collect_doctor_report() -> ReadinessReport:
    """收集环境诊断结果：Python、torch、CUDA、依赖与硬件。"""
    version = sys.version_info
    supported = (3, 10) <= version[:2] < (3, 15)
    checks = [
        CheckResult(
            "python",
            "pass" if supported else "fail",
            f"Python {version.major}.{version.minor}.{version.micro} ({platform.system()})",
            remediation=None if supported else "使用 uv python install 3.12",
        )
    ]
    checks.extend(_package_check(name) for name in ("torch", "transformers", "datasets"))
    try:
        from core.hardware import detect_hardware

        hardware = detect_hardware()
        if hardware.has_cuda:
            checks.append(
                CheckResult(
                    "hardware.cuda",
                    "pass",
                    f"{hardware.gpu_name}，显存 {hardware.total_vram_gb:.1f} GB",
                    details={
                        "device": hardware.device,
                        "gpu_name": hardware.gpu_name,
                        "vram_gb": round(hardware.total_vram_gb, 3),
                        "compute_capability": f"{hardware.compute_major}.{hardware.compute_minor}",
                        "bf16": hardware.supports_bf16,
                        "tf32": hardware.supports_tf32,
                    },
                )
            )
            checks.append(_collect_driver_result())
        else:
            checks.append(
                CheckResult(
                    "hardware.cuda",
                    "warn",
                    "macOS 仅提供 CPU 版 PyTorch，将以 CPU 运行"
                    if sys.platform == "darwin"
                    else "CUDA 不可用，将回退 CPU",
                    details={"device": "cpu", "cpu_threads": hardware.cpu_threads},
                    remediation=(
                        "macOS 训练需加 --allow-cpu，或改用 Linux/Windows + NVIDIA GPU"
                        if sys.platform == "darwin"
                        else "正式训练请安装兼容 NVIDIA 驱动并同步 cu128 PyTorch"
                    ),
                )
            )
    except Exception as exc:
        checks.append(
            CheckResult(
                "hardware.cuda",
                "fail",
                f"硬件探测失败: {exc}",
                remediation="检查 PyTorch 安装后重试",
            )
        )
    return ReadinessReport(scope="doctor", checks=tuple(checks))


def run_doctor(*, output_format: str = "text", output: str | None = None) -> int:
    """执行诊断、打印报告并返回进程退出码。"""
    report = collect_doctor_report()
    emit_report(report, output_format, output)
    if output_format == "text" and output is None:
        # guide.md 承诺 doctor 会给出「每阶段 micro_batch/预估显存/安全状态」表;
        # core/config.print_vram_budget 早有实现却一直没有调用入口,这里接上。
        # 任何失败都不能让体检本身退出码变坏:预算表是增值信息,不是门禁。
        try:
            from core.config import load_config, print_vram_budget

            print_vram_budget(load_config(), show_profile=False)
        except Exception as exc:  # 配置损坏/缺 GPU 文件等场景下降级为提示
            print(f"⚠️ 显存预算表生成失败(不影响体检结论): {exc}")
    return 0 if report.ready else 1
