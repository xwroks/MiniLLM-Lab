# Changelog

本项目遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

版本规则：vX.Y.Z — X=架构与内核版本，Y=模块级代码变化，Z=功能级修改与BUG修复。

---

## [未发布] - 2026-10-23

### 修复

按 P0（正确性/死锁）→ P1（可靠性/引用）→ P2（工程质量/教学资产/教学增强）
路线完成一轮深度代码审查后的系统性修复，
每一批是独立 commit，可单独回滚（基线：`ee78735`）。

**P0-1 数据正确性与可复现性（`d0e4400`）**

- `pipeline/data/prepare.py`：train/val 改为按样本 sha256 的确定性划分，
  写入 `{stage}_val_indices.bin`；SFT/DPO 截断后全 -100 的样本在准备阶段拦截
  （训练侧同口径）；预训练 pad 按位置判定、BOS/EOS 缺失显式报错、空文本跳过
- `llm_lab/data/datasets.py`：新增 `split="train"/"val"`（旧格式数据显式报错，
  要求重新 prepare）
- 训练 `seed` 纳入 checkpoint 语义指纹；DataLoader 加固定 generator；
  `_evaluate` 固定用 val split；新增 `tests/test_data_split.py`

**P0-2 两个对比实验重做（`bcb5454`，均已实机复跑验证）**

- 实验 01：从「纯随机数据（结论不可信）」改为结构化复制任务
  `[SPLIT, k1..kL, SPLIT, k1..kL]`（诱导头简化版）；等参数量自动解方程对齐；
  共享正弦位置编码 + 因果掩码；3 次重复取中位数 ± 标准差；
  新增复制成功率指标。修复 SEQ_LEN 算错 / `tor.cat` 漏 `dim=1` /
  attn_mask 未注册 buffer / cos 切片错误。实测：无注意力 loss 3.30 贴理论下限
  ln31≈3.43，有注意力 2.34；复制成功率 5.5% vs 80.8%
- 实验 03：MoE 改真 top-2 路由（两专家分别计算按 softmax 权重累加）+
  8 专家负载直方图；蒸馏改真实闭环：教师(hidden 128, 30ep)冻结后，
  两个同预算学生(hidden 32, 6ep)对照仅硬标签 vs 0.5·KL(T=1.0)+0.5·CE，
  语料含 3 个「按真实概率抽签的槽位」——教师的校准分布就是硬标签里
  没有的暗知识。附温度对照表（T 过高会拉平确定性判断）
  修正 Mixtral 表述：总参数约 47B，每 token 激活约 13B，效果接近 Llama 2 70B

**P0-3 控制台死锁修复（`b4705a2`）**

- 租约加 TTL(90s) + 调度循环续约 + Reconciler 启动回收：worker 崩溃不再
  永久占用 GPU/CPU 资源类；DB 迁移 3（`resource_leases` 加 `expires_at`）
- 取消看门狗：CANCELING/PAUSING 超过宽限期（默认 30s）强杀进程树，
  新增 `(CANCELING, FORCE_TERMINATE)` 状态机逃生门
- 调度循环 `tick()` 异常兜底（单次异常不再杀死循环导致全部任务卡死）；
  fixtures/artifacts/checkpoints 的同步阻塞端点改为线程池执行，
  不再阻塞事件循环；新增 9 个专项测试

**P1a 训练可靠性（`16d3db3`）**

- checkpoint 兼容指纹拆 semantic/runtime 两层：换设备/精度/profile 恢复训练
  只提示不报错；`data_fingerprint` 覆盖 val 索引文件
- chunk loss 按有效目标 token 加权（padding 稀疏切片不再稀释梯度比例）
- fp16 GradScaler 跳步时不再推进 scheduler 与 update_step
- 分桶 batch 尾部 padding 裁剪（loss 语义不变）；恢复点按墙钟节流
- 环境修复：`.venv` 内 uv trampoline 入口脚本指向旧项目路径，
  `uv sync --reinstall` 重建（此前导致部分测试导入另一份陈旧代码）

**P1b 引用与口径（`91c3c68`）**

- 实验 02：KV Cache 对比改 temperature=0 贪心并断言两条路径输出逐 token 一致；
  计时改中位数；教程引用 labs/03 → labs/13
- 推理 API（OpenAI 兼容端点）改 `extra="ignore"`：真实客户端携带
  `frequency_penalty` 等未支持参数时忽略而非 422（console 任务 API 保持严格）

**P1c 教程链路（`e90f249`）**

- labs/17(FFNN LM) 教学位置修复：「下一步」链改为 11 → 17 → 12
- 代码注释/文档中的 labs 引用漂移修正（`labs/03_attention` → `labs/13_attention` 等）；
  `docs/guide.md` 完整路线表补上 Lab 17

**P2-1 工程质量小批（`b721309`）**

- 任务 API 契约收口：缺 `action` 键 / 未知动作名 / 空白 `Idempotency-Key`
  由语义错误的 404/500 统一改为 422；新增 `tests/console/test_task_api_contract.py`
- `{stage}_best.pth` 改 tmp+replace 原子写（它是 sft/dpo 的强制上游依赖，
  崩溃留下半写文件会毒死下游 load_state_dict）
- `LengthBucketBatchSampler.__len__` 与真实分桶产出对齐（旧整除估算在
  桶边界虚报 → total_updates 偏移 → LR warmup/衰减曲线失真）
- 资源与异常路径：worker 启动失败收日志句柄；kill_tree 等待超时也收流；
  kill 与 terminate 语义区分（POSIX SIGKILL / Windows TerminateProcess）；
  benchmark 的 tracemalloc 异常路径必 stop；evaluator 的 metrics.txt
  与 metrics.json 同口径原子写
- 性能：artifacts 指纹按 (路径, size, mtime_ns) 类级缓存（不再每次
  GET 重算上百 MB checkpoint 的 sha256）；文本预览改 seek+read；
  `_crop_to_content` 单掩码归约；scheduler 状态收尾+队列派发合并为
  一次全表遍历，tick 连续失败按「首错 + 每 100 次」记日志
- `config/schema.py` 显式设置的 micro_batch_size / gradient_accumulation_steps
  校验为正整数；state_machine 删除零调用的 `advance()`、澄清内部转移表定位

**P2-2 教学资产小批（`4733e5e`）**

- docs/ai-tutorial.md：三处指向不存在 labs 文件的动手命令修正
  （01/02/03 → labs/15/11/13）；architecture.py 阅读指引类名改
  LLMConfig / LLMForCausalLM；档位参数量修正为 ≈4.5M/26M/80M；
  「四大优化」详解第 4 项改推理 KV Cache（梯度累积补为第 5 项）；
  梯度检查点开销统一为 15~25%；实验 01 描述改重做后口径
- docs/guide.md：quickstart「训练 100 步」改 200 步；项目结构树 labs
  旧文件名修正并补 experiments/03、core/output.py
- docs/faq.md：「📞 还有其他问题」小节标题与正文归位
- 实验 01：等参数量解方程修正（层内无 LayerNorm，常数项应为 h），
  实测参数量差距 0.4% → 0.2%；删除与内联公式冲突的死代码 `__ffn_width`；
  实机重跑验证结论不变
- 实验 03：自检文案对齐实际（[BOS,7 槽位,EOS] 长 9、查询位 1..7、
  74% 上限 = (4 + 0.3 + 0.4 + 0.5)/7）；删除未用的 `import statistics`
- labs/17：修复训练样本冲突（同一上下文同时映射两个目标时确定性模型
  的 argmax 必然出错且与自检矛盾），改为四个可区分上下文，并埋
  「概率建模/软标签在哪出场」的伏笔呼应实验 03
