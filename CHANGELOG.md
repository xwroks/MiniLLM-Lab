# Changelog

本项目遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

版本规则：vX.Y.Z — X=架构与内核版本，Y=模块级代码变化，Z=功能级修改与BUG修复。

---

## [1.26.135] - 2026-12-29

### 变更

- 将项目许可协议更新为 MITNC-1.1（MIT + No Capture License），同步许可声明、文档、站点页脚与测试断言

## [1.26.134] - 2026-12-23

### 变更

- 修复 Windows/Linux 跨平台运行与图表快照数值一致性问题，统一浮点规范化并稳定遥测清理与测试遍历

## [1.26.133] - 2026-12-17

### 变更

- 工程课程站点支持白天/夜晚主题与统一滚动条，补齐文档质量审计门禁并同步版本徽标

## [1.26.132] - 2026-12-16

### 变更

- 全部面向读者的仓库文档提供英文版与文首中英切换（README、docs 指南、V1 元文档、工程课与脚本 README、法律声明），并补齐 104 张教程图集、工程课图集、19 张验收截图与 favicon 的中英成对资产

## [1.26.131] - 2026-12-16

### 变更

- 教程/工程课程网站与训练控制台支持中英文随时切换（含英文内容与资产、语言偏好记忆、控制台实时双语与切换回归门禁）

## [1.26.130] - 2026-12-15

### 变更

- 修复门禁与训练缺陷：DPO 双模型校准、CUDA OOM 识别、参考缓存断点续建、评估边界与真实数据子集基线

## [1.26.129] - 2026-12-04

### 变更

- 修正教程-lab 路由、图表编号与 lab 下一步导航

## [1.26.128] - 2026-12-02

### 变更

- 许可证设置为 Business Source License 1.1（BUSL-1.1，2030-12-02 自动转为 MIT），同步 pyproject、README 与第三方声明口径

## [1.26.127] - 2026-11-30

### 变更

- 收敛审计：修正评估阶段/DPO 参考模型、控制面与文档示例同步

## [1.26.126] - 2026-11-30

### 变更

- 稳定 HISTORY 日期与门禁覆盖，补跑图表 JS 单测，收口 lab 输出长尾

## [1.26.125] - 2026-11-25

### 变更

- v1：新增数据工程与规模定律章节、目标-练习矩阵、学习关卡与 capstone 评分表

## [1.26.124] - 2026-11-24

### 变更

- 新增速查手册：术语、公式、命令与排错索引

## [1.26.123] - 2026-11-24

### 变更

- v1 增量：增加路线选择入口与 token 前置桥接，修正预训练先修章节

## [1.26.122] - 2026-11-24

### 变更

- 教程首页移除「改动内容源后运行 build.py 重新生成站点」说明

## [1.26.121] - 2026-11-24

### 变更

- 全站文档复核：同步 HISTORY、练习索引、模块地图与双站点，修正质量文档统计口径，补充图表设计档案说明
- 修正文档口径：章节净字符下限、G 规则范围、第三方前端版本与 filelock 的 Python 版本分支

## [1.26.120] - 2026-11-23

### 变更

- 修复全站图表数据与绘制一致性（SFT 模板、XOR、RAG、MoE、向量回退图等）

## [1.26.119] - 2026-11-23

### 变更

- 统一重建全站章节内联图：ch1/2/3/4/6/9/10/13/17/18/20/21/23/24 按新规范重画，修正 ch2 丢段、矩阵形状、箭头与标签重叠

## [1.26.118] - 2026-11-23

### 变更

- 重画 ch23 图 23-1：画全 8 个专家，数学 token 选 top-2（专家 3/5），补权重输出、跳过路径与图例，修正原提示文字溢出

## [1.26.117] - 2026-11-23

### 变更

- 从头重画 ch9 计算图：矩形节点、蓝实线前向、红虚线反向，补全 ∂L/∂x、∂L/∂w 与完整链式公式

## [1.26.116] - 2026-11-23

### 变更

- 重画 ch9 计算图：前向蓝实线、反向红虚线，补 ∂L/∂x 分支和实线箭头尾段，修正图例颜色不一致

## [1.26.115] - 2026-11-23

### 变更

- 全站图表收敛检查：修正 KV Cache 单位、补齐 ch15 图号、增强 tokenizer 图表的自适应刻度

## [1.26.72] - 2026-11-18

### 变更

