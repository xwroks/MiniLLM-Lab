<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../../architecture.md)、[教程说明](../../../v2/README.md) 和 [CHANGELOG](../../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# SDD ledger — plan: docs/superpowers/plans/2026-09-24-cross-platform-training-readiness.md

Ruling: 当前目录不是 Git 仓库，原生 SDD workspace 脚本也被 Windows 拒绝执行；使用计划同名目录手工维护台账，不创建 worktree、不提交 commit — 代价：无法提供 commit 范围，只能以文件与测试证据审计。

Pre-flight: Task 1 produces ReadinessReport/CheckResult/render APIs consumed by Tasks 2 and 7; names are consistent.
Pre-flight: Task 2 produces collect_ready_report/validate_stage_data consumed by Tasks 3, 4, 5, 6; command and signatures are consistent.
Pre-flight: Tasks 4 and 5 expose platform-equivalent setup flags consumed by docs and orchestration; casing differs only by shell convention.
Pre-flight: Task 6 consumes CLI commands rather than Python internals, preserving platform isolation.

Task 1: Ruling: ASCII 输出测试按平台换行符比较行内容，不固定 LF — Windows TextIO 正常转换为 CRLF，安全输出契约不规定换行字节 — 代价：不会检测意外的 LF/CRLF 变化。

Task 1: complete (no git commits; tests: python -m pytest tests/test_readiness_doctor.py tests/console/test_distribution.py -q → 4 passed).

Task 2: Ruling: `collect_ready_report` 增加仅供测试和嵌入调用的 `hardware` 注入参数 — 避免单元测试依赖真实 GPU，同时 CLI 始终执行真实探测 — 代价：公开 Python API 多一个高级参数。
Task 2: complete (no git commits; tests: python -m pytest tests/test_readiness_checks.py tests/test_readiness_cli.py tests/test_cli.py -q → 8 passed).

Task 3: complete (no git commits; tests: python -m pytest tests/test_data_readiness.py tests/test_regressions.py tests/test_data_manifest.py -q → 16 passed).

Task 4: Ruling: Windows setup 源文件保持 ASCII，中文说明放入文档 — Windows PowerShell 5.1 会把无 BOM UTF-8 脚本按本地代码页解析 — 代价：脚本内帮助为英文，但命令参数不变。
Task 4: complete (no git commits; PowerShell parser clean; setup script tests included in combined result below).
Task 5: complete (Linux script implemented; local Windows lacks runnable Bash, syntax/runtime check deferred to Linux CI; combined setup tests: 2 passed, 1 platform skip).

Task 6: Ruling: 脚本测试替身必须模拟 `--output` 创建报告文件 — `latest.json` 复制是编排契约的一部分，不能在生产脚本中为不完整测试替身降级 — 代价：测试替身代码略复杂。
Task 6: complete (no git commits; tests: python -m pytest tests/scripts/test_prepare_full_run.py tests/scripts/test_setup_scripts.py -q → 4 passed, 1 platform skip).

Task 7: Ruling: wheel 外部运行测试使用当前已同步环境加独立 `--target` wheel 安装，而不是基于解释器底座创建 `--system-site-packages` venv — Windows uv 环境的 `sys.executable` 指向运行时底座，后者不含项目依赖 — 代价：测试证明 wheel 覆盖优先级和根目录独立性，但不重复下载全部依赖。

Task 7: Ruling: `uv lock --offline` 在专用空缓存无法解析依赖，随后使用正常解析更新锁文件；该操作只更新项目锁文件、不安装依赖 — 代价：锁文件包含当前索引解析出的 monitoring extra 版本。
Task 7: complete (build_console.ps1 → frontend 10 files/18 tests, typecheck, production build, wheel build, distribution/idle 3 passed; artifact dist/console-20260924-171808760/llm_lab-0.1.0-py3-none-any.whl).

Task 8: Ruling: 正式准备流程不隐式启动真实训练，也不在最终验证中下载训练数据；`ready` 必须因缺少数据返回非零，以证明 fail-closed 门禁有效 — 代价：首次训练前仍需显式运行带数据准备的脚本，产生网络流量与数据文件。
Task 8: complete (doctor exit 0; CUDA minimal benchmark passed; dry-run did not create data; ready exit 1 only because `data/processed/pretrain_meta.json` is absent; reports: runs/readiness/doctor.json, runs/readiness/gpu-smoke.json, runs/readiness/pretrain.json).

Final review: active instruction prohibited sub-agent delegation and the workspace is not a Git repository, so review was performed directly against the implementation and packaged artifact. The review found and fixed a wheel-only defect where the console doctor worker imported root `check_env.py`; a regression test now enforces the package boundary. Other review fixes retained in the final tree include ASCII-safe JSON output, read-only readiness checks, packaged tokenizer fallback, dependency and NVIDIA driver gates, tokenizer fingerprint validation, `--no-sync` dry-run behavior, and absolute report directory support.

Final verification: `uv run --no-sync pytest -q` → 157 passed, 2 skipped, 1 existing Starlette/httpx deprecation warning; `scripts/build_console.ps1` → frontend 10 files/18 tests passed, TypeScript typecheck passed, Vite production build passed, wheel built, packaged distribution/idle tests 3 passed; `uv lock --check` passed; PowerShell parser passed for both Windows scripts. Latest artifact: `dist/console-20260924-173312918/llm_lab-0.1.0-py3-none-any.whl`.

Post-plan real-run readiness: downloaded and processed the miniature datasets (pretrain 10,000, SFT 5,000, DPO 1,000), then passed the strict pretrain gate with zero failures. A real-data smoke run completed one optimizer update and intentionally terminated at the update boundary, producing `checkpoints/pretrain_state/latest.pth` without creating a misleading `pretrain_best.pth`.

Post-plan fixes discovered by the real-data smoke run: the unified CLI now configures encoding-safe console output on Windows, and `LengthBucketBatchSampler` accepts NumPy/memmap length arrays without ambiguous truth-value evaluation. Both fixes were developed with failing regression tests first.

Post-plan final verification: Python suite → 159 passed, 2 platform skips, 1 existing Starlette/httpx warning; frontend → 10 files/18 tests passed; TypeScript typecheck and production build passed; packaged distribution/idle tests → 3 passed. Latest artifact: `dist/console-20260924-180135755/llm_lab-0.1.0-py3-none-any.whl`.