- core/hardware.py：改用 `torch.amp.GradScaler("cuda")`，消除
  PyTorch ≥2.4 每次训练打印的 FutureWarning

**P2-3 教学增强批（`5824807`）**

- doctor / check_env 接入逐阶段显存预算表：guide.md 承诺的
  「每阶段 micro_batch / 预估显存 / 安全状态」表终于有调用入口
  （仅 text 模式打印，生成失败降级为提示、不影响体检退出码）
- experiments/01-03 纳入运行级冒烟测试（`tests/test_experiments_smoke.py`）：
  `LLM_LAB_SMOKE=1` 快速档缩减重复数/轮数/样本，冒烟输出首行明示
  「数字不可作为教学结论」；实验 03 的 train/val 切分由硬编码 160/40
  改为按 80/20 比例（顺带修复冒烟档除零崩溃）

**收尾清理（`d24c7cb`、`b6648f3`）**

- 控制台输出分层（`core/output.py`）：终端直连保持系统编码 + `errors="replace"`
  （交互行为不变），管道/重定向统一 UTF-8。此前管道继承 ANSI 代码页，
  中文必然乱码；测试命令也不再需要预先设置 `PYTHONIOENCODING=utf-8`
- 实验 02 补上 `configure_console_output()`（01/03 早有调用，02 漏了）：
  这是它管道输出乱码、并在 `bench_attention` 处因 GBK 无法编码 `²`
  直接崩溃的根因；实机验证管道原始字节已是合法 UTF-8 且全流程跑通
- `validate_stage_data` 补 4 个专项测试（此前零覆盖）：自洽数据 pass、
  seq_len 不符、数据文件字节数不符、tokenizer 指纹漂移均 fail 且
  remediation 指向重新 prepare
- labs/17 新增「动手试一试」：把冲突样本加回训练数据，亲眼验证
  argmax 对同一上下文必然二选一失败，顺势引出概率分布与实验 03 软标签
- 清理陈旧构建产物 `build/`（setuptools bdist/lib 副本，未被 git 跟踪）
- 旧格式数据不提供迁移脚本：缺 `split` 字段的清单会显式报错并指引
  重新 prepare（旧划分与新 val 索引不可互证，迁移无安全语义）

**全量复查修复（`8ff3397`、`9453871`）**

- `pipeline/data/prepare.py`：紧凑写入后把 memmap 裁到 `write_idx` 行。
  此前文件按扫描行数预分配，只要跳过一条无效样本（空白文本/空对话/
  labels 全 -100），prepare 收尾的精确字节数校验就必然失败
- `llm_lab/data/datasets.py`：验证集为空（0 字节索引文件）不再让
  `np.memmap` 崩溃——train 用全量照常可训练，val 给出友好错误
- `llm_lab/data/manifest.py`：清单为 JSON 数组等非对象时按「损坏」报
  ValueError，不再漏出 AttributeError
- `llm_lab/console/supervisor/scheduler.py`：删除重复定义的 `tick()`；
  RETRYING→QUEUED 后按新状态派发（不再白耗一 tick）；`_collect_active`
  按任务隔离异常，坏任务不再拖停整个调度 tick
- `llm_lab/console/api/tasks.py`：`force_terminate` 缺 confirmation 由
  409 改 422（请求体非法，与 checkpoint 删除的确认语义一致）
- `llm_lab/training/trainer.py`：fp16 跳步路径也轮询控制信号，
  梯度持续溢出时暂停/取消不再只能等看门狗强杀
- `llm_lab/console/artifacts/indexer.py`：指纹缓存改按路径 LRU，
  持续增长的事件/日志文件不再把缓存涨满后整表清空
- 语义指纹按阶段隔离（`semantic_fingerprint(stage)`）：改 dpo 配置不再
  让 sft 的 checkpoint 恢复被误判为「另一个实验」
- 清理 7 处未使用 import；labs/09、labs/15 与 `check_env.py` 统一接入
  `configure_console_output()`（管道 UTF-8）

**脚本体系切换为纯批处理（本批）**

- 删除全部 10 个 PowerShell 脚本，提供等价的 `.bat`：`setup.bat`、
  `scripts/build_console.bat`、`scripts/prepare_full_run.bat`、
  `scripts/windows/_common.bat` 与 `01`–`06` 编号脚本
- 参数与行为对齐原 PowerShell 版本：`-WithData` / `-WithMonitoring` /
  `-Offline` / `-AllowCpu` / `-SkipPythonInstall` / `-PythonVersion`；
  `-Profile` / `-Resume` / `-Config` / `-OutputDir`；
  `-Checkpoint` / `-Port` / `-MaxConcurrency`；`-DryRun` / `-ReportDir`
- 批处理实现要点：解析参数前先冻结 `%~dp0`（`shift` 会移动 `%0`）；
  恢复点索引由 venv Python 读取并校验为纯文件名；时间戳改用
  `datetime.isoformat()`（`%DATE%` 在中文区域会带星期）；构建清理仅允许
  删除白名单内的两个生成目录
- 行为差异：Windows 下缺少 uv 时不再自动安装，改为提示官方安装地址
  （让批处理不依赖其他 shell）；Linux `setup.sh` 保持不变
- 文档（README、guide、first-run-guide、deployment、training-console、
  scripts/windows/README）中的命令同步改为 `.bat`

**文档一致性刷新（本批）**

- 命令与平台说明：Windows 统一为 `.bat`，补充单横线参数、`cmd`/PowerShell
  均可运行、uv 需预装的说明（README、deployment、faq、first-run-guide、
  scripts/windows/README）
- 数量口径：实验数修正为 17 个（数学 4 + 神经网络 5 + NLP 4 +
  Transformer 4）；测试规模更新为 230+ 用例（README、guide）
- `*_best.pth` 语义更正为「阶段终点权重」，不再宣称「loss 最低的
  checkpoint」（README、guide、ai-tutorial）
- 续训说明更正：教学入口与统一 CLI 共用恢复点，不再从 best 重开
  （ai-tutorial）；FAQ 9 改为正确的上游阶段检查步骤
- quickstart 步数修正为 200（README）
- 更正「训练会自动下载数据」的旧说法：数据必须显式 `prepare`（ai-tutorial）
- 复评报告加 2026-10-23 基线注记（234 passed, 1 skipped）；
  历史规划文档在 `docs/dev/README.md` 增加「.ps1 已替换为 .bat」现状注记

**教程同步重构（本批）**

- `docs/ai-tutorial.md`
  - 新增「教程地图」：章节 ↔ 实验/源码 ↔ 运行命令，标注实验 01–03 与
    `LLM_LAB_SMOKE=1` 冒烟口径
  - 第 4 章补 `labs/14_transformer.py`；第 5 章补 `labs/10_ngram.py` /
    `labs/17_ffnn_lm.py` 的衔接，并新增数据准备说明（哈希划分 val、
    跳过无效样本、`-100` 遮罩、字节数校验）与阶段终点 checkpoint 语义
  - 第 6 章对话模板改为真实 `<|im_start|>` 格式；第 7 章补 `reference_mode`，
    工程版路径改为 `strategies.py` / `reference_cache.py`
  - 第 8 章 API 口径更正：未支持的可选字段被忽略，结构错误才返回 422
  - 第 9 章补实验测量口径（贪心一致性断言 / 中位数计时 / 单变量）与冒烟说明
  - 第 10 章新增「进阶实验：MoE 与模型蒸馏」、分层指纹与训练可靠性细节
  - 附录索引扩为 17 个 lab + 3 个对比实验 + 脚本/测试/源码完整清单；
    数据下载答案改为 `LLM-Lab prepare`