- 重建 ch16 分词器与词表：补 ByteLevel BPE、真实 token/id、特殊 token 与 token 预算；重画 BPE/tokenizer 图并新增字符数 vs token 数图表
- 图 15-1 方框间距加倍、箭头缩小一半，重排残差旁路和画布高度，改善纵向图表的呼吸感
- 重画 ch15 Transformer 前向、残差/LayerNorm 和 Pre-LN 层图：接通断开的输入输出，补全两条残差直通，改用直角/直线连线与实线箭头尾段，位置编码区分 PE 与 RoPE
- ch14 图 14-2 改为横向点图：为 0.973 主导的权重分布补上逐点数值，避免竖柱把其余 6 个权重压成不可见贴地线
- ch14 注意力机制定稿：明确单 query 数据流、训练/推理掩码区别，并同步正文长度门槛
- 补齐 ch14 演示入口与 README SVG 计数，修正 d_v 形状与因果掩码示意图标注
- 重建 ch14 注意力机制教程：补齐 Q/K/V 形状、完整手算、因果掩码图、多头形状与代价，并重画 14-2/14-3/14-6 图表
- 重构 ch14 图 14-1 自注意力结构：扩大为 Q/K/V 形状图，明确 Q 当前词、K/V 所有词与 1×d/n×d/1×n 维度；Q+K 进入权重、权重+V 进入加权求和，全部直角/直线虚线箭头
- 修正多头注意力 fan-out 图：七条箭头改直线、端点落在框边，并加实线尾段连接虚线最后一段与箭头，消除箭头悬空/方向错位
- 重画 ch14 自注意力 Q/K/V 图的全部箭头：统一虚线样式，能直连的用直线，绕开方框的用直角拐弯；消除曲线、斜穿方框和交叉
- 修正 ch13 RNN 展开图：五个 h→x 竖直箭头从隐藏状态圆底延伸到输入框顶，消除过短与悬空
- 修正 pipeline-overview 回路虚线：改为圆角矩形返回路径，箭头落在「文字」框下沿并与虚线末段对齐
- 全量重审 99 张示意图与 44 张内联图：统一图号与数据；修正 softmax、ngram、DPO β、梯度累积、FFNN 参数、KV Cache、MoE、向量相似度等图表；数据驱动的静态降级图同步重画
- 全量重审 45 张 2D/3D 图表：修正 DPO、阈值成本、量化、显存、MoE、warmup、混淆矩阵等数据与语义错误；新增 3D 图例、矩阵格值、注意力行列词标签；统一全部图号
- 重画激活函数章三张图：图 7-1 恢复 GELU 并加零附近放大，图 7-2 纳入 GELU 负导数并修正 ReLU 注解，图 7-3 补图号、修正 W₂(·) 与 SiLU 门控说明；2D 图表纵轴标题避让曲线、注解栏加点击提示
- 激活函数对比图重画为双面板标准图：统一纵轴刻度、补纵轴刻度值、补 SiLU 负半轴；修正 SwiGLU 被当作激活函数的说法；图号去重
- SwiGLU 图：「逐元素乘」与「降回 d」下移到与「另一路，不激活」同一条水平线，SiLU 改为竖直向下接入乘法
- SwiGLU 图重画：x 输入框移到分支左侧并补齐全部流程箭头；修正「门控信号 0~1」与参数量对比；新增 F16 箭头来源门禁；删除 LSTM 图重复元素
- 3D 图表改为按内容自动取景：坐标点与轨迹不再被视口切掉，滚轮缩放改为倍率叠加，转视角不再出框；原点标注改为三维 (0,0,0)
- 2D 图表新增半平面底色：异或图按“直线上方判为 1 类”铺淡红区域，静态降级图同步
- 异或 2D 图：候选直线延伸到绘图区边界并明确“直线上方判为 1 类”
- 扩展异或图表：2D 直线演示可拖动并实时标出分错点；3D 曲面改为真实隐藏层 |x−y|=ReLU(x−y)+ReLU(y−x) 的折痕
- 单个神经元章节：重算公式与数据，新增异或 2D 决策边界图；3D 异或图按真值分色并补全注解；流程图编号与样式清理
- 神经元流程图：缩小输入框、减细虚线箭头，图宽 1024→900，减轻视觉压迫
- 向量与相似度章节：按现实体型修正数据（鲨鱼 0.95 > 老虎 0.90，兔子 0.26 ≈ 猫 0.25），重算点积/余弦/距离并重绘 1D/2D 图与 3D 图表
- 3D 图表：所有圆点标注名称并避让排布、加引线；注解标记改屏幕空间空心环；透视圆点等大；修正向量演化图稠密向量注解
- 线性变换图表为缩放矩形补注解圆点：右上角 (2,3) 增加可点击环与提示框
- 2D 多边形共用顶点改为按形状颜色分瓣的饼点：缩放矩形位于原点的顶点不再被旋转形状盖住；ch3 补充说明
- 线性变换图表：剪切注解改为与 [[1,1],[0,1]] 数据一致（底边不动，越往上越向右错开）
- 修正 2D 后端注释中的函数名引用
- 矩阵与线性变换章节坐标图按标准 2D 坐标风格重绘：轴过原点、箭头与刻度规范，注解圆点锚定图形顶点；纵轴边距自适应六位刻度
- 矩阵与线性变换章节：负半轴不标刻度，形状注解锚在重心
- 2D 坐标轴改为以 0 为原点绘制；修复圆点被背面剔除导致不可见
- 点标签改为小字号并放在圆点旁；每个轴标注轴向名，标出坐标零点
- 提示框改为点击圆点显示、鼠标离开圆点收起；初始化隐藏
- 清理 3D 图重复/重叠的点标签：MoE 专家与注意力掩码层
- 修复运行时三档图：纵轴上限盖住序列长度，两柱并排不再叠在一起
- 图表坐标区居中、画布增高；3D 场景让出标题区，提示框条带移到底部
- 图表提示框移出绘图区，改用细引线指向对应点；三维旋转时引线跟随球点
- C、D 组 16 张图表接入 Three.js：评估阈值/混淆矩阵/DPO/训练显存/LoRA/量化/KV Cache/运行时三档等
- B 组 15 张图表接入 Three.js：n-gram / 注意力 / 掩码 / KV Cache 等
- A 组 10 张坐标图接入 Three.js：变换/梯度/softmax/激活函数/异或
- 教程坐标图改为 Three.js 图表：运行时 + 数据快照 + 5 张样板图 + 图表门禁 F16–F21
- 新增 `docs/v1/charts/`：`core.js`（纯逻辑，Node 可测）、`runtime.js`（按需渲染、
  无 WebGL 降级、一次性时间轴 + 重播）、`backend-2d.js` / `backend-3d.js`、`runtime.css`
- 数据由 lab 真实复算：新增 `scripts/export_chart_data.py`，
  `labs/01_vector.py`、`07_loss_function.py`、`16_encoder_decoder.py`、`22_optimizers.py`
  与 `experiments/03_moe_distillation.py` 各加 `chart_data()` 钩子
- 样板图 5 张：`loss-curves`（2D）、`optimizer-comparison` / `vector-similarity` /
  `moe-routing` / `attention-mask`（3D），接入 ch2 / ch4 / ch8 / ch17 / ch23 与基础卷
- 图表门禁 F16–F21：清单完整、无常驻 rAF、教学点/注解/关联图示齐备、数据快照新鲜、
  图注数值必须能在快照里找到、站点副本一致
- 构建期硬失败：章节引用的图表缺数据快照直接报错，不再静默退回旧图
- three.js 提升为共享 `docs/v1/vendor/`；工程课补 4 张缺图并改为复用共享图集
- 新增 `scripts/audit/render_charts.py`（无头 Chrome 逐图出 PNG）与 `debug_chart.py`
- CI 补跑 `check_figures.py` 与图表 Node 单测；`scripts/check.bat` 建站前先导出数据快照

## [1.26.54] - 2026-11-17

### 变更

- pipeline-overview 箭头缩短 1/3 并把释放的宽度给方框；新增 G11 文字溢出精确检查
- 新增 G10 规则：连接线长度必须与两端方框间距相称，覆盖外部图/内联图/曲线三类
- 统一内联图显示比例到 1.35 倍，并用像素测量把 27 张图的内容移到画布中心
- 修正回环箭头指向、多余高亮圈、说明文字压框等 9 处图表缺陷
- 修正 attention-mask 第三栏 K/V 标注压框问题，并把 G8 升级为按文字外接框判定
- 逐张目视核查全部 97 张图：修复文字叠印、柱子越界、配色被类覆盖等 12 类缺陷
- 图表版面门禁补齐 G9 文字溢出规则，并修正 5 张图的文字溢出
- 全量图表版面与美术审查：新增 G1-G8 版面门禁，修正 12 张图的排版缺陷
- 渲染验收修正三张图：反向传播语义与箭头脱节、LSTM 候选框重叠、激活函数峰值标签
- 回补连接线虚线流动：只动描边图案，辅助读者顺线看流向
- 按阅读辅助原则清理循环动效：只保留一次性曲线绘制
- 内联图与柱状动画同步清理：全站只保留描边流动与曲线绘制
- 图表动画只保留描边流动与曲线绘制：去掉方框滑动与柱状生长
- 图表动画去掉透明度渐变：改用位移与缩放表达，强调不再忽明忽暗
- 补齐 30 张建议图与 3 个交互演示，图表覆盖审计全清单
- 图表动画二期：12 张新图、素材并轨、语义动画与工程课配图
- 教程图表与动画全量修正：语义色层叠、图文口径、demo 缺陷与图表门禁
- 新增 13 张缺图并为 5 张静止图补动画，外链图统一 figure 写法；lab 06/07/18 增补自检曲线
- **补齐缺图**：为原本只有文字或内联静态图的章节新增 13 张自带动画的 SVG
  （`docs/diagrams/`）：`loss-curves`（第 08 章）、`activation-gradients`（第 07 章）、
  `optimizer-comparison`（第 04 章与基础卷）、`softmax-crossentropy`（第 05 章）、
  `ngram-window`（第 11 章）、`embedding-space`（第 12 章）、`lstm-gates`（第 13 章）、
  `attention-mask`（第 17 章）、`sft-loss-mask`（第 19 章）、`training-memory`（第 22 章）、
  `frontier-map`（第 25 章）、`lora-adapter`（第 27 章）、`ffnn-lm-dataflow`（第 12B 章）；
  基础卷另补 7 处引用图（向量、矩阵、优化器、神经元、反向传播、训练循环、语言模型演进）。
