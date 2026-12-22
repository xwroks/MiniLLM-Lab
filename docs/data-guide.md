# 训练数据指南：获取、转换与预处理

> 🌐 语言 / Language: **简体中文** · [English](data-guide.en.md)

本文说明 MiniLLM-Lab 的训练数据从哪里来、应该长什么样、如何转换成项目格式，以及如何只预处理需要的阶段。

适用读者：准备用自己的数据训练，或第一次从公开数据集整理数据的人。

---

## 一、项目的数据策略

MiniLLM-Lab 不在训练时自动下载数据，也不把训练数据提交进 Git。

数据流程固定为：

```text
原始数据（自有 / 公开数据集）
        ↓  清洗、字段映射
data/raw/*.jsonl
        ↓  MiniLLM-Lab prepare
data/processed/*.bin + *_meta.json
        ↓  MiniLLM-Lab train
checkpoints/
```

三条原则：

1. **数据由使用者提供**：仓库只保留代码、格式约定和转换工具。
2. **先落地成 JSONL**：`prepare` 只读取本地 JSONL，不直接读 Parquet、CSV 或数据库。
3. **预处理结果可复现**：训练集/验证集按样本内容哈希确定性划分，重复运行结果一致。

---

## 二、必须准备的文件

`prepare` 通过文件名识别阶段。所有语料文件名和数据目录统一由 `user_config.yaml` 的 `data` 段决定：

```yaml
data:
  raw_dir: "data/raw"
  files:
    pretrain: "pretrain.jsonl"
    sft: "sft.jsonl"
    dpo: "dpo.jsonl"
```

默认目录结构：

```text
data/raw/
├── pretrain.jsonl   # 预训练
├── sft.jsonl        # 监督微调
└── dpo.jsonl        # 偏好对齐
```

需要改文件名或换数据目录时，只改 `data` 段即可，`prepare` 和转换器会同步读取，不需要改代码。

只训练某个阶段时，不需要准备全部三个文件；用 `--stages` 指定即可（见第五节）。

### 2.1 预训练数据

每行一个 JSON 对象，默认字段为 `text`：

```json
{"text": "大语言模型通过预测下一个 token 来学习语言规律。"}
{"text": "Transformer 由编码器和解码器组成。"}
```

也兼容 `input` / `output` 两段式语料，`prepare` 会把两段用换行拼成一篇文档：

```json
{"input": "从前有一只小猫，它住在……", "output": "……从此学会了分享。"}
```

要求：

- UTF-8 编码，一行一个 JSON；
- `text`（或 `input` / `output`）必须是非空字符串；
- 单条文本超过 `seq_len - 2` 个 token 时会被截断；
- 空白文本会被跳过。

### 2.2 SFT 数据

每行一个多轮对话：

```json
{"conversations": [
  {"role": "user", "content": "什么是过拟合？"},
  {"role": "assistant", "content": "过拟合是模型在训练集上表现很好，但在新数据上表现变差。"}
]}
```

也兼容单轮 `input` / `output` 格式，`input` 作为用户提问、`output` 作为 assistant 回复：

```json
{"input": "请续写这个短故事：从前有一只小猫……", "output": "……它学会了分享。"}
```

要求：

- 至少包含一条 `assistant` 回复；
- 转换器要求最后一条消息是 `assistant`（避免没有答案的训练样本）；
- 只对 assistant 内容计算 loss，user 内容会被 mask；
- `system` 消息可以放在最前面；
- 角色支持 `user`、`assistant`、`system`。

### 2.3 DPO 数据

推荐使用完整对话格式：

```json
{"chosen": [
  {"role": "user", "content": "如何学习深度学习？"},
  {"role": "assistant", "content": "先掌握线性代数和概率，再从一个小项目开始。"}
],
"rejected": [
  {"role": "user", "content": "如何学习深度学习？"},
  {"role": "assistant", "content": "随便看看视频就行。"}
]}
```

也支持 prompt + 字符串格式：

```json
{"prompt": "如何学习深度学习？", "chosen": "先打基础，再做项目。", "rejected": "随便看看视频。"}
```

还可以用 `input` 代替 `prompt`：

```json
{"input": "如何学习深度学习？", "chosen": "先打基础，再做项目。", "rejected": "随便看看视频。"}
```

要求：