- `docs/tutorial/*.html`
  - 安装章节改为 `.bat`（uv 前置、无需执行策略、预算表预期输出）
  - 修正 `LLM-Lab train --stage X` → `train X`、`evaluate` 补阶段参数
  - 附录补脚本/测试行
- `docs/guide.md`、`docs/faq.md`：API 未知字段口径同步
- `experiments/03_moe_distillation.py`：自检文案明确「FFN 总参数」是稠密的 ~8 倍

**教程扩展：五卷 30 课对齐（本批）**

- `docs/ai-tutorial.md`
  - 新增「五卷 30 课路线对照」：把公开课程大纲的 30 课逐条映射到本教程章节与实验，
    并注明结构参考来源（正文/例子/代码均为本项目重写，可离线运行）
  - 新增「基础卷（可选先修）」7 节：向量与相似度、矩阵与线性变换、梯度与优化器、
    概率/Softmax/交叉熵、神经元与反向传播、训练循环、N-gram→词向量→FFNN→RNN/LSTM；
    每节按「问题 → 最小方案 → 不足 → 迭代 → 跑起来 → 思考题」组织
  - 第 3 章补「多头注意力」动手环节（形状拆分/拼接、参数量对比）
  - 第 4 章补「编码器/解码器/LLM」延伸、「残差连接与 LayerNorm」动手、
    Transformer 全景 Mermaid 图
  - 第 7 章补 DPO 与 RLHF 的关系
  - 第 9 章补「稀疏注意力与 FlashAttention」：O(n²) 显存账单、滑窗、KV Cache 构成
  - 第 10 章补「从 N-gram 到 Transformer 串讲」与「前沿方向速览」
  - 附录补 Transformer 全景图与《Attention Is All You Need》阅读指南
- 新增 5 个可运行实验（每个都有自检与下一步）：
  `labs/18_softmax.py`、`labs/19_multihead_attention.py`、
  `labs/20_residual_layernorm.py`、`labs/21_sparse_attention.py`、
  `labs/22_optimizers.py`
- `docs/guide.md` / `README.md` / `docs/tutorial/appendix.html`：
  实验数更新为 22，学习路径插入新实验（按主题顺序）
- `tests/test_tutorial_scripts.py`：纳入 5 个新实验的 GBK 冒烟
- 验证：教程内 30 条 python 命令引用全部存在；全量 239 passed, 1 skipped

**教程可学性增强：讲清楚 + 跑得动（本批）**

- 基础卷从 7 节扩为 10 节，正文约 1 万字符（此前约 2.9k）：
  向量、向量运算、矩阵/线性变换、梯度/优化器、熵/交叉熵、Softmax/采样、
  神经元/激活、损失/反向传播、训练循环、N-gram→RNN/LSTM；
  每节含手算示例、图表、运行命令、自检与折叠答案小测
- 新增 `docs/exercises.md`：主教程 11 章练习与参考答案、22 个 lab 的
  「改一改」任务与预期现象、5 个综合项目题
- 新增静态 Transformer 全景 SVG（`docs/diagrams/transformer-overview.svg`）
  与可交互 Softmax 温度演示（`docs/tutorial/demos/softmax.html`，
  滑块实时更新概率与交叉熵）
- 新增 `tests/test_docs_consistency.py`（6 项）：教程命令存在、lab 全部纳入冒烟、
  Markdown 链接有效、无旧口径、代码块闭合、新资源存在
- README / guide / HTML 附录补充练习与演示入口
- 全量：245 passed, 1 skipped

**视觉增强：SVG + 动画（本批）**

- 新增 7 张纯 SVG + CSS 动画（`docs/diagrams/`）：
  `vector-similarity`（向量夹角）、`gradient-descent`（梯度下山）、
  `attention-weights`（注意力分配）、`multihead-split`（多头拆分/拼接）、
  `residual-layernorm`（残差直通与归一化）、`kv-cache`（缓存逐格追加）、
  `moe-routing`（top-2 路由）
- 动画均带 `prefers-reduced-motion` 降级；无 JavaScript、无外部依赖
- 新增视觉图集页 `docs/tutorial/visuals.html`，并在 HTML 教程侧边栏与
  附录挂入口
- 动画图嵌入 Markdown 对应章节（基础 1/4、第 3/4/8/10 章）与 HTML 章节
  （第 2/4/14/15/21/23 章）
- `tests/test_docs_consistency.py` 增加 4 项：图片引用存在、SVG 可解析且
  含动画与降级、图集/演示存在、HTML 图片引用有效
- 浏览器实测：图集 8 张图全部加载，向量 SVG 内 6 个动画在运行
- 全量：249 passed, 1 skipped

**交互演示：注意力 / 多头 / 残差（本批）**

- 新增 `docs/tutorial/demos/attention.html`：9×9 注意力热力图，
  点击任意词切换 Query、可开关因果掩码观察「偷看未来」
- 新增 `docs/tutorial/demos/multihead.html`：三个头的并排缩略图 + 大头热力图，
  点击切换头/Query，展示局部语法、指代、语义三种分工
- 新增 `docs/tutorial/demos/residual.html`：层数滑块 + 残差/LayerNorm 开关，
  实时计算首层梯度范数（对数图）并给出「健康/消失」判断
- 三张演示嵌入视觉图集与对应章节（Markdown 第 3/4 章、HTML 第 14/15 章）
- 浏览器实测：注意力 81 格且掩码切换生效；多头 3 头/243 缩略格可切换；
  残差开关把首层梯度从 4.12e-11 拉回 1.000
- `tests/test_docs_consistency.py` 增至 11 项：演示文件存在、图集引用、
  挂载点与脚本存在
- 全量：250 passed, 1 skipped

**HTML 教程同步 + 分词/梯度演示（本批）**

- 新增 `docs/tutorial/00-basics.html`：10 节基础卷 HTML 版（手算示例、代码块、
  折叠答案小测），侧边栏新增「基础卷 · 先修」B1–B10 入口
- HTML 各章补「跑起来（对应实验）」：22 个 lab + quickstart + 三阶段训练命令，
  HTML 教程现在覆盖全部实验；附录补基础卷与视觉图集行
- 新增 `diagrams/tokenizer-split.svg` 动画与 `demos/tokenizer.html`
  实时分词演示（子词拆分/中文切分/字符数与 token 数对比）
- 新增 `demos/gradient.html`：学习率滑块、单步/自动、震荡与发散可视化
- 视觉图集扩展到 8 张动画 + 6 个交互演示；Markdown 第 1/4 章与
  HTML 第 4/16 章补入口
- `tests/test_docs_consistency.py` 增至 14 项：新增 HTML 覆盖全部 lab、
  基础卷 10 节完整性、HTML 链接有效性
- 浏览器实测：基础卷 11 个 section/10 个代码块；分词 unhappy→un+happy、
  strawberry→straw+berry；梯度 lr=1.2 会持续震荡/发散
- 全量：253 passed, 1 skipped

**全图表 SVG 动画（本批）**

- Markdown 教程的 11 个 Mermaid 与 5 处 ASCII 图示全部替换为动画 SVG；
  新增 learning-map、matrix-transform、neuron-flow、backprop-flow、
  training-loop、model-evolution、pretrain-pipeline、dpo-flow、
  generation-loop、training-stages、sliding-window、pipeline-overview
  共 12 张；Transformer 全景图也补上流动/呼吸动画
- 当前 `docs/diagrams/` 下 21 张图全部为 SVG 动画，且都带
  `prefers-reduced-motion` 降级
- HTML 教程 49 张内联 SVG 通过 `diagram-anim.css` 统一加动画层：
  入场淡入、箭头流动、节点呼吸；同样尊重减少动态效果