- **三章内联静态图换成外链动图**：第 05 / 11 / 12 章原来自绘的内联 SVG 换成
  `softmax-crossentropy` / `ngram-window` / `embedding-space`，并把图里的数字与正文代码对齐
  （第 05 章对齐 `logits=[2.5,1.0,0.5,3.0,-1.0]` 的 0.543 / 0.61，第 11 章对齐「词表 1 万」的
  1 亿 / 1 万亿 / 10¹⁶ / 10²⁰，第 12 章统一用「女王」并给出余弦 0.98）。
- **给原本静止的图补动画**：第 08 章 `loss-curves`（重罚区呼吸 + 三个真实点错峰点亮）、
  第 07 章 `activation-gradients`（层间虚线流动 + 饱和区呼吸）、第 04 章 `optimizer-comparison`
  （三条轨迹流动 + 终点节点呼吸）、第 26 章 `eval-threshold`（阈值线扫描 + 最优点呼吸）、
  第 32 章 `long-context`（三段窗口色条依次高亮）。
- **外链图统一为 `<figure>` + `<figcaption>` 写法**：不再与内联 SVG 的
  `<div class="figure">` 混用，图注也不再写死「图 N-1」编号。
- **lab 06 / 07 / 18 增补**：激活函数加 ASCII 迷你曲线、损失函数补 MAE 与「大错误被平方放大」
  的对比、softmax 补温度与采样的说明与自检。

## [1.26.53] - 2026-11-16

### 变更

- **项目更名 `llm-lab` → `MiniLLM-Lab`**：发行名 `[project].name` 改为 `MiniLLM-Lab`
  （PyPI 归一化 `minillm-lab`，wheel 文件名变为 `minillm_lab-*.whl`），CLI 主入口改为
  `MiniLLM-Lab`；**旧命令名 `LLM-Lab` 保留为弃用别名**，运行时会打印一次更名提示，1.x
  生命周期内继续可用。
- **仓库目录名同步修改**：本地工作副本目录由 `llm-lab` 改为 `MiniLLM-Lab`。已存在的
  克隆改名后需执行 `uv sync`（或重建 editable 安装）修复 `.venv` 里写死的绝对路径，
  否则 `import llm_lab` 会失败。
- **新增名称门禁** `scripts/audit/check_names.py`（并接入 `scripts/check.bat` /
  `scripts/check.sh` 与 CI）：禁止全仓再出现旧品牌串，白名单只放行刻意保留的弃用别名、
  浏览器存储键、环境变量与历史档案。
- **修正构建脚本清理目标**：`scripts/build_console.bat` / `build_console.sh` 清理的
  egg-info 目录名改为 setuptools 实际生成的 `MiniLLM_Lab.egg-info`（原写法
  `minillm_lab.egg-info` 与 wheel 的归一化名混淆，导致构建后残留目录）。
- **教程首页章节数改为动态生成**：首页「全 N 章」不再写死，随内容源章节数变化，
  并新增回归测试 `test_v1_index_states_real_chapter_count`。
- **图示方框间距统一加大**：全仓 SVG 里「成排/成列堆叠的方框」间距小于 45px 的一律翻倍，
  涉及 `design-release`、`design-layers`、`design-requirements`、`design-evaluation`、
  `design-data`、`design-serving`、`generation-loop`、`residual-layernorm`、`learning-map`、
  `pipeline-overview`、`pretrain-pipeline`、`model-evolution`、`transformer-overview`、
  `moe-routing`、`multihead-split`、`attention-weights`、`dpo-flow`、`tokenizer-split`、
  `quantization-flow`、`rag-flow`、`capstone-loop`、`long-context`、`safety-layers` 等图；
  网格/词块与并行分支保持原样。
- **图示动画去掉沿箭头移动的圆点**：各章 SVG 只保留「虚线流动 + 节点呼吸」两种动画，
  不再有沿路径跑的实心圆点（`<animateMotion>` 全仓清零）；`tests/test_design_diagrams.py`
  相应改为断言「不应再有移动圆点」。
- **移除「整书 Markdown」章节**：教程侧栏与首页不再提供 `book.md` 入口，构建器不再生成
  `docs/v1/book.md`（已删除该生成物），链接审计同步取消对它的检查；回归测试改为断言
  「页面不得再链接 `../book.md`、构建不得再产出 `book.md`」。以后各版本教程都不保留此产物。
- **图示文字整体放大**：教程正文的图示由「最多 820px 宽」改为「与正文同宽（1024px）」，
  37 张 SVG 的字号同步上调（标题约 20→25px、框内主文字约 12→17px、辅助文字约 10→15px），
  框内多行文字重新排布基线并整体居中，装不下时对称加高方框；目标是把图里最小的有效
  字号从 7~9px 提到 12px 以上，正文里一眼能看清。
- **图示可读性细节修复**：逐张复核 38 张图后修掉「看得清但读不准」的一批问题——
  ① 辅助文字与注释颜色由 `#6B7280` / `#d97706` / `#94a3b8` 提为 `#4B5563` /
  `#B45309` / `#5A6172`（最低对比度从 2.3:1 提到 4.5:1 以上）；② `gradient-descent`
  的「起点」标注不再被 loss 曲线穿过、公式框不再遮住曲线右端；
  `transformer-overview` 的竖排标注不再被虚线压字；③ `eval-threshold` 图例移到右下，
  不再被 recall 曲线划掉，`design-control` 的「非法转移」不再被竖虚线穿过；
  ④ `attention-weights` 的条形长度与 `0.67 / 0.33` 标注改为等比，并补上主语；
  `dpo-flow` 四个箭头端点分开，不再糊成灰块；⑤ `generation-loop` 的脚注原本误用了
  `sliding-window` 的文案，已改回 KV Cache 的说明；⑥ `design-layers` 去掉左侧大片空白，
  `sliding-window` 的标题/脚注与图形对齐；⑦ `learning-map`、`generation-loop`、
  `moe-routing`、`multihead-split`、`training-stages`、`residual-layernorm`、
  `transformer-overview` 再抬一档字号，`model-evolution`、`design-runnable`、
  `generation-loop`、`learning-map` 加宽方框消除文字溢出。

### 未改动（刻意保留）

- Python 包名 `llm_lab`、`LLM_LAB_*` 环境变量、浏览器存储键 `llm-lab.*` 与前端全局
  `window.__llmLab*` 全部保持不变：它们是机器读取的标识符，改名会破坏导入、跨进程
  worker 判定与用户已有的阅读进度/主题/会话。

## [1.22.x 系列] - 2026-10-26 起

> 本段汇总 `1.22.5` 起的连续迭代（条目按新→旧排列）。逐版本的一句话摘要见
> [`docs/v1/HISTORY.md`](docs/v1/HISTORY.md) 的「版本锚点」表——那份表由
> `git tag` 自动生成，不会手工漂移；下方条目保留完整细节，按版本倒序阅读即可。

### 新增

- 合成语料模式 `LLM-Lab prepare --synthetic`：现场生成几百 KB 的玩具语料
  （`llm_lab/data/synthetic.py`，天气播报小世界），让没有 4GB 真实数据的读者
  也能在几分钟内跑通 `pretrain → SFT → DPO`；生成确定性（默认 seed 42），
  写到 `data/raw/synthetic/`，不覆盖真实数据。新增 `tests/test_synthetic_corpus.py`。
- 本地质量门禁 `scripts/check.bat`：一次跑完 ruff 静态检查、全量测试、链接/锚点审计、
  命令审计、站点重建与生成物一致性校验。
- 链接/锚点审计与命令审计进入仓库（`scripts/audit/`），并由 `tests/test_repo_audit.py`
  接入 pytest，不再依赖仓库外的临时脚本。
