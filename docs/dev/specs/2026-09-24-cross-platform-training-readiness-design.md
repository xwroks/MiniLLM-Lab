<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v2/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# LLM-Lab 跨平台正式训练就绪设计

日期：2026-09-24  
状态：待规格确认  
范围：Windows、Linux 单机单用户、单卡优先的正式训练前准备

## 1. 目标

在不自动启动长时间训练、不修改显卡驱动、不覆盖用户配置与 checkpoint 的前提下，为 LLM-Lab 建立 Windows 与 Linux 一致的安装、诊断、数据准备和训练就绪流程。

完成后，用户应能通过一个平台原生入口完成环境引导，并通过一个共享的 Python 就绪内核获得可机器读取、可操作、退出码可靠的结论。只有数据、配置、硬件和阶段依赖都满足要求时，正式训练入口才应报告就绪。

## 2. 用户与约束

- 用户：单机本地单用户，无远程控制面需求。
- 平台：Windows 10/11；主流 x86_64 Linux，优先覆盖 Ubuntu/Debian、Fedora/RHEL、Arch。
- 资源策略：单 NVIDIA GPU 优先；CPU 仅用于流程验证，不应误报为正式长训练推荐环境。
- Python：使用 uv 管理的 Python 3.12，避免依赖系统 Python 状态；已有兼容环境可复用。
- CUDA：PyTorch 使用项目声明的 cu128 wheel；无需安装完整 CUDA Toolkit，但要求兼容的 NVIDIA 驱动。
- 安全：不自动安装或升级 NVIDIA 驱动，不执行破坏性清理，不覆盖 `user_config.yaml`、数据或 checkpoint。
- 网络：在线模式可安装依赖和下载数据；离线模式只允许使用已存在的 uv 缓存、本地 wheel 和数据。
- 可重复性：所有脚本必须幂等，重复执行不得损坏已完成状态。

## 3. 选定方案

采用“平台原生引导脚本 + 共享 Python 就绪内核”。

- `setup.ps1` 与 `setup.sh` 只负责定位或安装 uv、准备 Python 3.12、同步项目依赖，然后调用公共 CLI。
- 环境诊断、数据完整性、磁盘容量、配置兼容、checkpoint 阶段依赖和训练就绪判定全部放在 `llm_lab` 可打包模块中。
- Windows 与 Linux 脚本只保留平台差异，不复制业务规则。

不采用两套完整脚本实现，因为其长期行为容易漂移；不采用纯 Python 安装器，因为初始机器可能尚无可用 Python。

## 4. 总体流程

```text
setup.ps1 / setup.sh
  -> 获取或定位 uv
  -> 安装/选择 Python 3.12
  -> uv sync（可选 monitoring extra）
  -> LLM-Lab doctor
  -> 可选 LLM-Lab prepare
  -> LLM-Lab ready --stage pretrain

prepare_full_run.ps1 / prepare_full_run.sh
  -> doctor
  -> prepare（按开关决定联网或离线）
  -> 数据 manifest 校验
  -> CUDA 最小基准（有 CUDA 时）
  -> pretrain 就绪检查
  -> 输出文本和 JSON 报告
```

该流程止于“允许开始训练”，不会自动提交 Pretrain、SFT 或 DPO 长任务。

## 5. 共享诊断模块

新增 `llm_lab/readiness/` 包，职责如下：

- `models.py`：定义检查状态、严重级别、单项结果和总报告。
- `checks.py`：实现无副作用的环境与文件检查。
- `doctor.py`：生成人类可读环境画像，替代根目录脚本中的核心逻辑。
- `ready.py`：按训练阶段聚合硬阻塞项与警告项。
- `render.py`：输出纯文本或 JSON；文本必须兼容非 UTF-8 Windows 终端。

根目录 `check_env.py` 保留为兼容包装器，只调用包内公开函数。`LLM-Lab doctor` 不再导入仓库根目录模块，从 wheel 安装后也必须可运行。

### 5.1 检查项

公共检查至少覆盖：