- 视觉图集补全 21 张动画索引
- 测试新增：禁止 Mermaid 残留、所有 diagram 可解析且含动画与降级、
  HTML 页面引入动画层、图集覆盖全部图
- 浏览器实测：HTML 图表 `animationName=diagramIn`、箭头 `diagramFlow`；
  矩阵变换 1 个 SMIL 动画、滑动窗口 21 个格子 21 个动画
- 全量：255 passed, 1 skipped

**视觉规范统一（本批）**

- 21 张 SVG 统一美术规范：字体统一；标题 20px、副标题 13px、
  标签 13px、小字 10–11px；背景/主色对齐教程 token（`#FAF8F5`、
  `#4F46E5`、`#E2DED7`）；圆角 ≤12；
  线宽只保留 1.5 / 1.75 / 2 / 2.5 四档；箭头统一 10×8；
  全部启用 `shape-rendering="geometricPrecision"`
- 修复遮挡与越界：
  - 向量相似度图例与坐标轴重叠 → 图例移到右上角
  - DPO 公式超出 margin 框且箭头穿字 → 加宽框体、公式简化、箭头上移
  - 神经元权重标签压在连线上 → 权重并入输入节点
  - 预训练流水线 “BOS + tokens + EOS” 超出盒子 → 改为 “BOS/EOS 定长”
  - 训练循环光点穿过方框 → 改为沿外圈运动
  - 生成循环光点穿过文字 → 移除光点，保留箭头流动
  - 滑动窗口 “Key” 标签越出画布 → 扩高画布并下移
  - KV Cache 动画低谷过淡 → 提高最低可见度到 40%
- HTML 49 张内联 SVG：`diagram-anim.css` 统一线宽映射
  （1→1.5、1.5→1.75、3/4→2.5）、圆角端点、`paint-order`、
  几何精度与字体继承；内联图配色在源码中直接改到教程 token
  （浅色卡片底、深色文字、统一强调色）
- 新增测试：SVG 线宽/圆角/字体/几何精度规范、HTML 动画层线宽规则
- 全量：256 passed, 1 skipped

**交互演示浅色化（本批）**

- 6 个演示（Softmax / 注意力 / 多头 / 残差 / 分词 / 梯度）从深色实验台
  统一改为与教程正文一致的浅色主题：`#FAF8F5` 背景、`#FFFFFF` 卡片、
  `#4F46E5` 强调色、`#E2DED7` 边框、同一套中文/等宽字体
- 新增共享 `docs/tutorial/demos/demo.css`，移除 6 份重复的内联 `<style>`；
  后续改主题只改一处
- JS 里硬编码的深色图表同步换色：残差/梯度 SVG 背景、网格、坐标轴、
  曲线、参考线、标记点全部改为浅色系；热力图改用 `rgba(79,70,229,α)`
- 修复两个旧样式缺陷：Softmax/注意力进度条的 `.fill`/`.bar-fill` 是
  `inline`，宽高不生效（条看不见）→ 改为 `display:block`；残差页缺
  `.status` 布局 → 补齐
- 新增测试：共享主题 token、6 个演示必须引用 `demo.css`、禁止残留
  深色背景；浏览器实测 6 页均为 `rgb(250,248,245)` 背景、
  `rgb(255,255,255)` 卡片，控制台 0 error
- 全量：257 passed, 1 skipped

**HTML 样式清理（本批）**

- 修复 01–06、appendix、faq 共 8 个章节页里重复的 `<style>` 开标签
  （第二个 `<style>` 被当成 CSS 文本，虽未导致整页失效，但会产生
  无效规则并干扰后续样式解析）
- 新增测试：教程 HTML 不允许出现连续两个 `<style>` 开标签
- 全量：258 passed, 1 skipped

**内联图与图容器浅色化补全（本批）**

- 图 1-1 仍显深色的根因不在 SVG 本身，而是章节页 `.figure` 容器用了
  `rgba(26,31,46,0.92)` 深色背景、图注用了浅色文字
- 10 个教程页的 `.figure` 统一改为白色卡片（`#FFFFFF` + `--border` +
  轻阴影），图注改为 `--text-muted`，图号改为 `--accent`
- 6 个章节页共 49 张内联 SVG 全部直接改色，不再依赖 CSS 属性选择器：
  - 深色底 `#1e3a5f/#312e81/#164e63/#14532d/#7f1d1d`
    → `#EEF2FF/#ECFEFF/#F0FDF4/#FEF2F2`
  - 浅色字 `#a8b5c8/#93c5fd/#22d3ee/#c7d2fe/#4ade80/#e2e8f0/...`
    → `#5A6172/#1D4ED8/#0E7490/#4338CA/#15803D/#1A1F2E/...`
  - 浅紫/浅青线条同步加深，保持浅底上的可读性
- 新增测试：内联 SVG 的 text fill 亮度必须 < 0.6、rect fill 亮度必须
  > 0.55；所有教程页禁止深色 `.figure` 背景和图注浅色
- Chrome 无头截图复核图 1-1 与图 14-1：白色图容器、浅色卡片、
  深色文字，动画结束后对比度正常
- 全量：259 passed, 1 skipped

**坐标图线条与端点细化（本批）**

- 图 2-2 这类坐标图统一改为细线：坐标轴/数据线 1.5 → 0.75，
  端点圆 r=5 → r=2.5，箭头 10×7 → 6×4
- 同步处理同类坐标图：图 4-1（曲线 1.25、点 r=3/3.5）、
  图 7-1 / 图 10-1（坐标轴 0.75、曲线 1.25）、
  图 12-1（轴线 0.75、点 r=2.5）
- 外部 `vector-similarity.svg`：轴 0.75、向量 1.25、端点圆 16→8 / 12→6；
  `gradient-descent.svg`：轴 0.75、曲线/箭头 1.25、轨迹点 r=2、球 r=5
- 交互演示的梯度/残差坐标图同步：轴线 0.75、曲线 1.25、标记 r=4.5/3
- 顺带把图 2-2 的「体型」标签右移，避免与 x 轴箭头重叠
- 新增测试：图 2-2/图 12-1 必须使用 0.75 线宽和 r=2.5 端点；
  外部向量/梯度图必须使用细线与缩小后的圆
- 全量：260 passed, 1 skipped

**教程结构：基础卷下沉为选读补给（本批）**

- 基础卷不是习题集，而是 10 节选读补课；此前侧栏把它当作主线第一组，
  且默认 iframe 仍从第 0 章开始，导航与学习路径不一致
- HTML 侧栏：移除 B1–B10 十条顶层链接，在「补给与附录（选读）」中只保留
  一个「基础卷：10 节补课」入口；主线从第 0 章开始
- `00-basics.html`：标题改为「基础卷 · 选读补课」，首屏加 10 节目录、
  明确「不是习题集、不是主线必经、可按需补」
- 在第 2–5、6、8、10、11 章开头加「卡住了？」回链，分别指向
  B1/B2、B3、B4、B5/B6、B7、B8、B9、B10
- Markdown 主教程：把基础卷整段从第 0 章前移到第 10 章后、进阶路径前；
  教程地图删除「基础卷」首行，改为文末选读提示
- 新增测试：侧栏只能有一个基础卷入口且位于第 25 章之后；基础卷页面
  必须有 10 节目录、明确的选读文案；Markdown 基础卷必须位于第 0 章之后
- 全量：261 passed, 1 skipped

**章节练习与折叠答案（本批）**

- 26 个主线 HTML 章节（00–25，含 12B）每章末尾新增「练习」区块，
  2 道与本章直接相关的题，答案放在 `<details>参考答案</details>` 中
