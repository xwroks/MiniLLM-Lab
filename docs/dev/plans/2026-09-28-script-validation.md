<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v1/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# 项目脚本全量验证计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 验证 LLM-Lab 自有 PowerShell 与 Bash 脚本的语法、参数、调用顺序、失败传播和本机安全执行路径。

**Architecture:** 对启动和训练脚本使用隔离项目及假执行器验证，避免干扰正在运行的训练；对只读预检、离线环境检查和前端构建执行真实命令。仅在复现失败后以 TDD 修复。

**Tech Stack:** PowerShell 7/Windows PowerShell、Bash、pytest、Vitest、uv。

**Spec:** 用户要求“检查所有脚本是否都能正常无错的运行”。

## Global Constraints

- 不停止或重复启动当前训练。
- 不安装、卸载或降级依赖。
- 不执行 `node_modules` 内第三方维护脚本。
- Linux 脚本在 Windows 上做 Bash 语法与隔离执行验证；真实 Linux GPU 执行不作虚假声明。

## Review Focus

- 脚本参数错误必须非零退出。
- 子命令失败必须向上传播。
- `-Resume` 必须只接受有效检查点。
- 路径含空格时参数不得拆分。
- 测试不得读写真实训练状态。

---

### Task 1: 语法和静态边界

**Files:**
- Test: 所有项目自有 `*.ps1`、`*.sh`

- [x] 使用 PowerShell AST 解析全部 PowerShell 脚本并确认无语法错误。
- [x] 使用可用 Bash 执行 `bash -n`；若本机无 Bash，明确记录平台验证缺口。
- [x] 检查脚本引用的项目路径和可执行文件存在。

### Task 2: 隔离行为验证

**Files:**
- Test: `tests/scripts/test_setup_scripts.py`
- Test: `tests/scripts/test_prepare_full_run.py`
- Test: `tests/scripts/test_windows_training_sequence.py`

- [x] 运行脚本专项测试，验证参数、调用顺序、恢复门禁和失败传播。
- [x] 运行 `setup.ps1 -Help` 及安全的离线检查路径。
- [x] 运行 `prepare_full_run.ps1 -DryRun`，不重建数据或占用训练 GPU。

### Task 3: 构建和全量回归

**Files:**
- Run: `scripts/build_console.ps1`
- Test: 全部 Python 与前端测试

- [x] 执行控制台测试、类型检查、构建、wheel 构建及发布验收。
- [x] 运行完整 pytest 回归。
- [x] 若失败，先建立失败测试，再做最小修复并重复本计划相关验证。

### Task 4: 运行状态核验

**Files:**
- Read: `checkpoints/pretrain_state/index.json`

- [x] 确认验证过程未终止训练，检查点更新步继续增长。
- [x] 汇总逐脚本结论及无法在 Windows 本机真实覆盖的 Linux 边界。