- chosen 和 rejected 的 prompt 必须完全一致；
- 两侧最后一条都必须是 `assistant`；
- 回答不能为空；
- prompt 不能以 assistant 结尾。

### 2.4 自动校验

`prepare` 会检查：

- 文件是否存在、能否逐行解析；
- 样本数、序列长度、文件字节数是否一致；
- tokenizer 指纹是否匹配；
- 验证集索引是否完整。

不合法样本会被跳过并计数；如果有效样本为 0，预处理会直接失败。

---

## 三、数据从哪里来

### 3.1 自有数据（推荐）

适合企业文档、课程资料、客服记录、领域语料。

建议流程：

1. 提取纯文本，去掉 HTML、导航栏、广告和模板；
2. 脱敏姓名、电话、邮箱、身份证、地址；
3. 按段落或文档切分，避免一条几十万字；
4. 去重、过滤乱码和超短文本；
5. 转成 JSONL，放入 `data/raw/`。

### 3.2 公开数据集

项目内置了公开双语训练语料数据集作为默认来源，支持 ModelScope 与 Hugging Face 双镜像：

- ModelScope：`gongjy/minimind_dataset`
- Hugging Face：`jingyaogong/minimind_dataset`

默认情况下，只要 `data/raw/` 缺少对应文件且 `data.auto_download: true`，执行 `MiniLLM-Lab prepare` 或 `MiniLLM-Lab train` 时会自动：

1. 并发测试两个站点的下载速度；
2. 优先从更快的站点下载；
3. 失败时自动回退到另一个站点；
4. 按 `user_config.yaml` 的 `data.files` 命名并原子落盘。

远端文件与本地默认文件的映射：

| 阶段 | 远端文件 | 本地默认文件 |
|---|---|---|
| pretrain | `pretrain_t2t_mini.jsonl` | `data/raw/pretrain.jsonl` |
| sft | `sft_t2t_mini.jsonl` | `data/raw/sft.jsonl` |
| dpo | `dpo.jsonl` | `data/raw/dpo.jsonl` |

已有本地语料不会被覆盖；设置 `--offline` 或 `data.auto_download: false` 可关闭自动下载。

其他公开数据集仍可从 Hugging Face、ModelScope 或官方语料站下载，通常需要做字段映射。例如先把 Parquet/JSONL 下载到临时目录：

```bash
uv run huggingface-cli download <dataset-id> --repo-type dataset --local-dir data/raw/_source
```

然后用转换器读取目录（支持 `.jsonl`、`.jsonl.gz`、`.json`、`.parquet`）：

```bash
uv run python scripts/convert_dataset.py \
  --stage pretrain \
  --input data/raw/_source
```

转换完成后，`data/raw/_source` 可以删除，只保留三个目标 JSONL。

### 3.3 自定义兼容数据集

如果你找到一个自定义 ModelScope 数据集，并且它内部文件名、字段格式都与本项目一致，可以设置环境变量覆盖内置双来源：

```bat
set LLM_LAB_DATASET_ID=你的数据集ID
uv run MiniLLM-Lab prepare
```

```bash
export LLM_LAB_DATASET_ID="你的数据集ID"
uv run MiniLLM-Lab prepare
```

限制：

- 只支持 ModelScope；
- 数据集内文件名必须正好是第二节中的三个文件名；
- 环境变量必须在运行命令前设置。

如果数据集字段不兼容，请先下载并用转换器处理，不要直接改环境变量。

### 3.4 许可证与隐私

使用任何数据前确认：

- 是否允许训练模型；
- 是否允许商用或再分发；
- 是否包含个人信息或敏感内容；
- 数据集是否要求保留归属声明。

不确定时，优先使用自有数据或许可证明确的数据集。

---

## 四、用转换器生成项目格式

转换器位于 `scripts/convert_dataset.py`，只依赖 Python 标准库；读取 Parquet 时需要项目已安装的 `pyarrow`。

### 4.1 预训练

源数据：

```json
{"text": "第一段文本"}
{"text": "第二段文本"}
```

或 `input` / `output` 两段式记录（默认用换行拼接成一篇文档）：

```json
{"input": "故事开头", "output": "故事续写"}
```

转换：

```bat
uv run python scripts\convert_dataset.py --stage pretrain --input data\raw\_source\corpus.jsonl
```