- 新增 `docs/tutorial/exercises.html` 章节练习索引：按入门/数学、
  神经网络、NLP、Transformer、训练、工程分组，卡片直达各章练习锚点
- 侧栏「补给与附录（选读）」新增「练习与答案（按章节）」入口，
  并保留基础卷入口；基础卷 10 个小测继续内嵌
- Markdown 主教程 0–10 章末尾同步加入「练习 + 折叠答案」，
  与 `docs/exercises.md` 共用同一组题；`exercises.md` 说明改为
  「集中复习版」
- 新增测试：每个主线章节必须有练习区块和答案折叠；索引页必须链接
  全部 27 个练习锚点；Markdown 至少有 11 组章节练习
- 全量：262 passed, 1 skipped

**脚本平台审计：PowerShell 依赖清理（本批）**

- 项目自有脚本现状：Windows 全部为原生 `.bat`（`setup.bat`、
  `scripts/**/*.bat`），Linux/macOS 为 `.sh`，核心为 Python CLI；
  项目中不再有可执行的 `.ps1`
- `.bat` 中没有任何 `powershell.exe` / `pwsh` 调用，也没有 PowerShell
  模块依赖；Windows 侧可以完全不使用 PowerShell
- 用户文档中的 `powershell` 代码块统一改为通用终端标注；HTML 章节的
  「PowerShell」语言标签改为「终端」，环境搭建说明改为 cmd
- `setup.bat` 的 uv 缺失提示删除 PowerShell 历史描述；
  `scripts/windows/README.md`、`docs/first-run-guide.md` 同步改为 cmd
- README / deployment 增加平台脚本矩阵并写明：BAT 仅 Windows 可用，
  无法作为 Linux/macOS 的唯一脚本方案；因此不是「全 BAT」，但
  Windows 侧不依赖 PowerShell
- `docs/dev/README.md` 明确历史规划里的 PowerShell 命令只是决策记录，
  不要照跑；历史 CHANGELOG 条目保留旧脚本名
- 新增测试：禁止项目自有 `.ps1`；禁止 `.bat` 调用 PowerShell；用户文档
  不再使用 PowerShell 代码块/HTML 标签
- 全量：264 passed, 1 skipped

**教程/文档一致性审计（本批）**

- 修复 5 个内联 SVG 的 XML 问题：4 处 `"ns=` 改为 `" xmlns=...`，
  1 处 SVG 文本中的 `&nbsp;` 改为数字实体，保证 49 张内联图可解析
- 新增测试：所有内联 SVG 必须 well-formed，页面 id 不得重复
- `docs/exercises.md` 增加章节编号警告和 Markdown→HTML 映射表：
  Markdown 第 0–10 章不等同于 HTML 00–25 章；HTML 练习统一走
  `docs/tutorial/exercises.html`
- README/guide 的目录树补齐 `docs/tutorial/`、`docs/exercises.md`，
  修正 labs 数量描述；对比实验/脚本说明改为跨平台口径
- 修复 `docs/ai-tutorial.html` 跳转页的深色背景，统一为浅色 token
- 教程基线更新为 **264 passed, 1 skipped**（2026-10-24）

**教程 v2 启动（本批）**

- 新建 `docs/v2/`：单一内容源 + 生成器，解决 v1 HTML/Markdown 双轨维护
- `content/` 无损迁移 28 个章节源（00–25、12B、基础卷），
  front matter 记录 id/order/number/section/title/labs/experiments
- `build.py` 生成 `site/` 分章 HTML、首页、练习索引和 `book.md`；
  统一侧栏、章节前后导航、浅色主题、图表动画、练习折叠答案
- `site/` 保留 v1 内容与图表；基础卷链接、演练 demo 路径已改写到 v2；
  v1 保持独立，README 增加 v2 预览入口
- 新增测试：源元数据唯一/有序、labs/experiments 路径存在、生成页面
  链接/锚点/图片、练习索引覆盖、两次构建结果一致、已提交 site 与源同步
- 迁移策略：正文先无损承接 v1 HTML 片段，后续批次逐章规范化为
  Markdown；v2 通过审核后再切换默认入口
- 全量：268 passed, 1 skipped

**v2 章节标题体系（本批）**

- 28 个章节源新增 `subtitle`，`title` 改为 2–12 字符的短主标题；
  去掉主标题中的 `——`、长问句和解释性从句
- 章节页改为「Kicker + 主标题（H1）+ 副标题」三层；侧栏只显示
  `编号 + 主标题`；首页/练习索引使用短标题，卡片补充副标题
- 整书 Markdown 目录和章节标题同步使用短标题，副标题作为引言
- 增加校验：主标题 ≤12 字符、不含 `——`/`？`；副标题 ≤28 字符；
  每章必须同时有 title/subtitle
- 重新生成 `docs/v2/site`，桌面端侧栏不再被长句撑成多行
- 全量：268 passed, 1 skipped

**v2 内容定稿试点与学习体验（本批）**

- 28 章补齐 `level / duration / prereq` 元数据；章节页显示难度、
  预计时间和前置章节
- 02 向量、14 注意力、18 预训练 3 个试点章增加 3 条学习目标、
  可运行命令，并把练习扩到 3 题
- 新增章节元信息栏和目标卡片；侧栏仍保持短标题
- 新增 `search.html` + `search.json`：支持按标题、副标题、章节名
  和正文关键词搜索
- 新增阅读进度：localStorage 记录已访问章节，侧栏显示 ✓
- 生成器测试覆盖搜索索引、已提交 site 与源同步；全量 268 passed
- 下一批：把 3 个试点章正文规范化为 Markdown，再推广到 28 章，
  之后增加评估、LoRA、RAG、Agent、安全 5 个实战章

**v2 实战扩展与默认切换（本批）**

- 新增 8 个实战章节：26 评估与基准、27 LoRA、28 RAG、29 Agent、
  30 安全与对齐、31 量化、32 长上下文、33 Capstone 领域助手
- 新增 8 个可运行 lab（23–30），覆盖指标、LoRA、检索、工具调用、
  护栏、量化、长上下文和 Capstone；全部纳入 GBK 冒烟测试
- v2 生成器加入 Markdown 渲染（`format: markdown`）；新章节正文
  使用 Markdown，原有章节继续无损保留 HTML 片段
- 新增章节全部带学习目标、前置章节、预计时间、可运行命令和 3 题练习
- 默认入口切换到 v2：`docs/ai-tutorial.html` 跳转到
  `tutorial/v2/site/index.html`；v1 保留为归档/对照
- 搜索、练习索引、整书 Markdown 和首页卡片自动包含新增章节
- 全量：276 passed, 1 skipped

**v2 内容质量深化（本批）**

- 新增 `docs/v2/QUALITY.md`：章节合同、技术准确性、教学性、
  练习、可访问性和验收门槛
- 02 向量、14 注意力、18 预训练完成 HTML→Markdown 规范化
  （复杂图表/代码/练习块保留为受控 HTML 片段）
- 试点章 + 26–33 实战章通过质量门槛：Markdown、3 条目标、
  可运行命令、3 题练习、正文不小于 700 字符
- 新增 `tests/test_v2_quality.py`，防止试点/实战章退回低质量状态
- 全量：277 passed, 1 skipped

**v2 原有章节批量 Markdown 化（本批）**

- 其余 25 个原有章节从 HTML 片段批量迁移为 Markdown；
  当前 36 个章节全部使用 Markdown 正文，复杂图表/代码/练习保留受控 HTML
- 为原有章节补齐 3 条通用学习目标和从正文提取的可运行命令；
  原有章节练习仍为 2 题，下一批再扩到 3–4 题
