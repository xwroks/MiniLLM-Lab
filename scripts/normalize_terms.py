"""One-off / repeatable prose normalization for V1 Chinese chapters.

The source of truth for canonical terms is ``docs/v1/data/glossary.json``.
This script only touches reader-facing Markdown text and leaves fenced code,
inline code, ``<pre>``, ``<code>``, ``<script>``, and ``<style>`` blocks intact.
"""

from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CONTENT = ROOT / "docs" / "v1" / "content"

PROTECTED = re.compile(
    r"```.*?```|`[^`\n]+`|<pre\b.*?</pre>|<code\b.*?</code>|<script\b.*?</script>|<style\b.*?</style>",
    re.S | re.I,
)

# Longest / most specific forms must run before their shorter generic forms.
REPLACEMENTS: list[tuple[str, str]] = [
    ("多头自注意力", "Multi-Head Attention"),
    ("多头注意力", "Multi-Head Attention"),
    ("自注意力机制", "Self-Attention"),
    ("自注意力", "Self-Attention"),
    ("注意力机制", "Attention"),
    ("注意力", "Attention"),
    ("因果掩码", "Causal Mask"),
    ("残差连接", "Residual Connection"),
    ("层归一化", "LayerNorm"),
    ("旋转位置编码", "RoPE"),
    ("位置编码", "Positional Encoding"),
    ("前馈神经网络", "FFN"),
    ("前馈网络", "FFN"),
    ("编码器", "Encoder"),
    ("解码器", "Decoder"),
    ("上下文窗口", "Context Window"),
    ("上下文长度", "Context Window"),
    ("位置外推", "Position Extrapolation"),
    ("滑窗注意力", "Sliding Window Attention"),
    ("分组查询注意力", "GQA"),
    ("键值缓存", "KV Cache"),
    ("KV 缓存", "KV Cache"),
    ("词元", "Token"),
    ("分词器", "Tokenizer"),
    ("词表", "Vocabulary"),
    ("字节对编码", "BPE"),
    ("特殊 token", "Special Token"),
    ("特殊 Token", "Special Token"),
    ("特殊token", "Special Token"),
    ("对话模板", "Chat Template"),
    ("词向量", "Embedding"),
    ("混合精度", "Mixed Precision"),
    ("梯度检查点", "Gradient Checkpointing"),
    ("梯度累积", "Gradient Accumulation"),
    ("梯度裁剪", "Gradient Clipping"),
    ("梯度下降", "Gradient Descent"),
    ("反向传播", "Backpropagation"),
    ("计算图", "Computation Graph"),
    ("学习率调度", "Learning Rate 调度"),
    ("学习率", "Learning Rate"),
    ("梯度爆炸", "Gradient 爆炸"),
    ("梯度消失", "Gradient 消失"),
    ("梯度", "Gradient"),
    ("权重衰减", "Weight Decay"),
    ("激活函数", "Activation Function"),
    ("全连接层", "Fully Connected Layer"),
    ("过拟合", "Overfitting"),
    ("正则化", "Regularization"),
    ("均方误差", "MSE"),
    ("交叉熵损失", "Cross-Entropy Loss"),
    ("交叉熵", "Cross-Entropy"),
    ("损失函数", "Loss 函数"),
    ("训练损失", "训练 Loss"),
    ("验证损失", "验证 Loss"),
    ("损失值", "Loss"),
    ("损失曲线", "Loss 曲线"),
    ("损失", "Loss"),
    ("困惑度", "Perplexity"),
    ("监督微调", "SFT"),
    ("指令微调", "SFT"),
    ("微调", "Fine-tuning"),
    ("预训练", "Pretraining"),
    ("偏好对齐", "Alignment"),
    ("安全对齐", "Alignment"),
    ("奖励模型", "Reward Model"),
    ("偏好对", "Preference Pair"),
    ("知识蒸馏", "Distillation"),
    ("蒸馏", "Distillation"),
    ("规模定律", "Scaling Law"),
    ("缩放定律", "Scaling Law"),
    ("断点恢复", "Resume"),
    ("恢复训练", "Resume"),
    ("检查点", "Checkpoint"),
    ("优化器", "Optimizer"),
    ("预热", "Warmup"),
    ("批次", "Batch"),
    ("批大小", "Batch 大小"),
    ("量化低秩适配", "QLoRA"),
    ("低秩适配", "LoRA"),
    ("量化 LoRA", "QLoRA"),
    ("混合专家架构", "MoE"),
    ("混合专家", "MoE"),
    ("路由器", "Router"),
    ("量化误差", "Quantization Error"),
    ("反量化", "Dequantization"),
    ("缩放因子", "Scale"),
    ("4bit 量化", "4bit Quantization"),
    ("量化方案", "Quantization 方案"),
    ("量化后", "Quantization 后"),
    ("量化时", "Quantization 时"),
    ("量化会", "Quantization 会"),
    ("量化是", "Quantization 是"),
    ("量化不", "Quantization 不"),
    ("量化用", "Quantization 用"),
    ("量化能", "Quantization 能"),
    ("首 token 延迟", "TTFT"),
    ("首 Token 延迟", "TTFT"),
    ("每输出 token 时间", "TPOT"),
    ("每输出 Token 时间", "TPOT"),
    ("推测解码", "Speculative Decoding"),
    ("流式输出", "Streaming 输出"),
    ("流式返回", "Streaming 返回"),
    ("流式", "Streaming"),
    ("限流", "Rate Limit"),
    ("健康检查", "Health Check"),
    ("控制面", "Control Plane"),
    ("OpenAI 兼容", "OpenAI-compatible"),
    ("吞吐量", "Throughput"),
    ("延迟", "Latency"),
    ("数据清洗", "Data Cleaning"),
    ("去重", "Deduplication"),
    ("数据配比", "Data Mixture"),
    ("数据管线", "Data Pipeline"),
    ("数据污染", "Data Contamination"),
    ("基准测试", "Benchmark"),
    ("精确率", "Precision"),
    ("召回率", "Recall"),
    ("混淆矩阵", "Confusion Matrix"),
    ("原子写", "Atomic Write"),
    ("持续集成", "CI"),
    ("发布门禁", "Release Gate"),
    ("质量门禁", "Release Gate"),
    ("退出码", "Exit Code"),
    ("内存映射", "Memmap"),
    ("检索增强生成", "RAG"),
    ("向量检索", "Vector Retrieval"),
    ("切块", "Chunking"),
    ("智能体", "Agent"),
    ("工具 Schema", "Tool Schema"),
    ("工具调用", "Tool Calling"),
    ("状态机", "State Machine"),
    ("提示注入", "Prompt Injection"),
    ("红队测试", "Red Teaming"),
    ("红队", "Red Teaming"),
    ("护栏", "Guardrail"),
    ("幻觉", "Hallucination"),
    ("多模态", "Multimodal"),
    ("回滚", "Rollback"),
    ("命令行入口", "CLI Entrypoint"),
    ("最小可运行", "Minimum Runnable"),
    ("验收标准", "Acceptance Criteria"),
]