- GitHub Actions 工作流 `.github/workflows/ci.yml`：Windows 与 Linux 双平台跑同一套检查。
- 教程站侧栏与首页的作者行下方显示站点版本（版本值见 `docs/v1/VERSION`）；
  版本规则沿用本文件的 X.Y.Z 约定。
  **每次修改后先运行 `uv run python docs/v1/bump_version.py patch|minor|major`
  计算递增，再运行 `uv run python docs/v1/build.py` 生成站点。**
- 新增 `docs/v1/HISTORY.md`：按 81 个 Git 提交整理 2026-10-23 至 2026-10-26
  的版本演进时间线，覆盖 9 个阶段和 `0.1.0`–`1.22.5` 的版本锚点；
  版本先按规则由 `1.0.4` 递增到 `1.0.5`。

### 变更

- labs 自校验覆盖到 23 个，修正参数量与 n-gram 口径
- 数据改为变长存储与 batch 级动态补齐
- prepare 按真实长度存储，quickstart 可复现，收紧并行度避免 GPU 资源耗尽
- 放宽并行测试的子进程超时，消除随机失败
- 守护 lab 练习任务的可执行性
- 修复数据指纹、采样可复现与验证集切分口径
- 修复控制台 checkpoint 契约、事件游标、损坏产物与租约回收
- 修正训练产物语义与 checkpoint 报错，升级前后端依赖修复已知漏洞
- 修复 GPU 评估设备不匹配、训练/评估 seq_len 契约缺失、训练无进度输出
- 全量测试并行化：BLAS 线程固定为 1，worker 数按 CPU 与内存自动计算
- 门禁加入工作区洁净核对，发布支持 --fast 与按改动范围选测试
- 按改动范围选测试：check_changed、发布 --fast、门禁工作区洁净核对
- 明确 data/ 整目录不入库并同步文档说明
- 补齐前端构建的 Linux 入口，发布流程自动同步静态资源
- 补齐 docs 入口页的工程课链接、结构树与数量口径守卫
- 同步 lab 与章节数量口径：40 个 lab、46 个章节源
- 修复仓库忽略规则误伤、CI 安装流程与前端门禁，补回 docs/build 与 checkpoint 页面入库
- 第 00 章补充最低与推荐硬件配置
- 补充开源鸣谢与第三方许可证清单
- 代码块按语言语法高亮
- 路线图按侧栏 10 组主线重构
- 图表、图注与交叉引用同步新卷名与标题
- 侧栏卷名与章节标题统一
- 十章覆盖 100%，CHANGELOG 明细
- 浏览器滚动回归测试，卷五副标题补全
- **1.26.21–1.26.28（2026-10-30）**
  - **设计卷动画**：ch34–ch43 每章新增一张自包含 SVG 动画图（流动箭头、节点呼吸、
    移动圆点、429/非法转移等异常分支），并处理 prefers-reduced-motion。
  - **教程版面**：左侧栏 270px 不变，正文固定 1024 CSS px（1920 下两侧留白），
    不显示右侧目录；刷新后按页面恢复上次正文滚动位置。
  - **侧栏分组**：15 组并为 11 组（训练与工程、全景与前沿、评估与应用、工程与毕业），
    章节 URL、lab、练习与锚点不变。
  - **学习路线图**：升级为六卷（五卷主线 + 工程实现 34–43），补入门/基础卷说明，
    卷三/卷四命名与章节对齐，并加宽卷五以容纳长上下文/RAG/Agent。
  - **发布与测试**：scripts/release.py 改为先跑 ruff/pytest/审计再 bump；
    CI 增加生成物 diff；新增 11 组结构守卫、十章 102/102 实现文件覆盖守卫
    与浏览器滚动记忆回归测试。
  - 十章按行覆盖从 91% 提升到 **100%**（7 个子系统全部 100%）。
- **发布流程脚本化**：新增 `scripts/release.py`（以及 `release.bat` / `release.sh`），
  一条命令完成递增版本 → 生成练习表/模块地图 → 重建两个站点 → ruff / pytest /
  链接与命令审计 → 提交 → 打标签 → 同步 HISTORY → amend → 重新打标签 → 校验标签；
  要求工作区干净，支持 `--dry-run`。`docs/guide.md` 与 ch43 同步说明。
- **CI 生成物校验**：Windows / Linux 两个 job 都增加了
  `generate_module_map.py` 与工程课站点构建，并在生成/构建后执行
  `git diff --ignore-cr-at-eol --exit-code`，防止生成物与提交内容漂移。
- **check.bat**：第 7 步同时再生成练习表与模块地图（步数仍为 10）。
- **并发准入可选策略**：新增 `--reject-on-full`（满槽立即 429）与
  `--queue-timeout N`（最多等 N 秒，超时 429）；默认仍是排队，行为不变。
  准入逻辑收敛到 `llm_lab/api/app.py` 的 `_Admission`，流式与非流式共用；
  新增 5 条测试覆盖立即拒绝、排队超时与 HTTP 状态码。
- **数据指纹 content 模式**：新增 `data.fingerprint_mode`（`meta` 默认 / `content`）。
  `content` 会把 `{stage}_*.bin`（含 input_ids、labels、lengths、val 索引）一起
  纳入 SHA256，能发现“直接改二进制”；代价是大文件启动更慢。配置校验、示例配置
  与 ch37 文档同步，并新增指纹模式测试。
- **侧栏细节**：v1 滚动到边界时，被品牌栏截断的分组标题自动隐藏
  （`markClippedGroups` + `.is-clipped`）；工程课侧栏补“课程资料”区块并加大行距，
  减少 700px 窗口下约 174px 的底部留白。
- **报告 schema**：`perplexity_truncated` 作为增量字段保留，`schema_version` 仍为 1；
  ch40 明确“消费方需容忍未知键”。
- 同步 `QUALITY.md` 区间与 `MODULE_MAP.md`（代码行数变化）。
- **评估健壮性**：`safe_perplexity()` 遇到 NaN/Inf 直接抛 `ValueError`，
  评估器不再生成含非标准 `NaN` 的报告；新增两条测试覆盖非有限 loss。
- **侧栏导航回归**：新增 `tests/test_sidebar_navigation.py`，锁定
  v1 与工程课的“侧栏锚点 + `scrollRestoration` + `alignActive` + 品牌吸顶”，
  防止 CSS/JS 改动悄悄破坏定位。
- **十章守卫扩展**：`test_design_code_correspondence.py` 现在同时检查
  - 正文路径是否存在（原有）；
  - `name()` 形式的符号是否真实存在（点号外部调用除外）；
  - 档位默认值（256/4、512/32、1024/128）、九个 CLI 子命令、`check.bat` 十步。
- **文档精度**：ch37 明确“单个 `input_ids` 文件大小”并补上三段工具边界；
  README 的 OOM 描述改为“前向 chunk 减半 + 回滚重试”；`docs/guide.md` 补充
  `perplexity_truncated` 与非有限 loss 的行为；Lab 40 改用中性的 1.0.0 → 1.0.1；
  `QUALITY.md` 区间同步为 1,427–2,013。
- **契约层补强（代码服从设计）**：
  - `GET /health` 增加 `version` 字段（取自 `llm_lab.__version__`），
    便于排障与确认实际运行版本；健康检查仍然不加载模型；
  - 评估报告增加 `perplexity_truncated` 标志：`metrics.json` 里是布尔值，
    `metrics.txt` 里是 `true` / `false`；截断上限提取为 `PERPLEXITY_LIMIT = 20.0`，
    `safe_perplexity()` 与评估器共用同一常量；
  - 同步更新 ch40 / ch41 的说明与“本项目的实现”指路；
  - 新增测试覆盖“未截断 / 已截断”两条路径，并校验 `metrics.txt` 的格式。