- 修复所有 demo 链接在 content / book / site 三种输出中的相对路径
- 全量：277 passed, 1 skipped

**v2 实战 lab 输出断言（本批）**

- 新增 `tests/test_v2_labs.py`，对 23–30 的 8 个实战 lab 运行并检查
  关键输出：指标、LoRA 参数、RAG 命中、Agent trace、护栏动作、
  量化误差、滑窗成本、Capstone 命中率
- 不再只验证“能启动”，开始验证“输出符合预期”
- 全量：285 passed, 1 skipped

**v2 内容收尾（本批）**

- 24 个原有章节补齐具体学习目标、可运行命令、第 3 题练习，
  并统一加入「常见错误 / 自检」小节
- 新增 5 张 SVG 图：RAG 流程、Agent 循环、安全三层防线、
  量化流程、Capstone 闭环
- 质量门禁扩展到全部 35 个非基础卷章节
- v1 侧栏标注为归档版，并提供 v2 切换入口
- 全量：285 passed, 1 skipped

**品牌字样清理（本批）**

- 模型配置类和因果语言模型类改为 `LLMConfig` / `LLMForCausalLM`，
  同步更新所有 imports、测试、quickstart、CLI、服务、实验、教程和生成物
- `labs/01_vector.py` 的对比文案改为“本项目教学模型”
- 数据源不再硬编码外部数据集 ID：`prepare` 默认读取 `data/raw/`，
  或使用 `LLM_LAB_DATASET_ID` 指定兼容数据集
- FAQ、首次运行、README、ai-tutorial 的数据准备说明同步更新
- 删除旧 `build/` 派生产物；新增 `test_no_legacy_brand_references`
  扫描 Git 跟踪文件，当前 tracked 引用为 0
- 全量：286 passed, 1 skipped

**数据工作流增强（本批）**

- `LLM-Lab prepare --stages pretrain,sft`：只预处理并校验选中的阶段，
  未选中的阶段不再要求文件存在
- `setup.bat -Stages` / `setup.sh --stages` 同步支持阶段选择
- 新增 `llm_lab/data/convert.py` 与 `scripts/convert_dataset.py`：
  把 JSONL / JSON / Parquet 转换成预训练、SFT、DPO 三种项目格式，
  支持字段映射、限流、shuffle、去重、dry-run、严格模式和统计报告
- 新增 `docs/data-guide.md`：数据来源、三种 JSONL 格式、转换示例、
  `--stages` 用法、质量清单和数据卡模板
- README、FAQ、首次运行指南和 guide 补充数据入口
- 新增 `tests/test_data_stages.py`、`tests/test_convert_dataset.py`
  和文档可执行性检查
- 全量：303 passed, 1 skipped

**章节标题格式（本批）**

- v2 章节页头改为「章节数 · 分类」，去掉 `CHAPTER` 前缀
- v1 归档教程同步去掉 27 处 `CHAPTER` 前缀，改为数字开头
- 新增回归测试，检查 v1/v2 都不得再出现 `CHAPTER`，且 v2 标签
  严格等于「编号 · 分类」
- 全量：305 passed, 1 skipped

**章节命名对齐 V1（本批）**

- v2 采用 V1 的完整命名方式，17 个章节标题改为更具描述性的名称，
  例如「5 分钟跑通全流程」「向量与相似度」「词向量 Embedding」
  「预训练 Pretrain」「偏好对齐 DPO」「长上下文与位置外推」
- 侧栏、正文 H1、搜索索引和整书 Markdown 保持同源，自动同步
- 主标题长度上限由 12 调整为 16，文档规范同步更新
- 重新生成 `docs/v2/site/` 与 `docs/v2/book.md`
- 全量：305 passed, 1 skipped

**章节内容补强：26 评估与基准（本批，P0 样板）**

- 正文净字数 690 → 3,460，补齐评估闭环：冻结评估集与四类样本、
  混淆矩阵、成本敏感的阈值选择、生成任务四种评法、benchmark 三局限
- 新增 `docs/v2/assets/eval-threshold.svg`：阈值放宽时
  precision / recall 的反向关系
- 新增「代码精读」：混淆矩阵、分母为 0 的兜底、阈值扫描为什么放在评估侧
- 新增本章专属「常见错误」「自检」「总结」，不再复用通用模板
- 练习改为 2 道概念题 + 1 道跑实验看输出，答案解释「为什么」
- `labs/23_evaluation.py`：加入混淆矩阵打印、成本敏感阈值选择、
  多分类 accuracy 与 macro-F1 对比（51 → 119 行）
- 预计时长 30 → 35 分钟
- 重新生成 `docs/v2/site/` 与 `docs/v2/book.md`
- 全量：305 passed, 1 skipped

**章节内容补强：27 LoRA 与高效微调（本批，P0）**

- 正文净字数 782 → 2,886，补齐全量 SFT 的显存账与低秩假设的适用边界
- 讲清 `alpha/r` 缩放陷阱、target_modules 的选择顺序，
  以及 QLoRA「换显存不换速度」的定位
- 新增「代码精读」：B 零初始化、窄颈结构、scale 在 forward 中相乘的影响
- 新增本章专属「常见错误」「自检」「总结」，不再复用通用模板
- 练习改为 2 概念 + 1 跑实验，覆盖 rank 与 alpha 的联动
- 预计时长 30 → 35 分钟

**章节内容补强：28 RAG 与向量检索（本批，P0）**

- 正文净字数 613 → 2,508，补齐索引、召回、重排、生成四段流程
- 新增失败诊断表：命中、排序、生成、拒答各查哪一层，
  并给出「候选里没有正确文档时 rerank 也救不回来」的分界线
- 新增「代码精读」：中文 bigram 分词、重排时过滤单字、阈值如何校准
- `labs/25_rag.py`：8 篇带标题文档、字符 bigram 索引、召回 + 重排、
  引用输出与阈值拒答（51 → 127 行）
- 新增本章专属「常见错误」「自检」「总结」

**章节内容补强：29 Agent 与工具调用（本批，P0）**

- 正文净字数 642 → 2,560，补齐受控循环、工具 schema、执行层权限与失败处理
- 新增失败类型表：参数错误、超时、权限拒绝、空结果、重复调用
  各自应作为观察返回还是立即停止
- 新增「代码精读」：工具+参数签名去重、权限检查必须在 handler 之前、
  `max_steps` 作为最终兜底
- `labs/26_tool_agent.py`：加入 `max_steps`、重复调用检测、
  `PermissionDenied`、模拟超时与重试、订单轮询案例（83 → 203 行）
- 新增本章专属「常见错误」「自检」「总结」

**章节内容补强：30 安全与对齐（本批，P0）**

- 正文净字数 679 → 2,609，区分提示注入、越权和数据泄露，补间接注入
- 讲清对齐与安全的边界：对齐管「愿不愿意」，安全管「能不能」
- 新增红队四指标：攻击拦截率、误报率、漏放率、分层归属
- `labs/27_guardrails.py`：输入护栏、工具白名单与路径前缀、
  输出脱敏与系统提示词泄露拦截（80 → 133 行）
- 新增「代码精读」：三层顺序、先工具名后参数、前缀白名单
- 新增本章专属「常见错误」「自检」「总结」

**章节内容补强：31 量化与高效推理（本批，P0）**

- 正文净字数 626 → 2,857，补对称/非对称量化、舍入与截断两类误差
- 用离群值例子讲清「scale 被撑大、正常值被挤到格子边缘」
- 新增粒度权衡：per-tensor / per-channel / group-wise 与 scale 存储开销
- 补校准集流程、KV Cache 显存公式、W4A16 / W8A8 / KV 量化定位
- `labs/28_quantization.py`：三种粒度 + 4bit + 离群通道 + 分组扫描，
  修正 group 存储按组数而非元素数计算（59 → 103 行）