CHAPTER_REPLACEMENTS: dict[str, list[tuple[str, str]]] = {
    "ch18b": [
        ("对齐、安全", "Alignment、安全"),
        ("不保证对齐", "不保证 Alignment"),
        ("量化", "Quantization"),
    ],
    "ch20": [
        ("对齐算法谱系", "Alignment 算法谱系"),
        ("对齐的目标", "Alignment 的目标"),
        ("对齐的量", "Alignment 的量"),
    ],
    "ch22": [("校准", "Calibration"), ("量化", "Quantization")],
    "ch23": [("专家", "Expert")],
    "ch24": [
        ("专家", "Expert"),
        ("对齐人类偏好", "Alignment 人类偏好"),
        ("对齐、安全", "Alignment、安全"),
    ],
    "ch25": [
        ("校准", "Calibration"),
        ("量化", "Quantization"),
        ("对齐与安全", "Alignment 与安全"),
        ("对齐数据", "Alignment 数据"),
        ("跨模态对齐", "跨模态 Alignment"),
        ("安全对齐", "Alignment"),
        ("首 token 延迟", "TTFT"),
    ],
    "ch27": [("双重量化", "Double Quantization"), ("量化", "Quantization")],
    "ch28": [
        ("重排", "Rerank"),
        ("召回", "Retrieval"),
        ("引用对齐", "Citation 校验"),
        ("引用", "Citation"),
        ("量化", "Quantization"),
    ],
    "ch30": [("对齐", "Alignment")],
    "ch31": [("校准", "Calibration"), ("零点", "Zero Point"), ("量化", "Quantization")],
    "ch32": [("量化", "Quantization")],
    "ch33": [("重排", "Rerank"), ("召回", "Retrieval"), ("引用", "Citation")],
    "ch34": [
        ("需求", "Requirement"),
        ("范围", "Scope"),
        ("架构", "Architecture"),
        ("接口", "Interface"),
    ],
    "ch35": [
        ("架构", "Architecture"),
        ("分层", "Layering"),
        ("耦合", "Coupling"),
        ("接口", "Interface"),
    ],
    "ch36": [("配置", "Configuration")],
    "ch37": [("配置", "Configuration")],
    "ch39": [("配置", "Configuration")],
    "ch43": [("版本管理", "Versioning")],
}

