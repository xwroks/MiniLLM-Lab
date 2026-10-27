<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v1/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# Cross-Platform Training Readiness Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 交付 Windows/Linux 一键环境配置、可打包 doctor、结构化训练就绪检查和正式训练准备脚本，使真实训练开始前的阻塞项可自动发现并可靠拦截。

**Architecture:** PowerShell/Bash 只负责 uv 与 Python 引导，所有环境、数据、磁盘和阶段依赖判断集中在 `llm_lab.readiness`。CLI 公开 `doctor` 与 `ready`，准备脚本只编排这些稳定接口，不复制判定规则。

**Tech Stack:** Python 3.12、argparse、dataclasses、PyTorch、uv、PowerShell 5.1+、Bash 4+、pytest。

**Spec:** `docs/superpowers/specs/2026-09-24-cross-platform-training-readiness-design.md`

## Global Constraints

- Windows 10/11 与主流 x86_64 Linux 必须使用同一就绪判定逻辑。
- setup 默认使用 uv 管理 Python 3.12，已有兼容环境允许复用。
- 不自动安装或升级 NVIDIA 驱动，不自动开始长时间训练。
- 不覆盖 `user_config.yaml`、数据和 checkpoint，不执行破坏性清理。
- online/offline 行为必须明确；offline 不得发起网络请求。
- CPU 仅在显式 `--allow-cpu` 时可通过正式训练就绪门禁。
- 每项代码行为采用 RED→GREEN→REFACTOR；当前目录无 Git，提交步骤记录为不可用。

## Review Focus

- 从 wheel 在项目目录外运行：doctor 必须不依赖根目录 `check_env.py`。
- 非 UTF-8 Windows 终端：文本输出必须安全降级且不崩溃。
- 损坏或部分生成的数据：ready 必须失败，不能只检查文件存在。
- CPU/驱动/CUDA 组合异常：正式训练默认失败，显式 CPU 模式才降级。
- setup/prepare 重跑与离线模式：不得覆盖用户状态或偷偷联网。

---

### Task 1: 可打包 Doctor 与安全输出

**Files:**
- Create: `llm_lab/readiness/__init__.py`
- Create: `llm_lab/readiness/models.py`
- Create: `llm_lab/readiness/render.py`
- Create: `llm_lab/readiness/doctor.py`
- Modify: `check_env.py`
- Modify: `llm_lab/cli.py`
- Test: `tests/test_readiness_doctor.py`
- Modify: `tests/test_distribution.py` if present, otherwise `tests/console/test_distribution.py`

**Interfaces:**
- Produces: `CheckResult`, `ReadinessReport`, `collect_doctor_report()`, `render_report()`, `write_report_atomic()`.
- Consumes: `core.hardware.detect_hardware()` and installed package metadata.

- [ ] **Step 1: Write failing tests**

```python
def test_doctor_report_serializes_stable_json():
    report = ReadinessReport(scope="doctor", checks=[CheckResult("python", "pass", "ok")])
    assert json.loads(render_report(report, "json"))["checks"][0]["id"] == "python"


def test_safe_text_can_be_written_to_ascii_stream():
    stream = io.TextIOWrapper(io.BytesIO(), encoding="ascii", errors="strict")
    write_console_text(stream, "通过 ✓")
    stream.flush()


def test_cli_doctor_does_not_import_root_check_env(monkeypatch):
    monkeypatch.setitem(sys.modules, "check_env", None)
    assert main(["doctor", "--format", "json"]) == 0
```

- [ ] **Step 2: Verify RED**

Run: `.venv/Scripts/python.exe -m pytest tests/test_readiness_doctor.py -q` (Windows) or `.venv/bin/python -m pytest tests/test_readiness_doctor.py -q` (Linux)  
Expected: FAIL because `llm_lab.readiness` and doctor flags do not exist.

- [ ] **Step 3: Implement minimal package**

Implement immutable dataclasses with `to_dict()`, JSON/text rendering, encoding-safe `write_console_text`, atomic report writes, and doctor collection. Make root `check_env.py` call `llm_lab.readiness.doctor.main`; make CLI doctor call the packaged module and add `--format/--output`.

- [ ] **Step 4: Verify GREEN and distribution behavior**

Run: `.venv/Scripts/python.exe -m pytest tests/test_readiness_doctor.py tests/console/test_distribution.py -q`  
Expected: PASS, including installed-entry behavior without importing root `check_env.py`.

