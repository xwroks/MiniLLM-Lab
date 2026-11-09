"""按 CPU 与内存算出安全的 pytest 并行 worker 数。

为什么不能直接用 ``-n auto``：``auto`` 等于逻辑核数，而每个 worker 都要
加载一份 PyTorch（实测约 1.5GB 常驻）。在 24 核 / 31.5GB 的机器上，
24 个 worker 会因为内存耗尽大面积失败：

    OSError: [WinError 1455] 页面文件太小，无法完成操作

实测档位（24 核 / 31.5GB）：

- 8 个 worker：77 秒，全绿
- 12 个 worker：74 秒，全绿
- 16 个 worker：70 秒，全绿
- 24 个 worker：46 秒，但 36 个用例失败（内存打满）

所以上限必须同时受 **CPU** 与 **内存** 约束。输出一个数字，供脚本拼进
``pytest -n N``：

    uv run python scripts/pytest_workers.py
"""

from __future__ import annotations

import os
import platform
import shutil
import sys

# 每个 worker 常驻内存的估算值（加载 PyTorch + 运行时）。
MEMORY_PER_WORKER_GB = 1.5
MAX_WORKERS = 16
# 有 NVIDIA 显卡时收紧上限：显存是全局共享资源，而且 tests/ 里的
# experiments 与部分控制台用例会真的在 GPU 上训练；并行跑多个会直接
# "CUDA error: out of memory"。同时主机内存也更吃紧（worker 自己一份
# PyTorch + 各自拉起的子进程），页面文件不够时会出现 WinError 1455。
MAX_WORKERS_WITH_GPU = 8
MIN_WORKERS = 2


def has_gpu() -> bool:
    """是否存在 NVIDIA 显卡（不导入 torch，避免脚本本身吃 1.5GB 内存）。"""
    return shutil.which("nvidia-smi") is not None


def total_memory_gb() -> float:
    """跨平台读总内存（读不到就保守返回 4GB）。"""
    try:
        if platform.system() == "Windows":
            import ctypes

            class MemoryStatusEx(ctypes.Structure):
                _fields_ = [
                    ("dwLength", ctypes.c_ulong),
                    ("dwMemoryLoad", ctypes.c_ulong),
                    ("ullTotalPhys", ctypes.c_ulonglong),
                    ("ullAvailPhys", ctypes.c_ulonglong),
                    ("ullTotalPageFile", ctypes.c_ulonglong),
                    ("ullAvailPageFile", ctypes.c_ulonglong),
                    ("ullTotalVirtual", ctypes.c_ulonglong),
                    ("ullAvailVirtual", ctypes.c_ulonglong),
                    ("ullAvailExtendedVirtual", ctypes.c_ulonglong),
                ]

            status = MemoryStatusEx()
            status.dwLength = ctypes.sizeof(MemoryStatusEx)
            ctypes.windll.kernel32.GlobalMemoryStatusEx(ctypes.byref(status))  # type: ignore[attr-defined]
            return status.ullTotalPhys / 1024**3
        if platform.system() == "Linux":
            with open("/proc/meminfo", encoding="utf-8") as handle:
                for line in handle:
                    if line.startswith("MemTotal:"):
                        return int(line.split()[1]) / 1024**2
            return 4.0
        import subprocess

        output = subprocess.run(
            ["sysctl", "-n", "hw.memsize"], capture_output=True, text=True, check=False
        )
        return int(output.stdout.strip()) / 1024**3
    except Exception:  # noqa: BLE001 - 读不到内存就按保守值算
        return 4.0


def recommended_workers() -> int:
    """CPU 与内存双重约束下的安全 worker 数。"""
    cpu = os.cpu_count() or 2
    by_memory = int(total_memory_gb() / MEMORY_PER_WORKER_GB)
    upper = MAX_WORKERS_WITH_GPU if has_gpu() else MAX_WORKERS
    return max(MIN_WORKERS, min(cpu - 2, by_memory, upper))


def parallel_args() -> list[str]:
    """给 pytest 的并行参数。

    环境变量 ``LLM_LAB_PYTEST_JOBS`` 可以显式指定：给数字就用它，
    给 ``serial`` / ``0`` / ``none`` 就退回串行。

    这里不用 ``--dist loadgroup``：它按**模块**调度，会把 40 个 lab 的
    参数化用例塞进同一个 worker 串行跑，整套测试从 100 秒涨到 350 秒。
    真正要防的是并行度本身——显存与主机内存都是共享资源，所以有显卡时
    把 worker 数收紧即可。
    """
    explicit = os.environ.get("LLM_LAB_PYTEST_JOBS", "").strip().lower()
    if explicit in {"0", "serial", "none", "off"}:
        return []
    if explicit.isdigit():
        workers = int(explicit)
    else:
        workers = recommended_workers()
    if workers < 2:
        return []
    return ["-n", str(workers)]


def main() -> None:
    if "--count" in sys.argv:
        print(recommended_workers())
        return
    print(" ".join(parallel_args()))


if __name__ == "__main__":
    main()
