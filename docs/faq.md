# 常见问题 FAQ

> 🌐 语言 / Language: **简体中文** · [English](faq.en.md)

正式训练前优先执行 `uv run MiniLLM-Lab ready --stage pretrain`；它会同时检查 CUDA、磁盘、数据和阶段依赖。Windows/Linux/macOS 一键部署与离线恢复见 `docs/deployment.md`。

## 训练控制台无法连接或按钮不可用

确认终端中的 `MiniLLM-Lab console` 仍在运行，并使用该次启动打印的新 URL。控制台只接受回环 Host、可信 Origin 和当前会话 token；WebSocket 断开时所有破坏性任务操作会禁用。NVML/GPU 遥测不可用不影响训练，可在“系统监控”查看具体能力状态。

---

## ❌ 问题 1：OOM（显存不足）

**症状：** 训练时报 `CUDA out of memory`

**先说结论：默认配置下一般不用手动处理。** 程序启动时会：
1. 探测你的真实 GPU（显存、是否支持 bf16/TF32/Flash 注意力）；
2. 理论估算一个 micro batch；
3. 若 `auto_tune: true`，训练前再用**真实前向+反向逐级试探**，测出不 OOM 的最大 batch；
4. 训练中万一仍 OOM，会把前向 compute chunk 减半、回滚到最近 checkpoint 并重试；逻辑 micro batch 与梯度累积组保持不变（最多 3 次）。

**如果自动机制仍然 OOM，按顺序手动处理：**

1. **确认自动开关没被关掉**：`user_config.yaml` 里 `auto_tune: true`、
   `precision: "auto"`、`gradient_checkpointing: "auto"`、
   `hardware.memory_safety.on_oom: "auto_reduce"`。

2. **降低模型大小**：把 `size_preset` 从 `small` 改成 `tiny`。

3. **手动压低 micro batch**：在对应阶段写 `micro_batch_size: 2`（甚至 1）。
   不用担心 batch 变小影响效果——程序会用**梯度累积**自动把等效 batch 凑到
   `target_effective_batch_size`（默认 32）。

4. **强制开启梯度检查点**：`gradient_checkpointing: true`（用约 15~25% 的时间换大量显存）。

5. **手动封顶显存**：把 `vram_limit_gb` 设成比物理显存更小的值（如 6/4 GB），
   给桌面/其他程序留余量。

6. **降低数据量 / 序列长度**：确认 `dataset_size: miniature`，或调小各阶段 `seq_len`。

> 想直观看到每项优化省多少显存、快多少，跑
> `uv run python experiments/02_performance_optimization.py`。

---

## ❌ 问题 2：CUDA 不可用（程序提示正在用 CPU）

**症状：** 启动时出现醒目的 `⚠️ GPU 不可用，本次将使用【CPU】运行` 多行警告，
或 `check_env.py` 显示未检测到 GPU。

**设备策略：** 本项目 **GPU 优先**；检测不到可用 CUDA 时会**回退 CPU + fp32** 保证流程仍能跑通，
但 CPU 训练大模型非常慢，只建议用于跑通概念 / 调试代码（所以会用醒目横幅提示你）。

**原因：** 通常是没有 NVIDIA 独显 / 驱动太旧，或装成了 CPU 版 PyTorch。

> **macOS（Apple Silicon）用户**：macOS 版 PyTorch 不提供 CUDA，`uv sync` 安装的就是 CPU 轮子，
> 出现 CPU 警告属预期行为；需要 GPU 训练请改用 Linux/Windows + NVIDIA GPU。

**解决方案（推荐，一键）：**

项目已在 `pyproject.toml` 把 PyTorch 固定到 **CUDA 12.8（cu128）** 源，直接同步即可装对版本：

```text
uv sync
```

同步后用下面命令确认，应输出 GPU 版版本号、`True` 和你的 GPU 型号：

```text
uv run python -c "import torch; print(torch.__version__, torch.cuda.is_available(), torch.cuda.get_device_name(0) if torch.cuda.is_available() else 'N/A')"
```

**注意：**
- **RTX 50 系（Blackwell，sm_120）必须用 cu128 且 PyTorch >= 2.7**；旧的 cu121 / cu118 wheel 不支持 sm_120。
- cu128 wheel 自带 CUDA 运行时库，**不需要**本机单独安装完整 CUDA Toolkit，但需要足够新的 NVIDIA 驱动（支持 CUDA 12.8，约 570 或更高）。
- 用 `nvidia-smi` 可查看显卡型号与驱动支持的最高 CUDA 版本。
- 若确实没有 NVIDIA 独显，仍可在 CPU 上跑 `labs/`、`quickstart.py` 等小规模概念实验（训练三阶段会很慢）。