- [ ] **Step 5: Record completion**

Record tests and changed files in the SDD ledger; Git commit is skipped because the workspace is not a repository.

### Task 2: 阶段化训练就绪检查与 CLI

**Files:**
- Create: `llm_lab/readiness/checks.py`
- Create: `llm_lab/readiness/ready.py`
- Modify: `llm_lab/cli.py`
- Test: `tests/test_readiness_checks.py`
- Test: `tests/test_readiness_cli.py`

**Interfaces:**
- Consumes: `ReadinessReport`, `CheckResult`, `load_config()`, `pipeline.data.prepare.PROCESSED_DIR`, `pipeline.train.trainer.CKPT_DIR`.
- Produces: `collect_ready_report(stage, config_path=None, allow_cpu=False, min_free_disk_gb=None, project_root=None)` and `LLM-Lab ready`.

- [ ] **Step 1: Write failing data and dependency tests**

```python
def test_pretrain_fails_when_processed_data_is_missing(tmp_path):
    report = collect_ready_report("pretrain", project_root=tmp_path, hardware=CUDA_OK)
    assert report.ready is False
    assert report.by_id("data.pretrain").status == "fail"


def test_sft_requires_pretrain_checkpoint(tmp_path, complete_sft_data):
    report = collect_ready_report("sft", project_root=tmp_path, hardware=CUDA_OK)
    assert report.by_id("checkpoint.pretrain").status == "fail"


def test_cpu_requires_explicit_allow_flag(tmp_path, complete_pretrain_data):
    assert collect_ready_report("pretrain", project_root=tmp_path, hardware=CPU_ONLY).ready is False
    assert (
        collect_ready_report("pretrain", project_root=tmp_path, hardware=CPU_ONLY, allow_cpu=True)
        .by_id("hardware.cuda")
        .status
        == "warn"
    )
```

- [ ] **Step 2: Verify RED**

Run: `.venv/Scripts/python.exe -m pytest tests/test_readiness_checks.py tests/test_readiness_cli.py -q`  
Expected: FAIL because readiness collectors and CLI command are missing.

- [ ] **Step 3: Implement checks**

Validate config, tokenizer files/vocabulary, stage `.bin` and `*_meta.json`, expected keys and nonzero sizes, sequence length, writable output directories, free disk, CUDA policy, upstream checkpoint existence/readability, and default service port. Add `ready` parser arguments and return `1` for report failures, `2` for invalid input.

- [ ] **Step 4: Verify GREEN**

Run: `.venv/Scripts/python.exe -m pytest tests/test_readiness_checks.py tests/test_readiness_cli.py tests/test_cli.py -q`  
Expected: PASS.

- [ ] **Step 5: Record completion**

Record the exact command and result in the ledger.

### Task 3: 数据准备后完整性门禁

**Files:**
- Modify: `pipeline/data/prepare.py`
- Modify: `llm_lab/cli.py`
- Test: `tests/test_data_readiness.py`
- Modify: `tests/test_regressions.py`

**Interfaces:**
- Consumes: `validate_stage_data(stage, processed_dir, expected_seq_len)` from Task 2.
- Produces: prepare completion only after all three stage manifests pass validation.

- [ ] **Step 1: Write failing tests**

```python
def test_prepare_rejects_zero_length_output(monkeypatch, tmp_path):
    monkeypatch.setattr(prepare, "PROCESSED_DIR", tmp_path)
    create_empty_declared_artifacts(tmp_path, "pretrain")
    with pytest.raises(ValueError, match="pretrain"):
        validate_prepared_outputs({"pretrain": 512, "sft": 512, "dpo": 512})


def test_offline_missing_file_never_calls_downloader(monkeypatch, tmp_path):
    monkeypatch.setattr(prepare, "RAW_DIR", tmp_path)
    calls = []
    monkeypatch.setattr(
        prepare, "dataset_file_download", lambda **kwargs: calls.append(kwargs), raising=False
    )
    with pytest.raises(FileNotFoundError):
        prepare.download_dataset("pretrain", offline=True)
    assert calls == []
```

- [ ] **Step 2: Verify RED**

Run: `.venv/Scripts/python.exe -m pytest tests/test_data_readiness.py tests/test_regressions.py -q`  
Expected: new output validation test FAILS.