- **明确不改的边界**：CLI 退出码 0/1/2、默认并发排队（429 仅 Lab/可选）、
  数据指纹默认覆盖 meta + 划分索引——这些留在文档里解释，不为了句子成立而改运行时行为。
- **校正「LLM-Lab设计与实现」十章与代码的对应关系**（全量路径/符号/命令审计 + 逐章语义核对）：
  - ch35：`core/` 不再声称包含“指纹”（指纹实际在 `llm_lab/data/manifest.py`）；
    `_entry.py` 的“20 余行”改为指向 `run_entry()`；
  - ch36：退出码口径改为真实实现——0 成功、1 `ready`/`doctor` 门禁不通过、
    2 参数/配置/文件错误（`main()` 捕获 `ValueError` / `FileNotFoundError`）；
    补上配置合并真正所在的 `core/config_schema.py` 的 `from_mapping()`；
    说明 Lab 用 1 表示配置失败只是教学约定；
  - ch37：落盘从“tokens.bin + index.json”改为真实的定宽 memmap
    （`{stage}_input_ids.bin` / `labels.bin` / `lengths.bin` / `val_indices.bin` /
    `meta.json`），文件大小改为 `4 × count × seq_len`；说明验证集按内容哈希
    5% 划分、数据指纹覆盖 meta + 划分索引但不等价于字节校验；
    Lab 的 tokens.bin 实现标注为教学简化；
  - ch39：恢复入口改为 `runner.py` 里按阶段创建 `CheckpointManager(..._state)`；
  - ch40：perplexity 截断说明与 `safe_perplexity` 一致，不再声称报告已标注截断；
  - ch41：并发改为“排队（本项目）vs 快速失败 429（Lab）”，`/health` 字段改为
    状态/模型名/并发上限，错误码补上生成侧 400 与请求模型 422 的区分；
  - ch42：目录地图统一补 `llm_lab/` 前缀；对账判据改为“心跳缺失/身份不符/进程已死”，
    不再声称有“心跳过期”TTL；
  - ch43：三层测试示例换成仓库里真实存在的 `safe_perplexity` / `preference_accuracy`、
    `quickstart.py` 子进程、`TestClient`；Lab 40 的描述从“六段”改为实际的三组；
  - 新增 `tests/test_design_code_correspondence.py`：十章正文里的仓库路径必须能按
    完整路径或后缀找到，防止后续改动再次漂移；
  - 同步更新 `docs/v1/QUALITY.md` 的净字符区间。
- **侧栏改为「品牌吸顶 + 不补空白」**：
  - 站名/版本那一栏 `position: sticky`，滚动时始终停在侧栏顶部，
    不再随列表滚走（对应"上边不能空"）；
  - 删掉为"末尾章节也能贴顶"而补的占位空白，列表滚到自身边界就停，
    末项下方只保留 30px 的常规内边距（对应"下边不能空"）；
  - 选中项对齐到品牌栏下沿：内容够时正好是列表第一行；
    ch34 之后（以及工程课最后几步）下方条目不足一屏，会停在"能滚到的最靠上位置"，
    这是"不补空白"的必然代价；
  - 窄屏（≤900px）下侧栏不再是滚动容器，品牌栏恢复为普通文档流。
- **侧栏点击后，选中项固定在列表顶端**：无论跨页跳转还是点击当前章节，
  左侧栏都会滚动到"当前章节是第一个可见条目"的位置，标题与高亮一起出现在顶部，
  不再停在上一次的滚动位置或列表中部。
  - 选中项下方内容不足一屏时，自动补一段占位空白（迭代补齐，直到能真正顶到最上面），
    因此最后一章、最后一步也能对齐；
  - v1 与工程课两个构建器共用同一套逻辑（`.tut-sidebar` / `.sidebar`）。
- **卷名改为「LLM-Lab设计与实现」**：ch34–ch43 的 `section` 去掉中间空格，
  站点侧栏分组、首页目录与章节徽标同步更新。
- **修复侧栏点击后不定位到章节标题**：
  - 侧栏链接统一带锚点（`chXX.html#chXX`、`basics.html#basic0`、`NN.html#chapter-NN`），
    页面加载时按 hash 显式跳转，并设 `history.scrollRestoration = 'manual'`，
    不再恢复上一次的滚动位置；
  - 点击当前章节的侧栏项不会触发导航，改为 `preventDefault` + 显式跳转 +
    `history.replaceState`；
  - 跳转前临时把 `scroll-behavior` 置为 `auto`，绕过 `theme.css` 的平滑滚动，
    避免"点了但还在滚"的延迟感；工程课构建器采用同一套实现。
- **补齐「系统设计与实现」十章与代码的对应缺口**（按行覆盖率 70% → 91%）：
  - ch36 增「运行时档位」小节与指路：`runtime/profiles.py`、`readiness/doctor.py`、
    `readiness/render.py`、`pipeline/train` 三个脚本入口；
  - ch41 增「上下文预算」小节与指路：`inference/context.py`（KV Cache 上限）；
  - ch42 增「控制台目录地图」：domain / supervisor / workers / store / api /
    telemetry / artifacts / alerts / security / static_assets，各列代表性文件；
  - ch35 把 `_entry.py` 的「约 30 行」修正为「20 余行」；
  - 现在 12 个子系统全部有入口，最低覆盖 80%（pipeline），合计 91%（按行）。
- **「工程系统」卷重做为「LLM-Lab 系统设计与实现」**：原 6 章（训练内核/数据/控制面/
  骨架/硬件评估/流程）整体替换为按用户给定顺序的 10 章，旧章节与旧 lab 删除：
  - 34 需求与边界 · 35 架构与分层 · 36 可运行 · 37 数据 · 38 训练
  - 39 恢复 · 40 评估 · 41 服务 · 42 控制面 · 43 测试发布
  每章配一个新 lab（31–40），沿用「概念 → 最小实现 → 指路真实代码 → 常见错误 → 自检」
  结构；十步与独立的工程课（`docs/build`）顺序一致，但内容各自独立。
- 交叉链接更新：ch16/18/19/20/21/22 的「系统怎么做到的」改为指向新的 37/38/39/41/42 章。
- 练习表、模块地图、章节与 lab 计数（46 章 / 40 lab / 51 个生成文件）全量同步；
  QUALITY.md 增加「工程系统（第 34–43 章，10 章）」一行，并说明工程章正文更紧凑。
- 工程课完成 05–10 步：训练内核到发布（v1.25）
- 工程课站点补 favicon，消除浏览器 404
- **新增独立的工程课「从零构建 LLM-Lab」**（`docs/build/`，与 AI 教程完全独立）：
  - 自己的内容源 `docs/build/content/`、构建器 `build.py`、样式与站点 `site/`；
    不 import `docs/v1/build.py`，不读取 v1 的内容或模板，只共用仓库版本号；
  - 项目式主线：需求 → 架构 → 最小可运行 → 数据管线 →（后续）训练/恢复/评估/服务/控制面/发布，
    每步一个可运行示例 + 验收标准 + 练习；
  - 首批四步：`01 需求与边界`、`02 架构与分层`、`03 最小可运行`、`04 数据管线`，
    配套 `step01_spec.py` / `step02_layers.py` / `step03_cli.py` / `step04_data.py`；
  - 示例放在 `docs/build/examples/`，**不进入** `labs/`，因此不影响 AI 教程的练习表与数值契约；
  - 新增 `tests/test_build_tutorial.py`：章节结构、示例可运行、站点与内容源一致、
    与 v1 无代码依赖；`check.bat` / `check.sh` 增加一步重建工程课站点（10 步）。
