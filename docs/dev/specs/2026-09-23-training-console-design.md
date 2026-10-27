<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v1/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# LLM-Lab 单机训练控制台设计规格

## 1. 文档状态

- 日期：2026-09-23
- 状态：待用户书面审阅
- 适用范围：LLM-Lab 单机、本地、单用户运行模式
- 设计类型：新增训练控制台子系统

## 2. 背景与结论

LLM-Lab 当前提供 CLI、训练核心、评估器、资源基准、生成引擎和兼容 OpenAI Chat Completions 的 FastAPI 服务，但不存在 Web 训练控制台。现有训练能力已经具备类型化配置、硬件资源计划、可恢复 checkpoint、运行产物、评估和低资源策略，适合在其上增加控制平面，而不应再实现第二套训练逻辑。

本设计新增基于 React、TypeScript 和 Vite 的单页控制台，以及基于 FastAPI 的本地控制平面。控制平面通过受约束的任务协议启动独立 Python worker，使用 SQLite 保存控制状态和事件索引，保留现有文件系统中的 runs、checkpoints、metrics 和数据 manifest 作为实验事实来源。控制台默认仅监听 `127.0.0.1`，不实现账户、多用户、远程调度或分布式训练。

## 3. 目标与成功标准

### 3.1 目标

1. 通过一个本地 Web 界面完成环境检查、数据准备、配置、Pretrain、SFT、DPO、暂停、恢复、终止、评估、基准、生成测试和推理服务管理。
2. 提供覆盖任务、训练指标、GPU、CPU、内存、磁盘、进程、日志和告警的全功能状态监控。
3. 复用现有 `llm_lab` 核心能力，保持 CLI 与 Web 的配置、训练、评估、生成和 checkpoint 语义一致。
4. 以最少常驻资源运行：无任务时不加载模型、不占用 GPU，仅保留轻量 FastAPI、SQLite 和浏览器页面。
5. 控制面重启、浏览器刷新或 WebSocket 断线后，能够恢复任务视图并判断 worker 的真实状态。
6. 所有危险操作必须有清晰影响说明、确认和可审计事件。

### 3.2 成功标准

- 新用户可在控制台中从环境检查走到一次 tiny 训练、评估和生成测试，无需手写命令。
- 训练任务可以在 optimizer 更新边界安全暂停并从新 checkpoint 恢复。
- 浏览器刷新或控制面重启不会丢失任务历史、事件游标和运行产物索引。
- WebSocket 重连后不重复或遗漏已持久化事件。
- CPU-only 环境能够运行控制台及测试；GPU 监控缺失时平稳降级。
- 空闲控制面的常驻资源显著低于一个训练进程，不常驻 PyTorch 模型。

## 4. 非目标

- 多用户、登录、角色权限、租户隔离和远程公网部署。
- 多机、多 GPU、集群队列和云训练编排。
- 在浏览器中编辑项目源码或任意执行 shell 命令。
- 在第一版中修改原始数据内容；仅允许导入、校验、预处理、索引和查看摘要。
- 取代现有 CLI、`runs/`、`checkpoints/` 或数据 manifest。
- 引入 Electron、Node 常驻后端、Redis、Celery、Ray、数据库服务器或重量级 UI 框架。

## 5. 已选方案与取舍

采用“React SPA + FastAPI 控制平面 + 独立 worker + SQLite 索引”的方案。

未选择纯服务端模板，因为复杂实时图表、可恢复交互和多视图状态会使前端逻辑难以维护；未选择桌面壳，因为本项目只需本机访问，Electron 会增加常驻内存和打包复杂度。独立 worker 使训练崩溃、CUDA OOM 和模型内存释放不影响控制平面。SQLite 足以满足单用户事务和恢复需要，同时避免外部数据库。

## 6. 总体架构

```text
Browser
  React + TypeScript + Vite
  Router / Query Cache / UI State / ECharts
             │ REST + WebSocket
             ▼
FastAPI Control Plane (127.0.0.1)
  Session Guard / Task API / Event Hub / Supervisor
  Artifact Index / Telemetry Sampler / Static UI
             │
      SQLite │ JSONL / control.json
             │
             ▼
Isolated Python Worker Process
  doctor / prepare / train / evaluate / benchmark / serve
             │
             ▼
Existing llm_lab Core
  config / runtime / data / training / evaluation / inference
             │
             ▼
runs/  checkpoints/  data/  structured artifacts
```