如果文本字段不叫 `text`，用 `--source-field` 指定，支持点号路径：

```bat
uv run python scripts\convert_dataset.py --stage pretrain --input corpus.jsonl --source-field content.body
```

默认输出：`data/raw/pretrain.jsonl`（由 `data.raw_dir` + `data.files` 决定）。

### 4.2 SFT

支持三类输入：

**对话格式**（`conversations` 或 `messages`）：

```json
{"messages": [
  {"role": "user", "content": "你好"},
  {"role": "assistant", "content": "你好，有什么可以帮你？"}
]}
```

也兼容 ShareGPT 的 `from` / `value` 字段。

**指令格式**：

```json
{"instruction": "解释过拟合", "input": "给初学者", "output": "过拟合是记住训练集。"}
```

也兼容只有 `input` / `output` 的单轮记录（`input` 直接作为用户提问）：

```json
{"input": "请续写这个短故事：从前有一只小猫……", "output": "……它学会了分享。"}
```

转换：

```bat
uv run python scripts\convert_dataset.py --stage sft --input data\raw\_source\sft.jsonl
```

强制指定格式：

```bat
uv run python scripts\convert_dataset.py --stage sft --input sft.jsonl --format instruction
```

默认输出：`data/raw/sft.jsonl`。

### 4.3 DPO

支持：

- `{"prompt": "...", "chosen": "...", "rejected": "..."}`
- `{"input": "...", "chosen": "...", "rejected": "..."}`（`input` 作为 prompt）
- `{"chosen": [...], "rejected": [...]}` 完整对话
- 旧格式 `{"conversations": [...], "chosen": "...", "rejected": "..."}`

`prompt-response` 中 chosen/rejected 应写字符串；如果它们是完整消息列表，请使用 `conversations` 格式（auto 会自动识别）。

转换：

```bat
uv run python scripts\convert_dataset.py --stage dpo --input data\raw\_source\pairs.jsonl
```

默认输出：`data/raw/dpo.jsonl`。

### 4.4 常用参数

| 参数 | 作用 |
|---|---|
| `--output` | 指定输出路径 |
| `--config user_config.yaml` | 指定配置文件；默认输出名从 `data.files` 读取 |
| `--limit 10000` | 最多保留多少条 |
| `--shuffle` | 打乱样本；会占用内存 |
| `--seed 42` | shuffle 随机种子 |
| `--dedupe` | 按规范化后的整条样本去重 |
| `--min-chars 20` | 过滤过短样本 |
| `--dry-run` | 只统计，不写文件 |
| `--strict` | 遇到第一条无效样本立即失败 |
| `--force` | 允许覆盖已存在的输出 |
| `--report stats.json` | 把统计信息写成 JSON |

推荐先 dry-run：

```bat
uv run python scripts\convert_dataset.py --stage sft --input sft.jsonl --dedupe --dry-run
```

确认“读取 / 选中 / 跳过”数量合理后，去掉 `--dry-run` 再正式写入。

### 4.5 转换器会做什么

- 统一角色名：`human` / `gpt` / `bot` 等映射为 `user` / `assistant`；
- 去掉消息内容首尾空白，丢弃空消息；
- 检查最后一条是否为 assistant；
- 检查 DPO 两侧 prompt 是否一致；
- 按 `--dedupe` 去重；
- 按 `--limit` 截断；
- 原子写入：先写 `.tmp`，成功后替换目标文件。

转换器**不做**：

- 不去 HTML；
- 不做 PII 识别；
- 不做语言识别；
- 不做许可证判断。

这些必须在原始数据清洗阶段完成。

---

## 五、预处理：只处理需要的阶段

完整预处理：

```bat
uv run MiniLLM-Lab prepare
```

### 没有真实数据？先用合成语料跑通全流程

```bat
uv run MiniLLM-Lab prepare --synthetic
```

会现场生成三个几百 KB 的玩具语料（写到 `data/raw/synthetic/`，不会覆盖真实数据），
然后照常预处理。语料是一个"天气播报"小世界：

| 阶段 | 内容 |
|---|---|
| pretrain | `北京 今天 晴 气温 二十 度` 这类短句的排列组合 |
| sft | `北京今天天气怎么样？` → `北京今天晴，气温二十度。` |
| dpo | 同一 prompt，信息完整的回答（chosen）对比敷衍回答（rejected） |