- P2 收尾：ch22 补梯度累积，专题章标注系统未实现
- 新增第 39 章 从设计到发布与模块地图，工程系统卷收官（v1.24）
- 新增第 38 章：硬件自适应与评估框架（另附 lab 35）
- 新增第 37 章：系统骨架（CLI/配置/门禁/档位，另附 lab 34）
- 工程系统三章补齐 code-ref 与交叉链接口径
- **新增「工程系统」卷（第 34–36 章 + lab 31–33）**，补齐教程里长期缺失的
  「系统实现」层。此前的教程能讲透原理与模型/推理主线，但工程子系统只有使用手册：
  - **第 34 章 训练内核与可恢复性**（`labs/31_recoverable_training.py`）：
    可恢复训练的五件套、原子写、语义/运行时双层指纹、OOM 降级不改逻辑 batch，
    逐位比对「断点续训 vs 连续训练」；指路 `trainer.py` / `checkpoints.py` /
    `control.py` 并给出一次 resume 的完整调用链。
  - **第 35 章 数据管线**（`labs/32_data_pipeline.py`）：三 schema 统一、去重、
    可复现打散、memmap + 索引、长度分桶（lab 实测 padding 44% → 3.2%）、
    manifest 指纹；指路 `convert.py` / `prepare.py` / `manifest.py` / `datasets.py` /
    `batching.py`。
  - **第 36 章 控制面**（`labs/33_control_plane.py`）：12 状态任务机、控制文件 +
    单调 revision、幂等提交、资源租约准入、重启对账（adopt vs interrupted）、
    事件游标；指路 `console/` 的调度器、监督器、存储与 WebSocket。
- 第 16/18/19/20/21/22 章各加一条「系统怎么做到的」交叉链接，指向 34–36 章。
- 回归测试同步：lab 重试改为「任何非零退出都重试一次」（消除 Windows 偶发）、
  可复现性测试能识别 `random.Random` 随机源、练习表生成器改为按文件数动态断言。
- 新增第 35 章：数据管线（另附 lab 32）
- 新增第 34 章：训练内核与可恢复性（另附 lab 31）
- **修复门禁的偶发失败**：`test_lab_numeric_contracts` / `test_lab_reproducibility`
  约每十次全量跑会失败一次，原因是两件事叠加——(1) Windows 上 `python.exe` 偶发
  在加载 torch DLL 时被系统静默中断（返回非零码、零输出）；(2) `09_neural_network`
  的断言写死了打印出来的两位小数（`weight = 1.99`），而训练终值 1.9998/2.0000
  正好卡在舍入边界。现在子进程「非零退出且无任何输出」会重试一次（真实失败仍会
  带完整输出报错），字符串断言改为区间匹配；连续 3 轮 69 用例全绿。
- **公共 API 补齐 docstring**：`core/`、`llm_lab/`（除 `console` 应用层）与
  `pipeline/` 里的 83 个公共函数/类此前没有任何说明，教学项目里「函数名看得懂、
  边界条件看不到」是明显缺陷。现已逐个补上说明，并新增
  `tests/test_public_docstrings.py`：公共定义或模块缺 docstring 直接失败；
  `llm_lab/console` 作为 FastAPI/React 应用，只要求模块级说明。
- **站点改为自包含**：章节里的教学插图原本指向 `docs/diagrams/`（构建时改写成
  `../../diagrams/` 逃出站点目录），因此 `docs/v1/site/` 只能连同整个仓库一起看，
  单独拷走或部署到静态服务器时图片全部 404。现在构建会把 `docs/diagrams/` 复制到
  `site/diagrams/` 并把引用改成站内相对路径，与 `site/assets`、`site/demos` 的做法一致。
- **配置校验收敛为单一来源**：`core.config.validate_config()` 此前是一份独立的
  规则表，与加载时调用的 `ExperimentConfig.validate()` 覆盖范围不同（各自漏掉对方的
  检查，例如 `dpo.beta`、`hardware.precision`、`data.files`）。现在前者直接委托后者，
  并把 `dpo.beta`、`hardware.vram_limit_gb` 两条规则补进唯一定义处；
  新增 `tests/test_config_validation_single_source.py` 逐条比对两条路径的结论。
- **配置项清单补全**：`core/default_config.yaml` 与 `user_config.yaml` 补上
  `seed`、`hardware.profile`、`training.dpo.reference_mode` 以及三阶段的
  `micro_batch_size` / `gradient_accumulation_steps`（此前只在代码里有默认值，
  用户从配置文件里发现不了）。测试会校验「默认配置 = 支持项全集」。
- **训练脚本层去重**：`pipeline/train/{pretrain,sft,dpo}.py` 三份 argparse 样板
  收敛到 `pipeline/train/_entry.py`；`dpo.py` 不再反向再导出 `llm_lab` 的训练实现
  （脚本层只该暴露 `main`）。新增 `tests/test_pipeline_entrypoints.py`，
  三个入口此前是仅有的「测试从未导入」的模块。
- **孤儿素材归位**：`docs/diagrams/` 里有 13 张、`docs/v1/assets/` 里有 2 张教学 SVG
  从未被任何章节引用（`learning-map`、`training-loop`、`backprop-flow`、
  `transformer-overview`、`dpo-flow`、`sliding-window`、`agent-loop`、
  `quantization-flow` 等）。已按主题挂到 ch0/ch1/ch3/ch6/ch9/ch10/ch15/ch18/ch20/
  ch21/ch24/ch29/ch31/ch32 的对应位置；新增 `tests/test_v1_assets.py` 防止再出现孤儿。
- **修复章节 HTML 伪标签**：ch16 把特殊 token 直接写成 `<bos>` /`<eos>` /`<pad>` /
  `<unk>`，浏览器会把它们当成未闭合标签，吞掉后面的文字。已转义为实体；
  新增 `tests/test_v1_html_wellformed.py`，逐个页面用解析器校验标签闭合与重复 id。
- **修复正文乱码**：`basics.md` 里「梯度方向」的中间两个字被替换成了 U+FFFD（编码事故残留），
  页面直接显示乱码。已修正，并把中文正文里的 16 处半角双引号统一为“”；
  新增「全仓不得含 U+FFFD」与「中文正文统一用中文引号」两条测试。
- **QUALITY.md 数字回归自动校验**：正文净字符区间是手写的，早已与实际不符
  （1,820–4,858 → 实际 1,923–4,917）。已更新，并加测试：章节改动后区间不匹配会直接失败。
- **控制台修正**：仪表盘的「资源状态：监控采样将在阶段四接入」是过期占位文案
  （遥测早已实现），改为指向「系统监控」页；告警卡片同样指向「事件与告警」。
  另外，缺少会话令牌时前端此前会每 2 秒无限重连、刷出成串 403，现在直接停在
  offline，不再空转。前端已重新构建并同步到 `llm_lab/console/static`。
- **去重**：新增 `llm_lab/hashing.py`，训练侧与产物索引两份相同的 sha256 实现收敛为一处；
  worker 里 `generate`/`serve` 重复的停止探测闭包收敛为 `ControlProbe`。
- **文档时效性**：`docs/evaluation-report.md` 不再抄写「当前版本 / 当前测试数」这类
  必然过期的数字，改为指向 `VERSION` 与门禁输出；`CHANGELOG.md` 顶部小节由
  `[1.22.5]` 改为 `[1.22.x 系列]`，如实说明这一段汇总的是 1.22.5 起的连续迭代。