### 6.1 边界原则

- 控制平面只负责任务编排、状态、事件、监控和 Web API，不复制训练算法。
- worker 只接受类型化 `TaskSpec`，不接受任意命令字符串。
- SQLite 是控制状态和索引的事实来源；训练产物内容以原有文件为事实来源。
- GPU 重任务一次只允许一个；轻量只读操作能否并行由资源策略显式决定。
- 推理服务也是受监督任务，不嵌入控制平面进程。

## 7. 模块设计

### 7.1 后端模块

建议在 `llm_lab/console/` 下划分：

```text
llm_lab/console/
├── app.py              FastAPI 应用、生命周期和静态资源
├── api/                REST 与 WebSocket 路由
├── domain/             TaskSpec、状态、动作和事件模型
├── store/              SQLite schema、迁移和仓储
├── supervisor/         进程启动、回收、恢复和资源仲裁
├── workers/            各任务类型到现有核心的适配器
├── telemetry/          主机、GPU、进程和磁盘采样
├── artifacts/          runs/checkpoints/metrics 安全索引
└── security.py         会话令牌、Origin 和路径约束
```

每个 worker 适配器只负责把 `TaskSpec` 转为现有公开 Python 调用，并把核心事件映射为控制台事件。训练能力的修正必须发生在 `llm_lab.training`，不能只在控制台适配层打补丁。

### 7.2 前端模块

建议在 `console/` 下建立独立前端：

```text
console/
├── src/app/            路由、主题、QueryClient 和错误边界
├── src/features/       按任务、训练、数据、评估等领域拆分
├── src/components/     通用表格、图表、状态和确认组件
├── src/api/            生成类型、HTTP 客户端和 WebSocket 客户端
├── src/store/          仅保存临时 UI 状态
└── src/theme/          语义 token 与 ECharts 主题
```

服务端状态由 TanStack Query 管理；Zustand 只保存导航、筛选、布局和用户主题偏好，避免双重事实来源。

## 8. 功能与页面信息架构

采用已确认的“运维驾驶舱”布局：固定侧边导航、顶部全局状态栏、主内容区和可复用详情抽屉。首次使用提供嵌入式引导，但不会把高级用户限制在向导流程中。

### 8.1 页面

1. **总览**：环境健康、当前任务、GPU/CPU/内存/磁盘、最近运行、告警和快捷操作。
2. **任务中心**：任务队列、状态筛选、进度、耗时、预计完成时间、动作、事件时间线和日志。
3. **数据中心**：数据源、manifest、样本统计、坏样本、token 长度分布、预处理任务和兼容性结果。
4. **配置中心**：类型化表单、原始 YAML 只读预览、字段帮助、即时校验、配置差异和运行时解析结果。
5. **训练实验**：Pretrain/SFT/DPO 创建、依赖检查、实时曲线、样本生成、暂停、恢复和终止。
6. **Checkpoint**：索引、阶段、步数、指标、大小、兼容性、恢复入口和受确认保护的删除。
7. **评估中心**：阶段评估、数据与 checkpoint 选择、指标、生成样本和历史对比。
8. **模型试验场**：单轮/多轮提示、采样参数、流式生成、usage、延迟和停止原因。
9. **推理服务**：checkpoint、地址、端口、并发、启动/停止、健康、请求指标和复制调用示例。
10. **资源基准**：profile、步数、warmup、性能结果、资源峰值和历史对比。
11. **系统监控**：GPU、显存、温度、功耗、利用率、CPU、内存、磁盘和受管进程。
12. **事件与告警**：按严重级别、来源、任务和时间过滤，可定位到相关任务或产物。

### 8.2 控制台不提供的入口

- 任意 shell 输入框。
- 任意本地路径浏览器。
- 源码编辑器。
- 原始数据在线修改器。
- 绕过验证直接拼接 CLI 参数的高级模式。

## 9. 任务领域模型

### 9.1 任务类型

第一版严格支持：

- `doctor`
- `prepare`
- `train.pretrain`
- `train.sft`
- `train.dpo`
- `evaluate`
- `benchmark`
- `generate`
- `serve`

`TaskSpec` 使用带 discriminator 的 Pydantic 联合模型。公共字段包含 `type`、`display_name`、`created_by="local"`、`resource_class`、`config_ref` 和任务特有参数。路径字段在服务端解析为规范绝对路径，并验证位于允许的项目数据、运行或 checkpoint 根目录内。