- Python 版本与实现；
- 核心依赖可导入及关键版本；
- PyTorch 是否为预期构建；
- CUDA 可用性、GPU 名称、显存、计算能力、BF16；
- NVIDIA 驱动是否达到 cu128 运行要求；
- 项目目录、配置和输出目录写权限；
- 训练盘剩余空间；
- tokenizer 文件完整性与词表大小；
- 三阶段数据文件、元数据和可读取性；
- 配置指纹与数据 manifest 的序列长度兼容性；
- SFT 对 `pretrain_best.pth` 的依赖；
- DPO 对 `sft_best.pth` 的依赖；
- checkpoint 基本可读取性；
- 训练控制台状态目录和默认服务端口可用性。

### 5.2 判定等级

- `pass`：已满足。
- `warn`：可以运行，但性能、监控或可靠性受限。
- `fail`：目标阶段禁止启动。
- `skip`：当前环境不适用。

总报告只要包含一个 `fail` 就返回非零退出码。CPU 模式在通用 doctor 中为警告；在默认的“正式 GPU 训练”就绪检查中为失败，用户显式指定 `--allow-cpu` 后才降级为警告。

## 6. CLI 设计

### 6.1 Doctor

```text
LLM-Lab doctor [--format text|json] [--output PATH]
```

用于描述当前环境，不要求数据或上游 checkpoint 已存在。成功完成诊断本身返回 0；只有诊断器无法运行或核心安装损坏时返回非零。

### 6.2 Ready

```text
LLM-Lab ready --stage pretrain|sft|dpo
              [--config PATH]
              [--format text|json]
              [--output PATH]
              [--allow-cpu]
              [--min-free-disk-gb N]
```

默认磁盘阈值按阶段和数据档位估算，并允许显式提高但不允许降低到不安全值。该命令只检查，不下载、不修改。

### 6.3 Prepare

保留现有 `LLM-Lab prepare`，补充完成后的结构化完整性校验。在线下载失败必须保留已完成文件并提供可重试错误；离线模式不得发起网络请求。

## 7. Windows 一键配置

`setup.ps1` 调整为薄引导层，支持：

```text
./setup.ps1
./setup.ps1 -WithData
./setup.ps1 -WithMonitoring
./setup.ps1 -Offline
./setup.ps1 -AllowCpu
./setup.ps1 -PythonVersion 3.12
```

行为：

1. 设置稳定 UTF-8 输出环境，但不依赖终端能够显示 emoji。
2. 优先复用可用 uv；缺失时使用 uv 官方安装入口。
3. 通过 `uv python install` 管理 Python，避免静默修改系统 Python。
4. 使用锁文件同步依赖；监控 extra 只有显式指定才安装。
5. 调用公共 `doctor`、可选 `prepare` 和 `ready`。
6. 任一步骤失败立即返回非零退出码并打印下一条可执行修复命令。

保留 `-SkipPythonInstall` 兼容参数一个发布周期，并映射为“只检测、不安装”。

## 8. Linux 一键配置

新增 `setup.sh`，要求 Bash 4+，支持与 Windows 等价的：

```text
./setup.sh
./setup.sh --with-data
./setup.sh --with-monitoring
./setup.sh --offline
./setup.sh --allow-cpu
./setup.sh --python-version 3.12
```

脚本只依赖 POSIX 常见工具与 Bash。它检测 `curl` 或 `wget`，缺失时按已识别发行版给出包管理器命令；不默认使用 sudo 自动修改系统。Linux 上检查 NVIDIA 驱动、`nvidia-smi`、文件描述符限制和可写权限，但不安装内核驱动或 CUDA Toolkit。

未知发行版仍可通过现有 uv 和 Python 执行完整流程。

## 9. 正式训练准备脚本

新增：

- `scripts/prepare_full_run.ps1`
- `scripts/prepare_full_run.sh`

两者调用相同 CLI，支持 `DryRun`、`Offline`、`WithMonitoring`、`AllowCpu`、配置路径和报告路径。默认行为会准备数据，因此属于明确的联网和磁盘写入操作；`DryRun` 只检查当前状态。

脚本成功的严格定义：

- doctor 无核心安装错误；
- 数据准备完成且 manifest 校验通过；
- CUDA 环境通过最小基准，或用户显式允许 CPU；
- `ready --stage pretrain` 返回 0；
- 文本与 JSON 报告均已写入 `runs/readiness/`。

## 10. 配置与依赖策略