- 预计时长 30 → 35 分钟，新增本章专属「常见错误」「自检」「总结」

**章节内容补强：32 长上下文与位置外推（本批，P0）**

- 正文净字数 633 → 3,139，把「调大窗口」拆成位置、成本、信息密度三道关
- 讲清绝对位置编码与 RoPE 的外推差异，以及 PI / NTK / YaRN /
  继续预训练四种手段的代价
- 新增 long-context.svg 与 KV Cache 增长表：128K 时 KV 约为权重 5 倍
- 新增 lost-in-the-middle 的针尖测试设计（多位置、多针、拒答样本）
- `labs/29_long_context.py`：注意力对数、KV 显存、RoPE 距离衰减、
  位置偏置命中实验（55 → 98 行）
- 预计时长 30 → 35 分钟，新增本章专属「常见错误」「自检」「总结」

**章节内容补强：33 领域助手实战（本批，P0）**

- 正文净字数 528 → 2,863，把 Capstone 定义为「链路 + trace + 分层验收」
- 新增四类验收集（可答/不可答/需工具/攻击敏感）与分层指标表
- 新增失败归因表：先看 trace，再定位检索、生成、工具或安全层
- `labs/30_capstone.py`：输入护栏 → 工具路由 → 检索 + 阈值 →
  输出脱敏 → 分层评估，7 条样本覆盖可答、工具、敏感、拒答、注入
  （79 → 242 行）
- 新增「代码精读」与本章专属「常见错误」「自检」「总结」

**章节内容补强：18-21 / 24 训练与部署批（本批，P1）**

- ch18 预训练：新增「loss 不降时按这个顺序查」六步排查清单，
  并补齐本章专属常见错误与自检
- ch19 SFT：新增 chat template 章节（特殊 token、只算 assistant、
  EOS、训练推理一致），拆开原本重复的两道练习
- ch20 DPO：补参考模型与 β 的松紧权衡、四个监控指标，
  练习第三题改为长度偏差问题
- ch21 推理与部署：新增「一次请求返回什么」，
  讲清 finish_reason 的 stop/length、usage 计费与 temperature=0 的边界
- ch24 四代语言模型串讲：常见错误/自检改为本章专属，
  练习第三题由重复题改为 MoE 与 KV Cache 的复杂度辨析
- ch2 / ch3 / ch14：常见错误/自检改为本章专属，修正错题与答案
- 重新生成 `docs/v2/site/` 与 `docs/v2/book.md`

**章节内容补强：24 章去模板化（本批，P2）**

- `00 01 04–13 15–17 22 23 25` 共 19 章的「常见错误」「自检」
  改为本章专属内容，不再共用同一套三句话模板
- 修正 19 处重复练习：多数章的第 3 题只是重复第 1 题，
  现改为本章的延伸问题（NaN 排查、batch 平均与学习率、
  no_grad、困惑度、门控与梯度裁剪、FFN 参数占比、
  token 数差异、编码器-解码器、吞吐、蒸馏温度、选型维度等）
- `ch0 ch1 ch12b ch20 ch24 ch25` 补上「总结」，全 34 章结构统一
- `ch28` 的「常见失败」改名为「常见错误」，与其它章一致
- 全章正文净字数最低 1,680，无跨章重复题目
- 重新生成 `docs/v2/site/` 与 `docs/v2/book.md`

**质量门槛升级（本批，P3）**

- `tests/test_v2_quality.py`：正文门槛 700 → 1,200，改为统计**净字符**
  （先去掉围栏代码块、SVG、行内代码和 HTML 标签），代码多的章节不再虚高
- 新增结构检查：每章必须有「常见错误 ≥ 3 条」「自检 ≥ 3 条」「总结非空」
- 新增练习检查：题目数与答案数一致、章内不重复、跨章不重复
- 新增反模板检查：出现「只记结论 / 跑通实验 / 忽略验证集」等模板句即失败
- 新增文档一致性测试，防止 `QUALITY.md` 的门槛数字与实际测试脱节
- 重写 `docs/v2/QUALITY.md`：净字符口径、完整的章节合同、
  当前状态（全 34 章 1,680–5,144 净字符）与验收门槛
- 更新 `docs/v2/README.md` 的内容质量说明
- 全量：307 passed, 1 skipped

**代码块全部改为 Markdown 围栏（本批，P2 续）**

- `docs/v2/build.py`：围栏代码块自动渲染成带语言标签和复制按钮的卡片，
  站点交互与旧 HTML 写法保持一致
- 新增 `render_markdown()`：Markdown 的 HTML 块会原样透传，
  这里在渲染前把写在 `<div>` 容器里的围栏也替换成代码卡片，
  因此提示框、图表容器无需重写
- 25 个 Markdown 章节的 83 个 `<div class="code-block">` 全部改为围栏语法，
  内容源只剩图表、折叠答案等必要 HTML
- 顺带修复 3 处历史遗留问题：`ch10` 训练循环示例被截断，
  `ch15`/`ch21` 的 `<` 未转义导致浏览器把代码当成 HTML 标签
- `docs/v2/content/basics.md` 仍是 HTML 页，保持原样
- 重新生成 `docs/v2/site/` 与 `docs/v2/book.md`

**练习类型对齐与正文补强（本批，收尾）**

- 26 个章节的第 3 题统一改成可运行、可观察任务：指向本章 lab / CLI / 实验，
  给出要改的参数和要记录的指标，并重写对应答案
- 修正与代码不一致的练习参数：`ch14` 补上 `seq_len` 同步修改，
  `ch15` 按 `d_model=32` 改为 8→4 维，`ch20` 标明 `beta` 默认 0.1 在配置中，
  `ch24` 改用 `n_heads` / `d_model` 两个真实可改的旋钮
- `build.py` 新增 `render_inline_code()`：HTML 块里的反引号渲染成 `<code>`，
  `<pre>` 内容不受影响，修复折叠答案露出字面反引号的问题
- `ch26`–`ch33` 练习区的 `<code>` 统一成反引号写法
- `ch24` / `ch25` 补「三个坐标：表达能力、并行性、成本」「三个筛子」，
  `ch6` / `ch8` / `ch12b` 补参数量、可导性与 FFNN→RNN 过渡段
- 全 34 章净字符最低 1,820，全部达到建议的 1,800 下限
- `tests/test_v2_quality.py` 新增练习合同检查：最后一题必须含行内代码 +
  「运行/跑/执行」，且答案 ≥ 40 净字符
- `QUALITY.md` / `README.md` 同步范围、练习合同与当前状态
- 全量：308 passed, 1 skipped

---

## [1.0.0] - 2026-09-30

### 架构稳定版

教程体系与工程系统全面对齐，形成"原理→实验→系统"完整学习闭环。

### 重大新增

- **多文件教程体系**（`docs/tutorial/`）：从单文件拆分为 iframe 框架模式，
  6 篇内容 + FAQ + 附录，侧边栏固定导航，内容区域独立切换
- **30 章系统教程**：覆盖数学基础（向量/矩阵/梯度/概率）、神经网络（神经元/激活/损失/反向传播）、
  NLP 历史（N-gram/词向量/FFNN-LM/RNN-LSTM）、Transformer 核心（注意力/架构/Tokenizer/编解码）、
  训练全流程（预训练/SFT/DPO）、工程前沿（推理/优化/MoE/蒸馏）