### 9.2 状态机

```text
queued → preparing → running → pausing → paused → resuming → running
   │          │          │          │          │
   └──────────┴──────────┴──────────┴──────────┴→ canceling → canceled
                         │
                         ├→ completed
                         ├→ failed → retrying → queued
                         └→ interrupted → resuming / canceled
```

规则：

- 只有训练任务支持 `pause` 和 `resume`。
- `pause` 表示 worker 在下一次完整 optimizer 更新边界保存 checkpoint 并退出；UI 必须显示“正在安全暂停”，不能立即标记为 paused。
- `terminate` 先发送优雅终止请求，超时后才允许硬终止；硬终止前显示最近可恢复 checkpoint。
- `retry` 创建新的 attempt，保留原 attempt 的日志、退出码和错误。
- 每次状态转换由仓储层进行条件更新；非法转换返回冲突错误并记录安全事件。

### 9.3 资源仲裁

- `gpu_exclusive`：训练、评估、基准、GPU 生成和推理服务，默认同一时间一个。
- `cpu_heavy`：数据准备和 CPU 评估，默认同一时间一个，可配置为等待而不是抢占。
- `lightweight`：doctor、索引和只读检查，可与一个重任务并行。
- 控制台不自动停止推理服务为训练让路；创建任务时展示冲突并让用户显式停止相关任务。

## 10. Worker 控制协议

### 10.1 文件与进程约定

每个 attempt 拥有独立目录：

```text
runs/<run-id>/control/
├── task.json
├── control.json
├── events.jsonl
├── stdout.log
├── stderr.log
├── heartbeat.json
└── result.json
```

- `task.json` 在启动前原子写入，worker 只读。
- `control.json` 由控制平面以临时文件加原子替换写入，包含单调递增 revision 和期望动作。
- `events.jsonl` 由 worker 追加；每条事件含任务 ID、attempt、sequence、时间、类型、级别和 payload。
- `heartbeat.json` 周期原子刷新，包含 PID、阶段、最近 update step 和时间。
- `result.json` 只在正常受控退出或明确失败收尾时写入。

### 10.2 暂停与终止

Trainer 在 update 边界读取控制 revision。收到 pause 后先完成当前原子更新、保存完整 checkpoint、发出 `checkpoint.saved` 和 `task.paused`，然后以约定退出码退出。收到 terminate 时同样优先在安全边界保存；若用户选择硬终止，supervisor 结束进程树并把任务标为 `interrupted` 或 `canceled`，依据是否存在兼容 checkpoint 给出恢复能力。

### 10.3 恢复与对账

控制平面启动时对非终态任务执行：

1. 检查 PID 是否存在且启动时间/命令标识匹配，避免 PID 复用误判。
2. 检查 heartbeat 新鲜度、events 尾部、result 和 checkpoint。
3. 活跃且匹配的进程重新接管监控；进程缺失且存在暂停结果则标记 paused；其余标记 interrupted。
4. 重新扫描 runs 和 checkpoints，补充可恢复产物，但不伪造已完成状态。

## 11. 事件与遥测

### 11.1 事件分类

- 生命周期：`task.*`、`worker.*`、`checkpoint.*`
- 训练：`train.progress`、`train.metric`、`train.sample`
- 评估与基准：`evaluation.*`、`benchmark.*`
- 服务：`serve.health`、`serve.request_metric`
- 系统：`telemetry.host`、`telemetry.gpu`、`telemetry.process`
- 告警：`alert.raised`、`alert.resolved`

事件 envelope 版本化，payload 按类型校验。现有简单 `TrainingEvent{name,payload}` 在适配边界转换，不要求训练核心依赖 Web 协议。

### 11.2 采样与保存

- 运行中任务：主机和进程默认每 2 秒采样；无任务时每 10 秒采样。
- GPU 优先读取 NVML；不可用时显示明确的“监控不可用”，不影响任务。
- 高频样本仅保留内存环形窗口，并按 10 秒聚合写入 SQLite；关键训练指标和告警完整保存。
- 浏览器图表默认显示降采样序列，放大时间区间时按需读取细粒度产物。
- 遥测采集异常与训练任务隔离，只生成告警，不改变训练状态。

### 11.3 监控指标