- **修复学习率调度 off-by-one**：`get_lr(0)` 恒为 0，而两处调用都从 0 开始，
  导致**第一次参数更新拿到 lr=0、参数一点没动**。
  正式训练（`runner.py` 的 `LambdaLR`）与教学版 `train_loop` 都受影响，
  短训练（几到几十步）里相当于白扔一步。现在调用方统一传 1 起步号，
  并抽出 `build_lr_scheduler()` 便于测试。
- 教学版训练循环（`llm_lab/training/engine.py` 的 `train_loop`）此前没有任何
  测试覆盖，属于"文档指路、代码没人跑"的状态。新增
  `tests/test_engine_train_loop.py`：在 CPU 上跑通整条路径，验证 loss 记录、
  checkpoint、summary、梯度累积步数，以及"首次更新 lr 必须大于 0"的回归。
- `pyproject.toml` 补齐打包元数据：`readme`、`license`/`license-files`、
  `authors`、`keywords`、`classifiers`。此前 wheel 的 METADATA 里没有长描述，
  `pip show` / PyPI 页面会是空的。新增测试守护这些字段。
- 修正过期文档：`docs/guide.md` 的目录树仍写着已不存在的
  `pipeline/data|model|serve`、`pipeline/train/trainer.py`，还保留"双轨实现"的
  说法与 `trainer.py 的 get_lr()` 等错误位置；已按 `core ← llm_lab ← pipeline`
  重写，并指向真实的训练实现。`ch22` 里的 `llm_lab/config/default_config.yaml`
  改为实际的 `core/default_config.yaml`。
- 明确 HISTORY 叙事只复盘 1.0.5 之前的提交，与全量计数区分
- README 图表数量口径排除站点图标（`favicon.svg`）：`tests/test_readme_claims.py`
  统计的是教学内容里的图表，图标不该计入，否则加一个 favicon 就会让 README 数字过期。
- lab 输出改为按会话缓存（`tests/lab_runner.py`）：可复现性测试与数值契约测试
  共用同一份运行结果，30 个 lab 从「跑 90 次」降到「跑 60 次」，
  两个文件单独跑时分别只需 30 / 60 次。本机实测这两个文件从 129s 降到 93s。
  新增 `tests/test_lab_runner.py` 锁住缓存行为，避免以后新测试文件再次直接起子进程。
- `HISTORY.md` 的机械部分改为生成：顶部锚点链、版本锚点表（含真实提交号与日期）、
  覆盖范围统计、当前状态区块，全部由 `docs/v1/sync_history.py` 从 `git tag` +
  `docs/v1/history_notes.yaml` 生成，不再每版手改四处。
  之前版本表里的「本次调整」占位符已全部换成真实锚点提交（`--check` 可校验漂移）。
- `bump_version.py` 新增 `--note "一句话说明"`：自动把说明写进 `CHANGELOG.md`
  当前小节第一条、登记到 `history_notes.yaml`，并立即重算 `HISTORY.md`，
  发布流程不再需要手工补这两处。`scripts/check.bat` / `check.sh` 增至 9 步，
  新增 HISTORY 同步；CI 加了 `--check` 校验。新增 `tests/test_history_sync.py`。
- `quickstart.py` 明确自身定位：保留的手写训练循环是**教学演示**，
  正式训练走 `uv run LLM-Lab train pretrain`，生产引擎在 `llm_lab/training/engine.py`；
  模型与生成引擎直接复用生产代码。新增 `tests/test_quickstart_consistency.py`
  校验脚本与教程 ch1 的四步一一对应。
- `core` 与 `llm_lab` 两个配置入口的关系写成可验证的合同：
  类型只在 `core/config_schema.py` 定义一次，其余位置只做再导出；
  两个入口解析同一份 `user_config.yaml` 必须得到相同结果
  （`tests/test_core_llm_lab_boundary.py`）。
- 站点补 favicon（`docs/v1/assets/favicon.svg`，随构建复制到 `site/assets/`），
  所有页面声明 `<link rel="icon">`，消除浏览器控制台的 404；
  新增测试检查每个页面都有可用图标。
- README 数量口径与仓库现状对齐：SVG 21 → 76（内联 48 + 资源 7 + 图集 21）、
  测试 310+ → 420+、补充"36 章零基础教程"；新增 `tests/test_readme_claims.py`
  按仓库现状自动核对 README 里的数字，避免再次漂移。
- 补齐仓库级约定文件：新增 `LICENSE`（MIT，与 README 声明一致）与 `.editorconfig`
  （统一换行、缩进、末尾空行）；新增 `tests/test_repo_conventions.py` 守护。
- 修正 Windows 脚本换行：11 个 `.bat` 中有 10 个是 LF 换行，
  cmd.exe 对 LF-only 的批处理在标签/goto 处有已知怪问题；
  `.gitattributes` 增加 `*.bat text eol=crlf` 后全部规范为 CRLF。
  同时把 `setup.sh`、`scripts/prepare_full_run.sh` 从 CRLF 规范为 LF
  （bash 遇 CRLF 会报 `bad interpreter`），并加测试守住。
- 明确章节编号约定：`order` 是权威排序键、`number` 只用于显示且必须与 `order` 自洽
  （整数 order → 两位数字，插章用小数 order → 字母后缀，如 `12.5` → `12B`）；
  `id` 是稳定标识，发布后不再改名，插章只新增源文件、不重排已有章节。
  新增测试检查这套约定。
- `labs/_common.check` 不再是死代码：9 个结论最硬的 lab（向量、概率、神经元、
  激活、损失、训练、注意力、softmax、LoRA）接入实验自校验，
  条件不成立直接以非零码退出，读者与 CI 都能立刻发现结论失效；
  新增测试防止它退化成死代码。
- 移除无消费者的 `docs/v1/site/search.json`（267KB 重复数据）：搜索索引内联在
  `search.html` 里，`file://` 直接打开也能用（单独 fetch 会被跨源策略拦截）；
  构建脚本会清理该遗留产物。
- 基础卷纳入质量门槛：补上 `objectives`（本章目标）、`commands`、
  `## 总结` / `## 常见错误` / `## 自检` 与 3 题练习（含折叠答案）；
  站点基础卷页面开始渲染「本章目标」；
  `tests/test_v1_quality.py` 不再排除 `basics`，基础卷与主线用同一套合同。
- `docs/dev/` 下 22 个历史文档统一加上「历史文档」横幅，明确"路径/命令可能过时、
  不要照本文执行"，并由 `tests/test_repo_audit.py` 检查横幅齐全。
- 新增 `scripts/check.sh`（Linux/macOS），与 `scripts/check.bat` 等价的八步门禁；
  CI 工作流补齐 Linux 侧的站点构建步骤，并新增 YAML 合法性与步骤覆盖测试。
- 全仓执行 `ruff format`（196 个文件），并把 `ruff format --check` 加入
  `scripts/check.bat` 与 CI；教程 Markdown 中的 Python 代码块也随之一并规范化。
- `docs/exercises.md` 的「改一改」表改为**从 lab 生成**：每个 lab 末尾声明
  `TASK` / `EXPECT`，由 `scripts/generate_exercises.py` 渲染表格并接入
  `scripts/check.bat`，测试校验文档与 lab 源一致。
- 30 个 lab 补上数值契约：`tests/test_lab_numeric_contracts.py` 校验
  softmax 概率和为 1、Sigmoid 饱和区梯度≈0、LayerNorm 后 std=1、
  多头拆分/拼接形状、梯度连乘衰减等关键结论，30 个 lab 全部被覆盖。