生成是确定性的（默认 `--synthetic-seed 42`），同样的参数永远得到同样的文件。
适合用来验证环境、跑通 `pretrain → SFT → DPO`，或给学生演示训练过程；
真实效果仍请使用完整语料。

只预处理预训练数据：

```bat
uv run MiniLLM-Lab prepare --stages pretrain
```

预处理预训练 + SFT：

```bat
uv run MiniLLM-Lab prepare --stages pretrain,sft
```

也可以写成空格分隔：

```bat
uv run MiniLLM-Lab prepare --stages pretrain sft
```

只使用本地文件、不联网：

```bat
uv run MiniLLM-Lab prepare --stages pretrain --offline
```

`--stages` 只处理并校验选中的阶段；未选中的阶段不会读取文件，也不会要求文件存在。

初始化脚本同样支持阶段选择：

```bat
setup.bat -WithData -Stages pretrain,sft
```

```bash
./setup-linux.sh --with-data --stages pretrain,sft   # Linux
./setup-macos.sh --with-data --stages pretrain,sft   # macOS
```

### 5.1 数据量档位

配置项 `training.dataset_size` 控制：

| 档位 | pretrain | sft | dpo |
|---|---|---|---|
| `miniature` | 前 10,000 条 | 前 5,000 条 | 前 1,000 条 |
| `standard` | 全量 | 全量 | 全量 |

注意：`miniature` 是**按文件顺序取前 N 条**，不是随机采样。准备小样本时，建议先在转换阶段用 `--shuffle --limit` 打乱并截取。

### 5.2 序列长度

各阶段序列长度来自配置：

```yaml
training:
  pretrain:
    seq_len: 512
  sft:
    seq_len: 512
  dpo:
    seq_len: 512
```

`prepare` 把这些值当作**上界**：每个样本按自己的实际长度存储（token 平铺 + `*_offsets.bin`
索引），padding 留到 batch 阶段按「batch 内最长」补齐，所以磁盘与算力都不浪费在 padding 上。
meta 里 `seq_len` 是这批数据里最长样本的 token 数，`configured_seq_len` 是配置上界。

训练时配置变小（`seq_len` 改小）会导致数据不可用，需要重新预处理；配置变大则可以继续用旧数据。

### 5.3 训练集 / 验证集

`prepare` 按**真正进入训练的内容**（token 序列）的 sha256 确定性划分 5% 作为验证集：

- 同一份数据重复运行，划分结果一致；
- 与文件内顺序无关；
- 重复样本（同一段内容）必然落在同一个 split，不会一半在 train、一半在 val；
- 每个阶段独立生成 `*_val_indices.bin`；
- 训练读取补集，评估读取验证集。

不需要自己提前切分训练集和验证集。

**数据指纹与恢复**：`{stage}_meta.json` 里除了形状与 tokenizer 指纹，还记录了**原始 jsonl 的 sha256**
（`source_fingerprint`）。checkpoint 的数据指纹由 meta 决定，所以：

- 换成内容不同的另一份数据重新 `prepare` 后，旧 checkpoint 的兼容性检查会失败，
  不会在旧权重上悄悄接着训新数据；
- 想连预处理产物本身也纳入指纹，把 `data.fingerprint_mode` 设为 `content`。

### 5.4 输出文件

预处理后 `data/processed/` 包含：

```text
pretrain_input_ids.bin
pretrain_labels.bin
pretrain_offsets.bin
pretrain_lengths.bin
pretrain_val_indices.bin
pretrain_meta.json

sft_input_ids.bin
sft_labels.bin
sft_offsets.bin
sft_lengths.bin
sft_val_indices.bin
sft_meta.json

dpo_chosen_input_ids.bin
dpo_chosen_labels.bin
dpo_chosen_offsets.bin
dpo_rejected_input_ids.bin
dpo_rejected_labels.bin
dpo_rejected_offsets.bin
dpo_lengths.bin
dpo_val_indices.bin
dpo_meta.json
```

`*_input_ids.bin` / `*_labels.bin` 是**平铺**的 token 流，`*_offsets.bin`（uint32，长度 count+1）
给出每条样本的区间：第 i 条 = `[offsets[i], offsets[i+1])`。这样磁盘只按有效 token 计，
padding 在 batch 阶段按 batch 内最长补齐。