- `pyproject.toml` 继续使用 cu128 PyTorch 索引，Windows/Linux 共享锁文件。
- 运行时监控继续作为 `monitoring` optional extra。
- Python 推荐版本固定为 3.12；项目声明明确的已支持上限，避免未来 Python 主版本未经验证时被自动采用。
- setup 使用冻结锁文件，不在部署过程中隐式升级依赖。
- 不把机器特定绝对路径写入配置或报告；报告中的路径需规范化并允许用户隐藏主目录。

## 11. 错误处理与恢复

- 所有脚本使用严格退出码，错误不得被成功摘要覆盖。
- 下载与数据预处理沿用可重试、已存在文件复用行为。
- 报告写入采用临时文件加原子替换，避免中断留下半份 JSON。
- 空间不足时在下载或 memmap 创建前失败。
- checkpoint 不匹配只报告并阻止对应阶段，不删除或改写文件。
- 没有 NVIDIA GPU 时明确区分“教学 CPU 可运行”和“正式 GPU 训练未就绪”。

## 12. 测试设计

按测试驱动开发实施，每项行为先建立失败测试。

### 12.1 Python 测试

- wheel 环境中 `LLM-Lab doctor` 不依赖仓库根目录文件；
- GBK/ASCII 输出不会因 Unicode 字符失败；
- doctor 和 ready JSON schema 稳定；
- 缺数据、损坏 meta、序列长度不匹配、磁盘不足分别产生准确失败项；
- Pretrain、SFT、DPO 阶段依赖判定正确；
- CPU 降级、无 NVML、无 `nvidia-smi` 行为正确；
- 离线准备不调用网络；
- Windows 与 POSIX 路径均可处理。

### 12.2 脚本测试

- PowerShell 与 Bash 的帮助、参数映射和错误退出码；
- dry-run 不安装依赖、不下载数据；
- 重复执行不会覆盖用户文件；
- ShellCheck 可用时检查 Bash；PowerShell 解析器检查 PowerShell；
- 用假的 uv/Python 命令验证脚本编排，不在测试中真实安装系统软件。

### 12.3 验收

- Windows 本机运行 doctor、dry-run、CUDA 最小基准和 Pretrain 就绪检查；
- Linux 通过 CI 或容器执行 CPU 模式安装、doctor、离线失败路径和 tiny 数据流程；
- 构建 wheel，在项目目录外安装并运行 doctor/ready；
- Python 全量测试、前端测试、类型检查与控制台生产构建全部通过。

## 13. 文档交付

更新以下文档：

- `README.md`：Windows/Linux 快速部署入口；
- `docs/guide.md`：从部署到三阶段训练的唯一推荐路径；
- `docs/faq.md`：驱动、CUDA、代理、离线、权限与磁盘故障；
- `docs/training-console.md`：控制台 doctor/prepare 与 CLI ready 的关系；
- 新增 `docs/deployment.md`：完整平台矩阵、参数和恢复步骤。

## 14. 实施任务顺序

1. 打包内 doctor 与安全输出。
2. 结构化 readiness 模型和基础检查。
3. 阶段数据/checkpoint/磁盘检查与 `ready` CLI。
4. Windows setup 重构。
5. Linux setup 新增。
6. 正式训练准备脚本。
7. 跨平台测试和 wheel 外部安装验收。
8. 文档、最终全量验证和本机就绪报告。

每一项完成独立的红—绿—重构周期；上一项测试通过后才进入下一项。

## 15. 非目标

- 自动开始正式训练；
- 自动安装、升级或降级 NVIDIA 驱动；
- 多机、多卡、容器编排或云部署；
- 自动修改 BIOS、电源、系统安全策略；
- 自动删除 uv 缓存、数据、运行记录或 checkpoint；
- 为 macOS 提供 GPU 正式训练支持。

## 16. 完成标准

只有同时满足以下条件才可宣告完成：

- Windows/Linux 一键入口与共享就绪内核实现；
- `LLM-Lab doctor` 可从 wheel 独立运行；
- `LLM-Lab ready --stage pretrain` 能可靠阻止当前缺数据状态；
- 数据就绪后能通过真实 GPU Pretrain 前置检查；
- Windows 本机验证和 Linux 自动化验证均有新鲜证据；
- 全量 Python、前端、构建与 wheel 验证无失败；
- 文档与实际命令一致。