- 任务：状态、阶段、epoch、batch、update、进度、耗时、ETA、恢复点和 attempt。
- 训练：loss、eval loss、learning rate、tokens/s、样本/s、padding ratio、梯度范数、OOM 次数。
- GPU：利用率、显存、温度、功耗；能力缺失时隐藏相应指标。
- 主机：CPU、进程 CPU、RAM、进程 RSS、磁盘容量、运行目录增长和 I/O。
- 服务：健康、并发、请求数、失败率、首 token 延迟、生成速度和总延迟。

ETA 仅在有足够稳定样本后展示，并标记为估算值；阶段切换和恢复后重新计算。

## 12. 数据持久化

SQLite 使用 WAL 模式、短事务和外键，数据库文件位于项目本地运行状态目录。首版核心表：

- `schema_migrations(version, applied_at)`
- `tasks(id, type, display_name, state, resource_class, spec_json, run_id, created_at, updated_at)`
- `task_attempts(id, task_id, attempt_no, pid, process_identity, started_at, ended_at, exit_code, result_json)`
- `task_actions(id, task_id, attempt_id, action, revision, requested_at, applied_at, outcome)`
- `events(id, task_id, attempt_id, sequence, event_type, level, occurred_at, payload_json)`
- `artifact_index(id, task_id, kind, canonical_path, fingerprint, metadata_json, observed_at)`
- `telemetry_rollups(id, scope, scope_id, bucket_start, metrics_json)`
- `alerts(id, task_id, code, severity, state, first_seen_at, last_seen_at, details_json)`
- `settings(key, value_json, updated_at)`

唯一约束保证同一 attempt 的 sequence 不重复。删除任务历史不自动删除训练产物；删除 checkpoint 或产物是独立、二次确认的操作。

## 13. API 设计

控制台 API 统一位于 `/api/console/v1`；现有 `/v1/chat/completions` 保持不变。

### 13.1 REST

- `GET /bootstrap`：版本、会话、能力、路径别名和初始摘要。
- `GET /health`：控制平面与数据库健康。
- `GET /system/capabilities`：CUDA、GPU、NVML、磁盘和可选功能。
- `GET /system/telemetry`：当前和历史聚合监控。
- `GET/POST /tasks`：查询和创建任务。
- `GET /tasks/{id}`：详情、当前 attempt、允许动作和恢复能力。
- `POST /tasks/{id}/actions`：提交 `pause|resume|terminate|retry|cancel`。
- `GET /tasks/{id}/events`：按 cursor 分页补拉。
- `GET /tasks/{id}/logs`：按 stream、offset 和 limit 读取。
- `GET /configs`、`POST /configs/validate`、`POST /configs/resolve`：配置列表、校验和运行时解析。
- `GET /data`、`GET /data/{id}`：数据和 manifest 只读索引。
- `GET /checkpoints`、`POST /checkpoints/{id}/validate`、`DELETE /checkpoints/{id}`。
- `GET /artifacts`、`GET /artifacts/{id}/content`：受限类型的产物读取。
- `GET/PUT /settings`：非敏感本地偏好。

创建、动作和删除接口支持 `Idempotency-Key`，避免浏览器重试产生重复任务或动作。错误响应含稳定 `code`、中文 `message`、可选 `field_errors` 和 `request_id`。

### 13.2 WebSocket

`/ws/console/v1/events?cursor=<event-id>` 提供增量事件。连接成功先返回 `hello`，声明协议版本和当前最大 cursor；客户端断线后使用最后确认 cursor 重连，并通过 REST 补拉缺口。慢客户端采用有界发送队列；溢出时发出 `resync_required`，由客户端重新同步，不能无限积压内存。

## 14. 前端状态与交互

- 页面首次加载调用 bootstrap，再建立 WebSocket。
- WebSocket 事件只使相关 Query 缓存增量更新或失效；完整对象仍可通过 REST 重取。
- 所有操作按钮依据服务端返回的 `allowed_actions` 渲染，前端不自行推断最终权限。
- 创建训练任务分为基本设置、依赖检查、资源解析和最终确认；高级字段放入抽屉。
- 配置表单展示“用户值、profile 默认、硬件自动值、最终值”及来源。
- 暂停、终止、删除明确显示会发生什么；硬终止必须二次确认。
- 日志采用虚拟列表和增量读取，不把完整日志载入浏览器内存。
- 页面级错误边界不会使全局任务控制失效；断线时显示离线横幅并禁用变更操作。

## 15. 视觉与可访问性