---

## ❌ 问题 3：数据准备失败

**症状：** 运行 `MiniLLM-Lab prepare` 或 `setup.bat -WithData` 时提示缺少数据文件。

**原因：** 未设置数据源，或网络下载失败。

**解决方案：**

1. **使用本地数据（推荐）**
   把 `pretrain.jsonl`、`sft.jsonl`、`dpo.jsonl` 放到 `data/raw/`。
   文件名和目录可在 `user_config.yaml` 的 `data` 段修改。
   如果手头是其他格式，先用转换器：

   ```bat
   uv run python scripts\convert_dataset.py --stage pretrain --input corpus.jsonl
   ```

2. **只准备需要的阶段**
   只训练预训练时：

   ```bat
   uv run MiniLLM-Lab prepare --stages pretrain
   ```

3. **自动下载内置语料**
   保持 `data.auto_download: true`，执行 `MiniLLM-Lab prepare`（或直接 `train`）时，如果 `data/raw/` 缺少语料，会自动测试 ModelScope 与 Hugging Face 的速度并从更快站点下载。也可设置 `LLM_LAB_DATASET_ID` 覆盖为自定义 ModelScope 数据集。

4. **检查网络和文件名**
   默认文件名是 `data/raw/pretrain.jsonl`、`sft.jsonl`、`dpo.jsonl`；改了名字或目录时，要同步修改 `user_config.yaml` 的 `data.raw_dir` 和 `data.files`，而不是去改 `prepare.py`。

完整格式和转换说明见 [data-guide.md](data-guide.md)。

---

## ❌ 问题 4：Loss 不下降

**症状：** 训练了很久，loss 一直很高不下降

**可能原因：**

1. **学习率太小**：
   - 检查 `learning_rate` 是不是太小（< 1e-5）
   - 试试改成 5e-4

2. **数据没加载对**：
   - 检查数据文件是否存在
   - 检查数据集大小是不是正常

3. **训练步数太少**：
   - 预训练需要足够的步数才能看到效果
   - 教学阶段用 `miniature` 数据，训练 3 个 epoch 应该能看到 loss 下降

4. **检查 loss 值是否正常**：
   - 初始 loss 应该在 5-10 左右（ln(vocab_size)）
   - 如果初始 loss 就很高，说明数据或模型有问题

---

## ❌ 问题 5：生成的文本是乱码

**症状：** 训练完生成的文本是乱码

**原因：** 这是正常的！

**解释：**
- 预训练阶段的模型只会"续写"，不会"对话"
- SFT 阶段的模型才会学会对话格式
- 教学阶段用的数据量很小（1 万条），模型效果不会太好

**解决方案：**
- 继续跑 SFT
- 用更多数据训练
- 这是正常现象，不用慌

---

## ❌ 问题 6：Python 版本太低

**症状：** 运行时报错说 Python 版本不够

**解决方案：**
- 安装 Python 3.10–3.14（默认 3.12）
- 下载地址：https://www.python.org/downloads/

---

## ❌ 问题 7：uv 命令找不到

**症状：** 运行 `uv run` 或 Windows 的 `setup.bat` 时报错

**解决方案：**
```text
pip install uv
```

也可以从 <https://astral.sh/uv> 安装官方独立版本。Windows 批处理脚本（`setup.bat` 等）不会自动安装 uv，装好一次即可；Linux 的 `setup-linux.sh` 与 macOS 的 `setup-macos.sh` 会自动安装。

---

## ❌ 问题 8：Windows 下 DataLoader 多进程报错

**症状：** 训练时报多进程相关的错误

**解决方案：**
- 代码里已经把 `num_workers=0` 了
- 如果你改成了其他值，改回 0
- Windows 上多进程 DataLoader 容易出问题
- 程序会把当前终端无法编码的状态符号安全替换，GBK 控制台不会再因 emoji 中断；
  若希望完整显示中文与符号，可设置 `PYTHONUTF8=1`。

---

## ❌ 问题 9：Checkpoint 加载失败

**症状：** 训练 SFT 时报找不到上游 pretrain checkpoint

**解决方案：**
- 先完成预训练：`uv run MiniLLM-Lab train pretrain`（教学入口 `uv run python -m pipeline.train.pretrain` 等价）
- 确认 `checkpoints/pretrain_best.pth` 存在（统一 CLI 保存的阶段终点权重）
- 如果改过配置/数据/tokenizer，checkpoint 指纹不匹配会被拒绝；按提示重新训练该阶段

---