# Existing lower-case prose names should match the canonical display form.
CASE_REPLACEMENTS: list[tuple[re.Pattern[str], str]] = [
    (re.compile(r"(?<![A-Za-z0-9_./-])tokenizer(?![A-Za-z0-9_./-])", re.I), "Tokenizer"),
    (re.compile(r"(?<![A-Za-z0-9_./-])token(?![A-Za-z0-9_./-])", re.I), "Token"),
    (re.compile(r"(?<![A-Za-z0-9_./-])embedding(?![A-Za-z0-9_./-])", re.I), "Embedding"),
    (re.compile(r"(?<![A-Za-z0-9_./-])transformer(?![A-Za-z0-9_./-])", re.I), "Transformer"),
    (re.compile(r"(?<![A-Za-z0-9_./-])loss(?![A-Za-z0-9_./-])", re.I), "Loss"),
    (re.compile(r"(?<![A-Za-z0-9_./-])softmax(?![A-Za-z0-9_./-])", re.I), "Softmax"),
    (re.compile(r"(?<![A-Za-z0-9_./-])logits(?![A-Za-z0-9_./-])", re.I), "Logits"),
    (re.compile(r"(?<![A-Za-z0-9_./-])perplexity(?![A-Za-z0-9_./-])", re.I), "Perplexity"),
    (re.compile(r"(?<![A-Za-z0-9_./-])qlora(?![A-Za-z0-9_./-])", re.I), "QLoRA"),
    (re.compile(r"(?<![A-Za-z0-9_./-])lora(?![A-Za-z0-9_./-])", re.I), "LoRA"),
    (re.compile(r"(?<![A-Za-z0-9_./-])moe(?![A-Za-z0-9_./-])", re.I), "MoE"),
    (re.compile(r"(?<![A-Za-z0-9_./-])dropout(?![A-Za-z0-9_./-])", re.I), "Dropout"),
]

TITLE_OVERRIDES: dict[str, str] = {
    "ch4": "Gradient Descent",
    "ch5": "Cross-Entropy",
    "ch7": "Activation 函数",
    "ch8": "Loss 函数",
    "ch10b": "Token 与Tokenizer",
    "ch12": "Embedding 与词向量",
    "ch12b": "FFN 语言模型",
    "ch14": "Attention 机制",
    "ch16": "Tokenizer 与 BPE",
    "ch17": "Encoder/Decoder",
    "ch18": "Pretraining",
    "ch19": "SFT 监督微调",
    "ch20": "DPO 与 Alignment",
    "ch23": "MoE 与蒸馏",
    "ch26": "评估与 Benchmark",
    "ch27": "LoRA 与 QLoRA",
    "ch28": "RAG 与 Retrieval",
    "ch29": "Agent 与 Tools",
    "ch30": "安全与 Alignment",
    "ch31": "Quantization 与推理",
    "ch32": "Context Window",
    "ch35": "Architecture 与分层",
    "ch37": "Data Pipeline",
    "ch41": "Inference 服务",
}


def transform_segment(segment: str, chapter_id: str) -> str:
    pairs = list(REPLACEMENTS) + CHAPTER_REPLACEMENTS.get(chapter_id, [])
    for old, new in pairs:
        segment = segment.replace(old, new)
    for pattern, replacement in CASE_REPLACEMENTS:
        segment = pattern.sub(replacement, segment)
    return segment


def normalize_text(text: str, chapter_id: str) -> str:
    out: list[str] = []
    cursor = 0
    for match in PROTECTED.finditer(text):
        if match.start() > cursor:
            out.append(transform_segment(text[cursor : match.start()], chapter_id))
        out.append(match.group(0))
        cursor = match.end()
    if cursor < len(text):
        out.append(transform_segment(text[cursor:], chapter_id))
    return "".join(out)


def main() -> None:
    for path in sorted(CONTENT.glob("*.md")):
        chapter_id = path.stem
        text = path.read_text(encoding="utf-8")
        text = normalize_text(text, chapter_id)
        title = TITLE_OVERRIDES.get(chapter_id)
        if title:
            text, count = re.subn(r"(?m)^title:\s*.*$", f"title: {title}", text, count=1)
            assert count == 1, chapter_id
        path.write_text(text, encoding="utf-8", newline="\n")
        print(f"normalized {chapter_id}")


if __name__ == "__main__":
    main()