采用已确认的 C 方案：自适应双主题。

- 默认跟随操作系统，允许手动选择深色或明亮，并持久化偏好。
- 深色主题优化训练监控、日志和长时间运行；明亮主题优化配置、数据检查和教学阅读。
- 使用语义设计 token，不在业务组件硬编码颜色。
- 正常、运行、暂停、警告、失败等状态同时使用颜色、图标和文字。
- ECharts 的系列颜色在两种主题中保持同一指标语义，并满足可辨识对比度。
- 支持键盘导航、明显焦点、表单标签、ARIA live 状态和降低动画偏好。
- 桌面端为主要目标；窄屏保留核心任务控制和监控，复杂表格允许横向滚动，不承诺完整移动端重排。

## 16. 本地安全模型

即使只监听本机，也防御恶意网页访问本地服务：

- 默认绑定 `127.0.0.1`，不提供控制台的外网监听快捷开关。
- 启动时生成高熵临时 session token，通过启动 URL 传给浏览器，之后使用安全会话 cookie 或受保护 header。
- 校验 `Origin` 和 `Host`；状态变更请求必须同时通过会话校验。
- CORS 不使用通配符。
- 所有路径先规范化，再验证位于允许根目录；拒绝符号链接逃逸和路径穿越。
- 不接收任意 Python 模块、shell 命令或环境变量覆盖。
- API 不返回密钥、完整环境变量、系统任意文件或未经清理的异常堆栈。
- 删除 checkpoint、终止任务等动作写入审计事件。

该模型只面向可信本机单用户，不宣称能够安全暴露到局域网或公网。

## 17. 错误处理与告警

- 配置/数据不合法：在创建任务前阻止，并把字段路径和修复建议返回 UI。
- worker 启动失败：任务进入 failed，记录命令适配器、退出码和清理结果，但不暴露敏感环境。
- CUDA OOM：沿用训练核心的降级与恢复策略，UI 展示重试次数和最终资源计划。
- 控制面崩溃：重启后对账，无法证明完成的任务标为 interrupted。
- SQLite 忙：短暂指数退避；持续失败时控制台进入只读降级并告警。
- 磁盘不足：达到预警阈值时告警；低于安全阈值时禁止新重任务，正在训练的保存行为优先。
- 事件文件尾部半行：忽略未完成尾行并等待追加，不破坏已解析事件。
- WebSocket 中断：UI 保留最后状态、显示断线、禁止变更，恢复后按 cursor 补齐。
- 遥测/NVML 失败：只降低监控能力，不停止训练。

告警分 info、warning、critical；相同告警按 code 和 scope 去重，并支持自动恢复状态。

## 18. 性能与资源预算

- 控制面不得导入或加载模型权重；训练相关重依赖只在 worker 内加载。
- 前端静态资源生产构建后由 FastAPI 提供，不需要生产环境 Node 进程。
- SQLite 写入批量化，高频遥测聚合后持久化。
- 日志和事件使用游标分页；图表点数有上限并使用降采样。
- 进程退出后确认回收子进程和文件句柄，使 GPU 显存可释放。
- 默认只允许一个 GPU 重任务，避免为了并行导致 OOM 和吞吐下降。

首版资源目标为：无活跃任务时控制面不占 GPU，浏览器关闭后后端仍可监督任务；控制面和 SQLite 的内存开销保持轻量级，不设与具体 Python/FastAPI 版本绑定的硬编码 MB 门槛，使用基准测试记录回归。

## 19. 构建、启动与部署

- 开发模式：Vite 开发服务器代理 `/api/console/v1` 和 WebSocket 到 FastAPI。
- 生产模式：前端构建到 Python 包静态目录，由 FastAPI 同源提供。
- 新 CLI：`LLM-Lab console`，默认自动选择可用本地端口、生成会话 URL，并可选择是否自动打开浏览器。
- 关闭控制面时不默认终止训练 worker；若仍有任务，明确提示并允许仅关闭 UI 或先安全停止任务。
- Windows 为主要验证环境，同时避免使用仅限 POSIX 的进程控制语义。
- Python 侧优先复用现有 FastAPI/Pydantic/标准库 SQLite；前端新增 React、TypeScript、Vite、React Router、TanStack Query、Zustand 和 ECharts。

安装任何新依赖属于独立的实施动作，必须在实施计划获批后再次取得用户确认。

## 20. 测试策略

