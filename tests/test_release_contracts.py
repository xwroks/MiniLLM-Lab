"""发布契约：版本号六处一致、门禁步数固定、生成步骤齐全。"""

from __future__ import annotations

import json
import os
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def _version() -> str:
    """共享代码版号以 pyproject.toml 为准；V2 教程版号独立。"""
    text = (ROOT / "pyproject.toml").read_text(encoding="utf-8")
    match = re.search(r'(?m)^version = "([^"]+)"', text)
    assert match, "pyproject.toml 缺少 project.version"
    return match.group(1)


def test_version_locations_match_version_file():
    version = _version()
    assert re.fullmatch(r"\d+\.\d+\.\d+", version), f"代码版号不是 X.Y.Z: {version}"

    pyproject = (ROOT / "pyproject.toml").read_text(encoding="utf-8")
    assert re.search(rf'^version = "{re.escape(version)}"$', pyproject, re.MULTILINE)

    package_init = (ROOT / "llm_lab" / "__init__.py").read_text(encoding="utf-8")
    assert f'__version__ = "{version}"' in package_init

    package = json.loads((ROOT / "console" / "package.json").read_text(encoding="utf-8"))
    assert package["version"] == version

    package_lock = json.loads((ROOT / "console" / "package-lock.json").read_text(encoding="utf-8"))
    assert package_lock["version"] == version
    assert package_lock["packages"][""]["version"] == version

    uv_lock = (ROOT / "uv.lock").read_text(encoding="utf-8")
    assert re.search(
        rf'name = "minillm-lab"\r?\nversion = "{re.escape(version)}"',
        uv_lock,
    ), "uv.lock 的 minillm-lab 版本未同步"


def test_python_classifiers_cover_requires_python_range():
    """requires-python 支持的每个次版本都要有对应的 PyPI classifier。"""
    text = (ROOT / "pyproject.toml").read_text(encoding="utf-8")
    match = re.search(
        r'requires-python = ">=(\d+)\.(\d+),<(\d+)\.(\d+)"',
        text,
    )
    assert match, "pyproject.toml 的 requires-python 不是预期的 >=X.Y,<X.Y 形式"
    lower_major, lower_minor, upper_major, upper_minor = (int(part) for part in match.groups())
    assert lower_major == upper_major, "跨大版本的 requires-python 需要单独处理"
    expected = {f"{lower_major}.{minor}" for minor in range(lower_minor, upper_minor)}
    classified = set(re.findall(r"Programming Language :: Python :: (\d+\.\d+)", text))
    missing = sorted(expected - classified)
    assert missing == [], f"pyproject.toml 缺少 Python classifier: {missing}"


def test_check_bat_has_thirteen_steps_and_generators():
    """门禁步数与关键步骤都是约定，变了要一起改（ch43 与文档都写了十三步）。"""
    text = (ROOT / "scripts" / "check.bat").read_text(encoding="utf-8")
    assert 'set "TOTAL=13"' in text
    assert text.count("echo [STEP") == 13, "check.bat 必须保持十三步"
    assert "regenerate exercise table and module map" in text
    assert "generate_exercises.py" in text
    assert "generate_module_map.py" in text
    assert "check_readability.py --check" in text
    assert "check_formula_scaffolding.py" in text
    # 首尾两步负责发现"检查过程把仓库改脏"
    assert "worktree_snapshot.py snapshot" in text
    assert "worktree_snapshot.py verify" in text


def test_check_sh_matches_check_bat_steps():
    """Linux/macOS 脚本必须与 Windows 批处理步数一致，不能各走各的。"""
    bat = (ROOT / "scripts" / "check.bat").read_text(encoding="utf-8")
    sh = (ROOT / "scripts" / "_posix_common.sh").read_text(encoding="utf-8")
    bat_steps = re.findall(r"echo \[STEP", bat)
    sh_steps = re.findall(r'echo "\[\d+/13\]', sh)
    assert len(bat_steps) == len(sh_steps) == 13, (
        f"check.bat {len(bat_steps)} 步 / POSIX 门禁 {len(sh_steps)} 步，必须都是十三步"
    )
    for step in (
        "worktree_snapshot.py snapshot",
        "worktree_snapshot.py verify",
        "generate_module_map.py",
    ):
        assert step in bat, f"check.bat 缺少步骤: {step}"
        assert step in sh, f"POSIX 门禁缺少步骤: {step}"
    for wrapper in ("scripts/linux/check.sh", "scripts/macos/check.sh"):
        text = (ROOT / wrapper).read_text(encoding="utf-8")
        assert "posix_run_gate" in text, f"{wrapper} 必须复用共享门禁"
    # 路径分隔符不同：批处理用反斜杠，Shell 用正斜杠
    assert "docs\\build\\build.py" in bat
    assert "docs/build/build.py" in sh