- [ ] **Step 3: Implement post-prepare validation**

Add `validate_prepared_outputs(seq_lens)` and call it after all stages complete. Preserve existing files on failure and surface the first actionable stage/file error.

- [ ] **Step 4: Verify GREEN**

Run: `.venv/Scripts/python.exe -m pytest tests/test_data_readiness.py tests/test_regressions.py tests/test_data_manifest.py -q`  
Expected: PASS.

- [ ] **Step 5: Record completion**

Record result in the ledger.

### Task 4: Windows 一键配置脚本

**Files:**
- Modify: `setup.ps1`
- Create: `tests/scripts/test_setup_scripts.py`

**Interfaces:**
- Consumes: `LLM-Lab doctor`, `LLM-Lab prepare`, `LLM-Lab ready`.
- Produces: PowerShell parameters `WithData`, `WithMonitoring`, `Offline`, `AllowCpu`, `PythonVersion`, `SkipPythonInstall`.

- [ ] **Step 1: Write failing script behavior tests**

Use a temporary fake `uv.exe` that records argv and returns controlled codes. Execute `setup.ps1 -Help` and `setup.ps1 -Offline -SkipPythonInstall` in a copied fixture. Assert help exits 0, offline adds `--offline` to prepare when data is requested, monitoring adds `--extra monitoring`, and a failing ready call propagates nonzero.

- [ ] **Step 2: Verify RED**

Run: `.venv/Scripts/python.exe -m pytest tests/scripts/test_setup_scripts.py -k windows -q`  
Expected: FAIL because new parameters/behavior are absent.

- [ ] **Step 3: Refactor setup.ps1**

Use uv-managed Python 3.12, `uv sync --frozen`, optional `--extra monitoring`, strict `$LASTEXITCODE` checks, ASCII-safe status labels, and shared CLI calls. Never invoke driver installers or overwrite configuration.

- [ ] **Step 4: Verify GREEN and parseability**

Run: `.venv/Scripts/python.exe -m pytest tests/scripts/test_setup_scripts.py -k windows -q`  
Run: `powershell.exe -NoProfile -Command "$null=[System.Management.Automation.Language.Parser]::ParseFile('setup.ps1',[ref]$null,[ref]$errors); if($errors.Count){$errors; exit 1}"`  
Expected: tests PASS and parser exits 0.

- [ ] **Step 5: Record completion**

Record result in the ledger.

### Task 5: Linux 一键配置脚本

**Files:**
- Create: `setup.sh`
- Modify: `tests/scripts/test_setup_scripts.py`

**Interfaces:**
- Consumes: same CLI contracts as Task 4.
- Produces: Bash flags `--with-data`, `--with-monitoring`, `--offline`, `--allow-cpu`, `--python-version`.

- [ ] **Step 1: Write failing Linux tests**

Execute the script with `bash --help` and a fake uv on PATH. Assert Bash version guard, argument rejection, offline propagation, `uv python install 3.12`, `uv sync --frozen`, and ready failure propagation.

- [ ] **Step 2: Verify RED**

Run: `.venv/Scripts/python.exe -m pytest tests/scripts/test_setup_scripts.py -k linux -q`  
Expected: FAIL because `setup.sh` is absent.

- [ ] **Step 3: Implement setup.sh**

Use `set -Eeuo pipefail`, root-relative paths, curl/wget uv bootstrap, no implicit sudo, no driver installation, platform-specific remediation messages, and common CLI calls.

- [ ] **Step 4: Verify GREEN and Bash syntax**

Run: `.venv/Scripts/python.exe -m pytest tests/scripts/test_setup_scripts.py -k linux -q`  
Run: `bash -n setup.sh`  
Expected: PASS; if Bash is unavailable on Windows, syntax verification is recorded as environment skip and covered by test tokenization plus Linux CI configuration.

- [ ] **Step 5: Record completion**

Record test and any platform skip in the ledger.

### Task 6: 正式训练准备编排脚本

**Files:**
- Create: `scripts/prepare_full_run.ps1`
- Create: `scripts/prepare_full_run.sh`
- Create: `tests/scripts/test_prepare_full_run.py`

**Interfaces:**
- Consumes: setup and CLI commands from Tasks 1-5.
- Produces: `runs/readiness/latest.json`, timestamped report, and strict pretrain-ready exit code.

- [ ] **Step 1: Write failing orchestration tests**