### 20.1 后端单元测试

- 所有合法和非法状态转换。
- TaskSpec 判别、字段校验、路径穿越和符号链接逃逸。
- SQLite 迁移、幂等键、事件 sequence、并发条件更新。
- 资源仲裁、动作 revision、PID 身份校验和进程树回收。
- 事件半行、重复事件和 cursor 补拉。

### 20.2 Worker 与恢复集成测试

- doctor、prepare、evaluate、benchmark、generate 和 serve 的最小任务。
- tiny CPU 训练的创建、进度、checkpoint、完成。
- pause 在更新边界保存并退出，resume 从该 checkpoint 继续。
- 优雅终止、硬终止和可恢复性标记。
- 控制平面重启时的活跃进程接管、paused 识别和 orphan/interrupted 判定。
- 磁盘不足、损坏 checkpoint、worker 崩溃、OOM 和遥测故障。

### 20.3 API 与安全测试

- REST 成功、验证错误、冲突和幂等重放。
- WebSocket 初始同步、断线重连、事件补拉和慢客户端 resync。
- 无 token、错误 Origin、错误 Host、CORS、路径越界和非法任务类型。
- 现有 `/v1/chat/completions` 回归测试保持通过。

### 20.4 前端测试

- 路由、主题、错误边界和断线状态。
- 配置表单校验与最终解析结果。
- 创建任务、暂停、恢复、终止、重试和删除确认关键流程。
- 事件驱动缓存更新、日志增量加载和图表降采样。
- 键盘操作、焦点、标签和状态非纯颜色表达。

### 20.5 端到端验收

使用 tiny CPU 流程执行：

```text
console start → doctor → prepare → pretrain
→ pause → control-plane restart → resume
→ evaluate → generate → serve → stop
```

GPU 专项测试在可用硬件上验证显存、温度、OOM 降级和独占仲裁，但不作为 CPU CI 的必要条件。

## 21. 实施分解

本子系统规模较大，应按四个连续计划实施，每个阶段都保持可运行：

1. **控制平面基础**：领域模型、SQLite、任务状态机、supervisor、事件协议、安全和基础 API。
2. **前端骨架与核心任务**：驾驶舱、任务中心、配置/数据中心、主题、实时连接和 doctor/prepare。
3. **完整生命周期集成**：三阶段训练、暂停/恢复/终止、checkpoint、评估、基准、试验场和推理服务。
4. **全量监控与交付加固**：主机/GPU/进程监控、告警、恢复对账、可访问性、打包、文档和端到端验收。

实施必须采用 TDD；每个阶段先写失败测试，再完成最小实现，并在阶段结束运行现有完整测试集。

## 22. 验收标准

1. 十二个页面或功能域均可从导航访问，关键空状态、加载、失败和断线状态完整。
2. 所有列出的任务类型都通过类型化协议运行，不存在任意命令执行入口。
3. Pretrain、SFT、DPO 均支持创建、监控、安全暂停、checkpoint 恢复、优雅终止和失败重试。
4. 任务、训练、GPU、主机、进程、磁盘、服务、日志和告警监控均实现；不可用指标明确降级。
5. 控制面重启和浏览器重连后，任务状态、历史和事件保持一致。
6. 本地安全测试全部通过，控制台默认仅能由带有效会话的本机浏览器控制。
7. 前端生产构建由 FastAPI 提供，运行时不依赖 Node 常驻进程。
8. CPU tiny 端到端流程通过；所有现有 Python 测试继续通过。
9. 未运行任务时不加载模型或占用 GPU；任务退出后受管进程和 GPU 资源被回收。
10. README、架构文档、操作指南、故障恢复和依赖安装说明与实现一致。

## 23. 明确决策汇总

- 使用 React + TypeScript + Vite，不使用服务端模板或 Electron。
- 使用 FastAPI 控制平面和独立 Python worker，不在 Web 进程内训练。
- 使用 SQLite 和现有文件产物，不引入数据库服务。
- 使用 REST 管理资源、WebSocket 推送事件，断线以 cursor 补拉。
- 一次只运行一个 GPU 重任务，不做隐式抢占。
- 暂停定义为下一 optimizer 更新边界保存 checkpoint 后退出。
- 采用运维驾驶舱布局和自适应深浅双主题。
- 第一版覆盖完整训练生命周期和全功能监控，但不做多用户、远程集群、源码编辑和数据内容修改。