- **17 个教学实验**（`labs/`）：与教程 ch2-ch17 逐章对应，全部可独立运行
- **图文并茂**：每章配 SVG 示意图（矩阵乘法、注意力机制、Transformer 架构等）

### 优化

- 教程内容全面重构，零基础友好，每章含"开场问题→最小方案→发现不足→迭代→跑起来"结构
- 侧边栏品牌标识统一为"LLM-Lab 系统 / 零基础 AI 大模型开发学习教程 / 作者：彭涛"
- 内容页面宽度优化为 980px 居中，阅读体验最佳
- 清理构建缓存与临时文件

### 修复

- 修复教程拆分后缺少 `<body>` 标签、导航 class 重复等问题
- 修复框架模式下内容区域布局异常
- 统一所有路径引用为 `D:\AIProjects\Projects\LLM-Lab`

---

## [0.1.0] - 2026-09-22

### 首个正式版本

LLM-Lab 是一个面向**零基础学生**的大语言模型教学项目，从 Token、Embedding、Attention 讲起，
一路跑通 **预训练 → 监督微调(SFT) → 偏好对齐(DPO)** 三阶段真实训练，并提供 OpenAI 兼容的推理服务。

### 核心特性

- 🎓 **零基础友好**：每个模块都有详细中文注释与教学实验（labs/、experiments/）
- 🧠 **硬件自适应**：启动自动探测真实 GPU（显存 / BF16 / TF32 / FlashAttention / SDPA），
  8GB 只是保底基线而非上限——12/16/24GB 卡自动放大 batch 提速，4/6GB 卡自动收缩并开启省显存模式
- ⚡ **GPU 优先 + CPU 兜底**：默认使用 GPU 加速；无 NVIDIA GPU 时回退 CPU + fp32 并打印醒目警告
- 🚀 **现代训练加速**：混合精度 AMP（BF16 优先 / FP16 回退）、SDPA/Flash 注意力、
  GQA 零拷贝、推理 KV Cache、梯度累积、梯度检查点、fused AdamW、TF32，全部可在配置中开关
- 💾 **不 OOM**：理论估算 + GPU 真实前向反向实测校准 batch，万一 OOM 自动减半重试
- 🛠️ **完整训练工程**：warmup + cosine 学习率、梯度裁剪、最佳 checkpoint、实验自动记录
- 🎚️ **三阶段真实训练**：预训练 → SFT（只学 assistant 回复）→ DPO（真偏好对齐）
- 🔧 **一键部署**：`setup.ps1` 自动检测并安装 Python / uv / 依赖（cu128 版 PyTorch）/ GPU 驱动校验，
  检测到缺失即自动下载安装配置，全程幂等可重复运行
- 📊 **环境体检**：`check_env.py` 打印硬件画像、三阶段显存预算表

### 项目结构

```
LLM-Lab/
├── setup.ps1              # 一键环境检测与部署
├── check_env.py           # 环境体检（GPU 能力 + 显存预算）
├── quickstart.py          # 5 分钟快速上手
├── user_config.yaml       # 用户配置（硬件自适应 / 模型 / 训练）
├── pyproject.toml         # 依赖与 cu128 源配置（uv 管理）
├── core/                   # 配置加载、显存估算、GPU 探测与实测校准
├── labs/                   # 概念实验（Tokenizer / Embedding / Attention）
├── experiments/            # 对比实验（01 注意力 / 02 性能优化开关）
├── pipeline/
│   ├── data/               # 数据预处理（ModelScope 下载 + tokenize + memmap）
│   ├── model/              # 模型架构（教学版 Transformer，SDPA/GQA/KV Cache）
│   ├── train/              # pretrain / sft / dpo / 通用 trainer
│   └── serve/              # FastAPI 推理服务（OpenAI 兼容）
├── tests/                  # 核心单测（含梯度检查点逐层等价守护）
└── docs/                   # 学习指南与常见问题
```

### 快速开始

```powershell
# 1. 一键部署（自动安装 Python / uv / cu128 依赖 / GPU 校验）
.\setup.ps1

# 2. 5 分钟快速上手
uv run python quickstart.py

# 3. 系统学习
查看 docs\guide.md
```

### 已知说明

- 真实训练数据约 10GB，首次运行 `setup.ps1 -WithData` 或训练时自动从 ModelScope 下载；
  发布包中不含数据，`data/`、`runs/`、`checkpoints/` 目录在首次运行时自动创建。
- 发布包不含预训练权重，`checkpoints/` 为空属预期；完成三阶段训练后会自动生成。
- 强烈建议 NVIDIA GPU（8GB 显存为保底基线）；CPU 兜底仅适合跑通流程与教学验证。

---

## [0.2.0] - 2026-09-28

### 重大新增

- **本地训练控制台**（`llm_lab/console/`）：FastAPI + SQLite + WebSocket 全栈 Web 控制台，
  支持任务调度、资源仲裁、GPU/主机遥测、告警规则、checkpoint 管理、训练产物索引、
  会话令牌安全认证；前端为多页面 SPA（`LLM-Lab console` 启动）
- **统一 CLI**（`LLM-Lab`）：9 个子命令 `doctor / prepare / ready / train / evaluate /
  generate / serve / benchmark / console`，替代零散的 `python -m pipeline.*` 入口
- **就绪门禁**（`llm_lab/readiness/`）：`doctor` 环境诊断 + `ready` 训练前就绪检查，
  覆盖 Python/CUDA/PyTorch/显存/数据/checkpoint 兼容性
- **可恢复训练状态机**（`llm_lab/training/`）：OOM 自适应分块重试、暂停/终止控制、
  每步事件回调、每 update 保存 recovery checkpoint
- **版本化原子 checkpoint**：兼容性指纹（config+tokenizer+data+stage）、完整 RNG 状态
  捕获/恢复、原子写入（tmp+replace）、写入后回读验证
- **评估与基准**（`llm_lab/evaluation/`）：统一 Evaluator、可重复 benchmark、
  按有效 token/样本聚合指标，同时输出 metrics.json 与 metrics.txt
- **跨平台一键部署**：新增 `setup.sh`（Linux/macOS），与 `setup.ps1`（Windows）对齐，
  支持 `--with-data / --offline / --allow-cpu / --skip-python-install` 等参数
- **资源档位**：`minimal` / `balanced` / `throughput` 三档，显式配置覆盖档位，
  8GB 为保底基线，12/16/24GB 卡自动放大

### 架构演进

- 新增 `llm_lab/` 工程包（config/training/data/inference/evaluation/readiness/runtime/console/api），
  与原 `core/` + `pipeline/` 教学参考实现形成双轨结构
- `core/config.py` 类型统一：`FullConfig/TrainingConfig/HardwareConfig` 改为
  `llm_lab.config.schema` 中对应类型的别名，消除双轨定义不一致
- 推理服务默认监听 `127.0.0.1`（原 `0.0.0.0`），API 未知字段返回 422，非法上下文返回 400

### 修复

- 修复 padding 参与 loss、批量 EOS、上下文满载越界、梯度累积尾组缩放、OOM 无限重试、checkpoint 排序和日志冲突
- 修复配置静默容错、GBK 控制台崩溃、空 assistant/DPO 目标和 checkpoint 不兼容误加载
- 清理构建产物（build/、dist/、*.egg-info/）与缓存，更新 README 项目结构反映双轨架构

### 兼容性

- 旧训练与服务命令（`python -m pipeline.train.*`、`python -m pipeline.serve.server`）继续可用
- `check_env.py` 保留为兼容入口，内部委托 `LLM-Lab doctor`
- 发布包不含数据与预训练权重，首次运行自动创建 `data/`、`runs/`、`checkpoints/`