Run both scripts with fake uv and `DryRun/--dry-run`; assert dry-run never calls prepare/benchmark, normal mode calls doctor→prepare→benchmark→ready in order, offline reaches prepare as `--offline`, and report paths are passed to doctor/ready.

- [ ] **Step 2: Verify RED**

Run: `.venv/Scripts/python.exe -m pytest tests/scripts/test_prepare_full_run.py -q`  
Expected: FAIL because scripts are absent.

- [ ] **Step 3: Implement both scripts**

Create report directory safely, invoke the stable CLI in the specified order, skip CUDA benchmark only when CPU is explicitly allowed, stop on the first nonzero exit, and never launch training.

- [ ] **Step 4: Verify GREEN**

Run: `.venv/Scripts/python.exe -m pytest tests/scripts/test_prepare_full_run.py tests/scripts/test_setup_scripts.py -q`  
Expected: PASS.

- [ ] **Step 5: Record completion**

Record result in the ledger.

### Task 7: 打包、跨平台自动化与文档

**Files:**
- Modify: `pyproject.toml`
- Create: `.github/workflows/cross-platform-readiness.yml`
- Create: `docs/deployment.md`
- Modify: `README.md`
- Modify: `docs/guide.md`
- Modify: `docs/faq.md`
- Modify: `docs/training-console.md`
- Modify: `tests/console/test_distribution.py`

**Interfaces:**
- Consumes: all previous public commands/scripts.
- Produces: Python support range, Windows/Linux CI matrix, deployment documentation, wheel acceptance.

- [ ] **Step 1: Write failing wheel acceptance test**

Build a wheel, install it into a temporary venv from outside the repository, and assert `LLM-Lab doctor --format json` returns a parseable report and `LLM-Lab ready --stage pretrain --format json` returns a structured nonready report rather than an import error.

- [ ] **Step 2: Verify RED**

Run: `.venv/Scripts/python.exe -m pytest tests/console/test_distribution.py -q`  
Expected: FAIL on the current root-module doctor dependency.

- [ ] **Step 3: Complete metadata, CI and documentation**

Set the tested Python range to `>=3.10,<3.15`, add a Windows/Linux CI workflow for CPU-safe tests and shell syntax, document exact setup/ready commands, offline recovery and driver policy, and remove claims that training auto-downloads data when it does not.

- [ ] **Step 4: Verify package acceptance**

Run: `powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/build_console.ps1`  
Expected: frontend checks, wheel build, distribution and idle-resource tests PASS.

- [ ] **Step 5: Record completion**

Record artifact path and tests in the ledger.

### Task 8: 本机正式训练前验收与全量验证

**Files:**
- Create: `runs/readiness/` reports at runtime only
- Modify: `.superpowers/sdd/2026-09-24-cross-platform-training-readiness/progress.md`

**Interfaces:**
- Consumes: completed product.
- Produces: fresh verification evidence and exact remaining external blocker list.

- [ ] **Step 1: Run full Python suite**

Run: `.venv/Scripts/python.exe -m pytest -q`  
Expected: all tests pass; only documented platform capability skips are allowed.

- [ ] **Step 2: Run frontend suite and build**

Run: `npm test -- --run`, `npm run typecheck`, `npm run build` from `console/`  
Expected: all commands exit 0.

- [ ] **Step 3: Run current-machine diagnostics**

Run: `.venv/Scripts/python.exe -m llm_lab.cli doctor --format json --output runs/readiness/doctor.json`  
Run: `.venv/Scripts/python.exe -m llm_lab.cli ready --stage pretrain --format json --output runs/readiness/pretrain.json`  
Expected: doctor exits 0; ready reports current data state accurately and exits nonzero until data is prepared.

- [ ] **Step 4: Run dry-run preparation and GPU benchmark**

Run: `powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/prepare_full_run.ps1 -DryRun`  
Run: `.venv/Scripts/python.exe -m llm_lab.cli benchmark --profile minimal --steps 1 --warmup 1 --cuda-only --output runs/readiness/gpu-smoke.json`  
Expected: dry-run performs no downloads; CUDA benchmark records available metrics on the current RTX 5070 Ti Laptop GPU.

- [ ] **Step 5: Final review and ledger**

Review every spec completion criterion against test output and reports. Record rulings, platform skips and any remaining external-only step; do not describe unprepared data as ready.