这些文件是派生数据，可以随时删除后重新生成，不要提交进 Git。

---

## 六、检查与训练

预处理后先检查：

```bat
uv run MiniLLM-Lab ready --stage pretrain
```

再训练：

```bat
uv run MiniLLM-Lab train pretrain
uv run MiniLLM-Lab train sft
uv run MiniLLM-Lab train dpo
```

评估：

```bat
uv run MiniLLM-Lab evaluate pretrain --output-dir runs/evaluation
```

如果 `ready` 失败，先看它给出的 remediation，不要直接开始训练。

---

## 七、数据质量清单

准备数据时逐项确认：

- [ ] 许可证允许训练和再分发
- [ ] 已去除个人信息和敏感内容
- [ ] 已去除 HTML、导航栏、广告、乱码
- [ ] 已做近重复检测
- [ ] 已过滤超短、空文本、模板回复
- [ ] 训练集与验证集没有泄漏
- [ ] 数据语言与 tokenizer 匹配
- [ ] 记录了来源、日期、条数、清洗规则
- [ ] 保留了一份原始数据校验和

### 7.1 关于 tokenizer

项目默认使用 `llm_lab/model/` 下的 tokenizer。它决定了：

- 词表大小；
- BOS / EOS / PAD 符号；
- chat template；
- 模型 Embedding 的维度。

如果更换 tokenizer，必须同步修改模型配置的 `vocab_size`，并重新训练；只换数据、不换 tokenizer 是安全的。

### 7.2 关于评测污染

验证集由 `prepare` 从同一份数据中切分。如果你用公开评测集评估模型，要确保评测题目没有出现在训练数据中。

---

## 八、数据卡模板

建议每个数据集保留一份数据卡：

```text
数据集名称：
版本 / 日期：
来源 URL：
许可证：
原始条数：
清洗后条数：
语言：
字段映射：
去重方式：
PII 处理：
过滤规则：
训练/验证划分：
文件 SHA256：
备注：
```

数据卡可以和原始数据放在一起，但不要提交包含隐私或许可证受限内容的原文。

---

## 九、常见问题

### Q1：`prepare` 提示缺少 `data/raw/sft.jsonl`

你只准备了预训练数据，但默认会处理三个阶段。可以：

```bat
uv run MiniLLM-Lab prepare --stages pretrain
```

或确认 `data.auto_download: true` 且网络可用，让程序自动下载缺少阶段的内置语料；也可以手动补齐 SFT 文件。

### Q2：只想训练 SFT，还需要预训练数据吗

不需要。`prepare --stages sft` 只处理 SFT；但训练 SFT 通常需要一个预训练 checkpoint。

### Q3：自动下载失败

检查：

- 当前网络能否访问 ModelScope 或 Hugging Face；
- `user_config.yaml` 中 `data.auto_download` 是否为 `true`；
- 是否使用了 `--offline`；
- `data/files` 所在目录是否可写、磁盘空间是否充足。

如果设置了 `LLM_LAB_DATASET_ID`，程序会改为从该 ModelScope 数据集下载，并要求数据集内文件名与 `data.files` 一致、字段格式符合本文第二节。不匹配时请下载后用转换器处理。

### Q4：转换后样本数变少了

常见原因：

- 空文本被跳过；
- 消息角色不在支持列表；
- 最后一条不是 assistant；
- DPO 两侧 prompt 不一致；
- `--min-chars` 过滤了短样本；
- `--dedupe` 删除了重复样本。

用 `--dry-run` 查看跳过原因分布。

### Q5：`miniature` 档位数据太少或分布不均

它按文件顺序取前 N 条。转换时先打乱：

```bat
uv run python scripts\convert_dataset.py --stage sft --input sft.jsonl --shuffle --limit 5000 --seed 42
```

### Q6：可以提交 `data/raw` 吗

不建议。训练数据通常体积大、含隐私或受许可证限制。仓库已通过 `.gitignore` 忽略整个 `data/` 目录（真实语料是 GB 级，进版本库会让克隆体积失控）。

---

## 十、相关文档

- 首次运行顺序：[first-run-guide.md](first-run-guide.md)
- 常见故障：[faq.md](faq.md)
- 部署与离线模式：[deployment.md](deployment.md)
- 训练架构：[architecture.md](architecture.md)