def test_local_gate_runs_chart_runtime_tests():
    """本地门禁必须覆盖图表 JS 单测，不能只靠 CI。"""
    bat = (ROOT / "scripts" / "check.bat").read_text(encoding="utf-8")
    sh = (ROOT / "scripts" / "_posix_common.sh").read_text(encoding="utf-8")
    assert "node --test" in bat, "check.bat 缺少 chart runtime 单测"
    assert "charts\\tests" in bat or "charts/tests" in bat
    assert "node --test" in sh, "POSIX 门禁缺少 chart runtime 单测"
    assert "charts/tests" in sh


def test_local_gate_checks_history_without_rewriting():
    """本地门禁应校验 HISTORY，而不是一边生成一边放行，避免本地绿而 CI 红。"""
    bat = (ROOT / "scripts" / "check.bat").read_text(encoding="utf-8")
    sh = (ROOT / "scripts" / "_posix_common.sh").read_text(encoding="utf-8")
    for name, text in (("check.bat", bat), ("POSIX 门禁", sh)):
        assert "sync_history.py --check" in text, f"{name} 必须用 --check 校验 HISTORY"
        assert "--allow docs/v2/HISTORY.md" not in text, f"{name} 不应再为 HISTORY 的自动改写开绿灯"


def test_release_runs_chart_runtime_tests():
    """发布脚本自己的检查列表也必须覆盖图表 JS 单测，不能只依赖本地门禁。"""
    text = (ROOT / "scripts" / "release.py").read_text(encoding="utf-8")
    assert '"--test"' in text, "release.py 缺少 chart runtime 单测"
    assert "charts/tests" in text


def test_pytest_parallel_is_bounded_by_cpu_and_memory():
    """并行 worker 数必须同时受 CPU 与内存约束，不能用 -n auto。

    每个 worker 都要加载一份 PyTorch（约 1.5GB 常驻）；按核数直接拉满会在
    内存不够的机器上直接打爆（WinError 1455），表现为大面积假失败。
    """
    script = ROOT / "scripts" / "pytest_workers.py"
    assert script.is_file(), "仓库缺少 scripts/pytest_workers.py"

    import importlib.util

    spec = importlib.util.spec_from_file_location("pytest_workers_probe", script)
    assert spec and spec.loader
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)

    assert module.MAX_WORKERS <= 16, "并行上限必须留出内存余量"
    assert module.MEMORY_PER_WORKER_GB >= 1.0, "每个 worker 的内存估算过低"
    assert module.MAX_WORKERS_WITH_GPU <= module.MAX_WORKERS, "有显卡时的上限不能更高"

    workers = module.recommended_workers()
    assert 2 <= workers <= module.MAX_WORKERS
    assert workers <= (os.cpu_count() or 2), "worker 数不能超过 CPU 核数"
    assert workers <= int(module.total_memory_gb() / module.MEMORY_PER_WORKER_GB), (
        "worker 数不能超过内存能支撑的上限"
    )
    if module.has_gpu():
        assert workers <= module.MAX_WORKERS_WITH_GPU, (
            "有显卡时必须收紧并行度：显存是共享资源，并行训练会 OOM"
        )

    # 并行参数不能是 -n auto：每个 worker 都要一份 PyTorch，
    # 16 路并行会直接打爆页面文件（WinError 1455）
    args = module.parallel_args()
    assert "auto" not in args, "不能用 -n auto，worker 数必须由脚本算出来"

    # 两个门禁脚本都必须走同一个计算入口，不能各自写死 -n
    for path in (
        ROOT / "scripts" / "check.bat",
        ROOT / "scripts" / "_posix_common.sh",
    ):
        assert "pytest_workers.py" in path.read_text(encoding="utf-8"), (
            f"{path.name} 必须用 scripts/pytest_workers.py 计算并行度"
        )


def test_blas_threads_are_pinned_for_reproducibility():
    """BLAS 线程数必须固定，否则并行时 lab 的浮点结论会漂移。"""
    conftest = (ROOT / "tests" / "conftest.py").read_text(encoding="utf-8")
    for variable in ("OMP_NUM_THREADS", "MKL_NUM_THREADS"):
        assert f'setdefault("{variable}", "1")' in conftest, (
            f"tests/conftest.py 必须把 {variable} 固定为 1"
        )
