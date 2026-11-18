"""一次性 P0 修正：SVG 文本/数值错误 + 章节文案（可审查的精确替换）。

每条替换必须恰好命中一次，否则报错并中止（避免误改）。
"""

from __future__ import annotations

import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]

EDITS: list[tuple[str, str, str, str]] = [
    # (文件, 旧串, 新串, 说明)
    # --- softmax-crossentropy：线性归一化口径 ---
    (
        "docs/diagrams/softmax-crossentropy.svg",
        "指数让「吃」的领先被放大成 54%（而线性归一化只有 37%）",
        "指数让「吃」的领先被放大成 54%（若按带符号和做线性归一化只有 50%）",
        "线性归一化口径写清：带符号和 6.0 → 50%",
    ),
    # --- design-data：定宽 → 变长；文件大小口径 ---
    (
        "docs/diagrams/design-data.svg",
        "int32 定宽",
        "int32 变长 + offsets",
        "实现是 ragged（token 平铺 + *_offsets.bin）",
    ),
    (
        "docs/diagrams/design-data.svg",
        "同 seed 可复现；文件大小 = 4 × count × seq_len；content 指纹可查字节",
        "同 seed 可复现；文件大小 = 4 × 有效 token 总数（padding 不占空间）；content 指纹可查字节",
        "文件大小按有效 token 计，与正文 ch37 一致",
    ),
    (
        "docs/diagrams/design-data.svg",
        "padding ↓",
        "padding 40% → 5%",
        "补正文 ch37 的分桶收益数字",
    ),
    # --- design-training：四步 → 七步 ---
    (
        "docs/diagrams/design-training.svg",
        "训练内核：一圈四步，边界都在圈上",
        "训练内核：一圈七步，边界都在圈上",
        "正文 ch38 是七步",
    ),
    (
        "docs/diagrams/design-training.svg",
        "zero_grad → forward → loss → backward → clip → step",
        "zero_grad → forward → loss → backward → clip → step → zero_grad",
        "补末尾 zero_grad，凑满七步",
    ),
    # --- design-requirements：口径与遗漏项 ---
    (
        "docs/diagrams/design-requirements.svg",
        "中断恢复逐位一致",
        "中断恢复 loss 逐步一致（差值 &lt; 1e-6）",
        "需求验收是逐步一致，不是逐位一致（ch34）",
    ),
    (
        "docs/diagrams/design-requirements.svg",
        "非目标：多机 / 多租户 / 自动调参",
        "非目标：多机 / 多租户 / 云原生 / 自动调参",
        "正文 ch34 有 4 项非目标",
    ),
    (
        "docs/diagrams/design-requirements.svg",
        "用户：有 Python 基础，没搭过训练平台",
        "用户：有 Python 基础、懂一点 PyTorch，没搭过训练平台",
        "补正文 ch34 的前提",
    ),
    (
        "docs/diagrams/design-requirements.svg",
        "场景：单机 8GB，几小时三阶段",
        "场景：单机 8GB（无 GPU 时 CPU 兜底），几小时三阶段",
        "补正文 ch34 的 CPU 兜底路径",
    ),
    # --- lora-adapter：参数占比口径自相矛盾 ---
    (
        "docs/diagrams/lora-adapter.svg",
        "正文：LoRA 只训练约 0.1%-1% 的参数",
        "正文口径：r=8~16 约 0.4%-0.8%；r≥32 已超过 1%",
        "与同图 r=32→1.56%、r=64→3.13% 自洽（ch27）",
    ),
    # --- generation-loop：O(n²)→O(n) 归属错了 ---
    (
        "docs/diagrams/generation-loop.svg",
        "每步只算新 token 的 K/V，历史直接复用：显存从 O(n²) 降到 O(n)",
        "每步只算新 token 的 K/V，历史直接复用：省掉重复计算（显存 O(n²)→O(n) 是 FlashAttention 的收益）",
        "KV Cache 省计算，显存收益属 FlashAttention（ch22）",
    ),
    # --- eval-threshold（在 assets）：标题用词 ---
    (
        "docs/v1/assets/eval-threshold.svg",
        "同一个模型，阈值一挪，precision 和 recall 就互换",
        "同一个模型，阈值一挪：precision 往下、recall 往上",
        "两者是此消彼长，不是互换（ch26）",
    ),
    # --- quantization-flow：终点与反量化定位 ---
    (
        "docs/v1/assets/quantization-flow.svg",
        "用 int8 推理",
        "W4A16 推理（int8 亦可）",
        "正文 ch31 主推 W4A16",
    ),
    (
        "docs/v1/assets/quantization-flow.svg",
        "恢复近似值",
        "仅转 fp16 算子时局部反量化",
        "推理路径不解量化（ch31:127-129）",
    ),
    # --- safety-layers：补执行层、PII 移到输出层 ---
    (
        "docs/v1/assets/safety-layers.svg",
        "最小权限",
        "白名单 · 参数校验 · 人工确认",
        "补正文 ch30 的执行层六种手段",
    ),
    (
        "docs/v1/assets/safety-layers.svg",
        "注入 / PII",
        "注入 / 越权",
        "PII 脱敏发生在输出层（ch30:73）",
    ),
    (
        "docs/v1/assets/safety-layers.svg",
        "脱敏 / 引用",
        "脱敏 / 引用校验",
        "输出层职责写全",
    ),
    # --- agent-loop：盒链顺序与标题一致 ---
    (
        "docs/v1/assets/agent-loop.svg",
        "任务\n",
        "观察\n",
        "第一格应是「观察」（ch29:44-50）",
    ),
    (
        "docs/v1/assets/agent-loop.svg",
        "用户目标",
        "问题 + 历史结果 + 错误",
        "观察的对象写清",
    ),
    (
        "docs/v1/assets/agent-loop.svg",
        "规划 / 选工具",
        "决策 / 选工具",
        "与 alt/正文统一用「决策」",
    ),
    # --- 章节文案 ---
    (
        "docs/v1/content/ch37.md",
        "生产实现用的是上一节的定宽 memmap，按行直接取、不需要索引，代价是文件按槽位而不是有效 token 占空间",
        "生产实现用的是上一节的变长 memmap（ragged：token 平铺 + `*_offsets.bin`），第 i 条取 `[offsets[i], offsets[i+1])`，不需要定宽槽位",
        "正文与实现（llm_lab/data/datasets.py）对齐",
    ),
    (
        "docs/v1/content/ch7.md",
        "左：三种激活函数的导数曲线；右：每层导数只有 0.25 时，多层连乘后修正信号几乎消失",
        "上：三种激活函数的导数（Sigmoid' 峰值 0.25 / Tanh' 峰值 1 / ReLU' 在 x&gt;0 恒为 1）；下：每层导数只有 0.25 时，8 层连乘后修正信号只剩 1.5×10⁻⁵",
        "caption 方位词与版式一致，并点名图中数值",
    ),
    (
        "docs/v1/content/ch17.md",
        "左：Encoder 双向自注意力（6×6 全亮）；右：Decoder 交叉注意力（看得到全部 encoder token）",
        "左：Encoder 自注意力（6×6 全亮，双向都能看）；中：Decoder 因果自注意力（只保留下三角，token i 只能看 0..i）；右：Encoder–Decoder 交叉注意力（query 来自 decoder，key 是全部 encoder token）",
        "图是三栏，caption 必须逐栏点名",
    ),
    (
        "docs/v1/content/ch17.md",
        "每个词只能看到之前的词",
        "每个词只能看到自己和之前的词",
        "与图注「自己及左边」一致",
    ),
    (
        "docs/v1/content/ch0.md",
        'alt="十章主线与基础补强路线图"',
        'alt="46 章学习路线：10 组主线与基础补强路线图"',
        "alt 与 caption/SVG 标题统一",
    ),
    (
        "docs/v1/content/basics.md",
        'alt="反向传播：梯度从输出层一路回传到输入层"',
        'alt="前向传播与反向传播：信号向前、梯度反向"',
        "图是双向通道",
    ),
    (
        "docs/v1/content/basics.md",
        "三级跳：计数稀疏 → 连续表示 → 带记忆的循环网络",
        "七阶段：N-gram → 词向量 → FFNN LM → RNN → LSTM → 注意力 → Transformer",
        "与 model-evolution.svg 的 7 阶段一致",
    ),
    (
        "docs/v1/content/ch21.md",
        "贪心/Top-k",
        "贪心 / Temperature / Top-p",
        "本项目只实现 Temperature 与 Top-p（ch21:90）",
    ),
    (
        "docs/v1/content/ch25.md",
        "与效果、成本、延迟三个筛子",
        "与「能力还是成本 / 有没有可复现的基线 / 代价落在哪里」三个筛子",
        "三个筛子以正文 ch25:90-92 为准",
    ),
    (
        "docs/v1/content/ch25.md",
        "过一遍效果、成本、延迟三个筛子再决定要不要投入",
        "过一遍「能力还是成本 / 有没有可复现的基线 / 代价落在哪里」三个筛子，再决定要不要投入",
        "同上",
    ),
    (
        "docs/v1/content/ch27.md",
        "LoRA 只训练约 0.1%–1% 的参数",
        "LoRA 在 r=8~16 时只训练约 0.4%–0.8% 的参数（r 越大占比越高，r≥32 会超过 1%）",
        "与图内 r=32/64 的数字自洽",
    ),
    # --- demo 真 bug ---
    (
        "docs/v1/demos/tokenizer.html",
        r'text.replace(/\\s/g, "")',
        r'text.replace(/\s/g, "")',
        "正则写成了字面反斜杠+s，字符数被高估",
    ),
    (
        "docs/v1/demos/gradient.html",
        "lr≈0.5 会来回震荡",
        "lr=0.5 恰好一步落到谷底；lr>0.5 才来回震荡，lr=1 等幅，lr>1 发散",
        "L(w)=(w−3)² 下 lr=0.5 一步到谷底",
    ),
]


def main() -> int:
    failures: list[str] = []
    applied = 0
    for path, old, new, why in EDITS:
        target = ROOT / path
        if not target.is_file():
            failures.append(f"[缺失文件] {path}")
            continue
        raw = target.read_bytes()
        text = raw.decode("utf-8")
        count = text.count(old)
        if count == 0:
            failures.append(f"[未命中] {path} <- {old[:50]!r} ({why})")
            continue
        if count > 1:
            failures.append(f"[多处命中 {count}] {path} <- {old[:50]!r} ({why})")
            continue
        newline = "\r\n" if b"\r\n" in raw else "\n"
        new_text = text.replace(old, new, 1)
        normalised = new_text.replace("\r\n", "\n")
        target.write_bytes(normalised.replace("\n", newline).encode("utf-8"))
        applied += 1
        print(f"OK   {path}: {why}")

    print(f"\n应用 {applied} / {len(EDITS)} 条")
    if failures:
        print("\n失败清单：")
        for item in failures:
            print("  " + item)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