## ❌ 问题 10：显存一直很高，即使 batch size 很小

**原因：** PyTorch 的显存缓存机制

**解释：**
- PyTorch 会缓存显存，不会立刻释放
- 这是正常的，不是泄漏
- 实际占用没那么高

**解决方案：**
- 不用管，这是正常现象
- 如果真的 OOM，按问题 1 的解决方案处理

---

## ❌ 问题 11：我有 12/16/24GB 的大显存，怎么让它跑得更快？

**默认就会自动用满，无需手动改。** `vram_limit_gb: null` 时，程序按物理显存的约 92%
作为预算，自动放大 micro batch、优先 bf16、显存充裕时关闭梯度检查点（检查点会变慢）。

想进一步压榨性能，可以：
- 确认 `precision: "auto"`（新卡会选 bf16，比 fp32 快且省一半激活显存）
- 保持 `auto_tune: true`，让它实测出更大的 batch
- 换更大的模型档位：`size_preset: standard`
- 跑 `check_env.py` 查看识别到的 GPU 能力（bf16 / TF32 / Flash 注意力 / fused AdamW）

> 8GB 只是保底基线，不是上限；目标是在你这张卡上取得"显存—速度—效果"的综合最优。

---

## ❌ 问题 12：bf16 / fp16 / fp32 是什么？梯度累积又是什么？

- **fp32**：传统 32 位浮点，最稳但最占显存、最慢。
- **bf16 / fp16**：16 位"混合精度"，前向激活只用 2 字节（显存减半；张量核通常更快，以实测为准），
  而权重和优化器状态仍保留 fp32，所以精度几乎不受影响。
  - **bf16**：动态范围大、训练稳，**不需要梯度缩放**，新卡（Ampere 及以后）首选；
  - **fp16**：老卡的回退选项，需要配合 `GradScaler` 防止下溢，代码已自动处理。
  - `precision: "auto"` 会按 GPU 能力自动选，CPU 则固定 fp32。
- **梯度累积（gradient accumulation）**：显存只够放小 micro batch 时，连续做若干次
  前向+反向、把梯度累加起来再更新一次参数。这样"小批"也能得到"大批"的稳定梯度：
  `等效 batch = micro_batch_size × 累积步数`，程序会自动把它凑到
  `target_effective_batch_size` 附近（向上取整，实际值可能略超目标）。
  严格地说，token 归约下累积组是"各 micro-batch 有效 token 均值的平均"，
  与真正合并成一个大 batch 的全局 token 加权平均在有效 token 数不等时略有差异。
- **梯度检查点**：不保存全部中间激活，反向时按需重算，用约 15~25% 的额外时间换大量显存。

这些开关的实际收益，跑 `experiments/02_performance_optimization.py` 就能逐项看到。

---

## ❌ 问题 13：API 为什么返回 422、400 或生成被截断？

- `422` 表示请求结构不合法，例如空消息、未知角色或采样参数越界；客户端携带的未支持可选字段（如 `frequency_penalty`）会被忽略，不会因此报错。
- `400` 表示结构正确但上下文无法放入模型容量；系统只会按完整消息删除较早历史，绝不截断角色标记。
- `finish_reason=length` 表示达到 `max_tokens` 或模型上下文上限；`stop` 表示命中 EOS 或停止字符串。
- SSE 客户端断开后，服务会关闭生成迭代器并释放唯一生成槽位。

服务没有认证功能，除非前面有可信反向代理，否则不要把监听地址改为 `0.0.0.0`。

## ❌ 问题 14：三个资源 profile 怎么选？

- `minimal`：优先低峰值，建议 4GB 目标流程或后台运行；默认启用梯度检查点。
- `balanced`：6–8GB 目标流程，速度与容量折中。
- `throughput`：显存较充足时减少重算并放大校准上限。

这些是策略档位而不是硬件保证。先运行 `MiniLLM-Lab doctor`，再用
`MiniLLM-Lab benchmark --profile minimal` 实测本机。配置中的非 `auto` 值优先级最高。

## ❌ 问题 15：DPO 为什么第一次慢、之后显存更低？

`reference_mode: auto` 会在第一次运行时计算冻结参考模型的 chosen/rejected log-prob，
并以 checkpoint、数据、tokenizer 和长度指纹绑定缓存。缓存完整后，训练不再常驻参考模型。
如果构建被中断，`building` 缓存不会被读取，下次会安全重建。

## 📞 还有其他问题？

1. 检查你是不是按 `docs/guide.md` 的步骤来的
2. 把错误信息复制下来，搜索一下
3. 查看 GitHub issues

---

祝你学习顺利！🎉