- 章节引入 `archetype` 类型字段（`concept` / `practice` / `capstone` /
  `onboarding` / `survey`），质量门槛按类型校验教学骨架：
  概念章必须有「开场问题 + 最小方案」，实战章必须有「开场问题 + 跑起来」，
  capstone 额外要求「验收标准」，入门与综述章不强行套同一套结构。
  35 章全部标注，`tests/test_v1_quality.py` 新增两项校验。
- `docs/index.html`（跳转页）改由 `docs/v1/build.py` 生成，不再手写维护；
  新增 `.gitattributes` 把 `docs/v1/site/`、`book.md`、`llm_lab/console/static/`
  标记为生成物，GitHub diff 会自动折叠。
- 新增 `tests/test_exercises_index.py`：校验 `docs/exercises.md` 的 30 行
  「改一改」表与 `labs/` 目录一一对应，防止新增/改名 lab 后表格漂移。
- 30 个 lab 抽出公共脚手架 `labs/_common.py`（`banner` / `expect` / `key_points` /
  `next_step`），各 lab 只保留实验逻辑；`sys.path` 引导与 `core.output` 导入
  统一收敛到该模块，净减少约 190 行样板代码。
- 修复实验输出的可复现性：16 个使用随机数却未固定种子的 lab 补上
  `torch.manual_seed`，此前读者每次运行看到的数字都与"你应该看到"不一致。
  新增 `tests/test_lab_reproducibility.py`：每个 lab 跑两次比对数值输出
  （忽略耗时行），并检查用随机数的 lab 必须显式设种子。
- 包依赖方向改为单向 `core ← llm_lab ← pipeline`：
  - `llm_lab/config/schema.py` → `core/config_schema.py`，`loader.py` → `core/config_loader.py`，
    `default_config.yaml` → `core/default_config.yaml`；`llm_lab/config/` 变成再导出的兼容层；
  - `pipeline/model/architecture.py` → `llm_lab/model/architecture.py`，
    tokenizer 资源随之迁到同一包；`pipeline/` 不再持有模型定义；
  - `pipeline/train/trainer.py` → `llm_lab/training/engine.py`，
    `pipeline/serve/server.py` → `llm_lab/api/server.py`，
    `pipeline/data/prepare.py` → `llm_lab/data/prepare.py`；`pipeline/` 只剩训练入口脚本；
  - `core/config.py` 里重复定义的 `ModelConfig` 与 `MODEL_PRESETS` 改为从
    `core/config_schema.py` 再导出，消除双轨定义；
  - 新增 `tests/test_package_layers.py` 锁死依赖方向与「配置类型只定义一次」。
- 版本号按指定值由 `1.0.5` 调整为 `1.22.5`；`VERSION`、站点、
  `CHANGELOG.md` 与 `HISTORY.md` 同步更新。
- `docs/v1/bump_version.py` 成为版本号的唯一写入入口：一次同步 `docs/v1/VERSION`、
  `pyproject.toml`、`llm_lab.__version__`、`console/package.json`、
  `console/package-lock.json` 与 `uv.lock`，并新增 `--set X.Y.Z` 直接指定版本号；
  避免版本号在多个文件之间漂移。
- 项目版本对齐：`pyproject.toml`、`llm_lab.__version__`、`uv.lock`、
  `console/package.json`、`console/package-lock.json` 统一为 `1.22.5`；
  新增版本一致性测试，防止教程版本与代码版本再次漂移。
- Windows 脚本检查扩展到全部 `.bat`，并禁止 `.ps1`、`.psm1`、`.psd1`、
  `.cmd`、`.vbs`；所有 `.bat` 均不得调用 PowerShell。
- `docs/evaluation-report.md` 的测试基线更新为 `313 passed, 1 skipped`，
  并标注当前版本 `1.22.5`。
- 移除本地 SVN 快照归档，版本管理统一为 Git；`1.22.5` 以 Git 提交和标签记录。
- 引入 ruff 静态检查（`[tool.ruff]` 配置，行宽 100），清理 250+ 处问题：
  import 排序、多余 import、语义化版本写法、`zip()` 显式 `strict=` 等。
  `ruff format` 暂不纳入门禁，避免一次性重排 187 个文件淹没真实改动。

### 修复

- **训练步数统计在 GPU 上永远为 0**：`llm_lab/training/trainer.py` 用
  `parameter._version` 判断优化器是否真的更新了参数，但 CUDA 上的 fused AdamW
  直接改 storage、不经过 autograd 版本计数，导致每一步都被误判为"被 GradScaler 跳过"。
  后果是 `update_step` 不增长、学习率调度器不前进、按步保存的 checkpoint 不触发。
  改为用「是否存在梯度」+ GradScaler 的 scale 变化判断。修复后同一份合成语料
  3 个 epoch 的 loss 从 8.68 降到 0.39（修复前几乎不动）。新增回归测试
  `test_update_step_counts_steps_even_when_optimizer_does_not_bump_version`。
- 统一每章末尾小节结构：20 章的「总结」由 `###` 提升为 `##`，
  ch26–ch33 的「总结」从「自检」之后移到「常见错误」之前；
  35 章现在统一为「总结 → 常见错误 → 自检」，并由
  `tests/test_v1_quality.py::test_v1_chapter_tail_sections_are_uniform` 守护。
- `tests/test_api.py` 的 `__main__` 引用了已重命名的测试函数，单独运行该文件会直接
  `NameError` 崩溃；改为正确函数名。
- `llm_lab/training/reference_cache.py` 构建失败时依赖 `UnboundLocalError` 清理 memmap，
  句柄泄漏后在 Windows 上无法删除临时文件；改为显式关闭句柄并保证幂等。
- `core/config.py` 显存预算表的 `use_amp` 变量赋值后从未使用，CPU 分支还会覆盖它；已移除。

- ch0「AI 是什么」：本章目标与正文对齐——补上「大模型属于哪一类」和「如何生成完整文本」；
  新增 Token、训练、推理的定义，补齐原第三项目标缺失的内容支撑。
- 全站 ch1–ch33（含 ch12b）的「本章目标」统一改为「能… / 知道…」的具体动作句，
  逐条对齐正文小节与「自检」；ch1 补充 tiny / small 两档的差别说明。
  版本按规则由 `1.0.3` 递增到 `1.0.4`。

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

- 教程 Markdown：三处指向不存在 labs 文件的动手命令修正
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
  checkpoint」（README、guide、教程）
- 续训说明更正：教学入口与统一 CLI 共用恢复点，不再从 best 重开
  （教程）；FAQ 9 改为正确的上游阶段检查步骤
- quickstart 步数修正为 200（README）
- 更正「训练会自动下载数据」的旧说法：数据必须显式 `prepare`（教程）
- 复评报告加 2026-10-23 基线注记（234 passed, 1 skipped）；
  历史规划文档在 `docs/dev/README.md` 增加「.ps1 已替换为 .bat」现状注记

**v1 教程基线（本批）**

- 教程版本历史重置：移除旧 v1 双轨记录与归档入口，`docs/v1/` 成为唯一维护主线
- 36 个章节源（00–33、12B、基础卷）由 `docs/v1/build.py` 生成
  `docs/v1/site/` 分章 HTML、练习索引、搜索和 `docs/v1/book.md` 整书
- 6 个交互演示、21 张动画 SVG、30 个 lab 与 8 个实战 lab 保留并统一引用新路径
- 文档、测试与生成物同步改为 `docs/v1`；后续版本从该基线分支扩展
- 全量测试通过，教程命令/链接/生成物一致性由自动化测试守护

---

## [1.0.0] - 2026-09-30

### 架构稳定版

教程体系与工程系统全面对齐，形成"原理→实验→系统"完整学习闭环。

### 重大新增

- **多文件教程体系**：从单文件拆分为 iframe 框架模式，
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