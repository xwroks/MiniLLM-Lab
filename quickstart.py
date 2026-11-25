"""
MiniLLM-Lab 快速上手脚本 — 5 分钟跑通大模型训练完整流程。

用法：uv run python quickstart.py

流水线：文字 → Token → 向量 → Transformer → 预测下一个字 → 算误差 → 反向调参 → 重复

说明：这里刻意保留了几行手写的训练循环（AdamW + 200 步），让读者能逐行看懂
"前向 → 反向 → 更新"这三步是怎么回事。它是**教学演示**，不是生产训练入口：
正式训练请用 ``uv run MiniLLM-Lab train pretrain``，生产训练引擎在
``llm_lab/training/engine.py``。模型定义与生成引擎都直接复用生产代码
（``llm_lab.model.architecture`` / ``llm_lab.inference``），不在脚本里重写。
"""

import sys
from pathlib import Path

import torch
from transformers import AutoTokenizer

ROOT_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT_DIR))

from core.hardware import detect_hardware, resolve_device
from core.output import configure_console_output
from llm_lab.inference import GenerationEngine, GenerationRequest
from llm_lab.model.architecture import LLMConfig, LLMForCausalLM

SEQ_LEN = 128
# 固定随机源：模型初始化与生成采样都用它，教程里引用的 loss 数字才可复现。
# （不固定的话每次跑出来的曲线都不一样，读者会怀疑"是不是我哪里装错了"。）
SEED = 42


def build_training_example(tokens: list[int], seq_len: int, pad_id: int):
    """padding 到固定长度，labels 中 padding 位置设为 -100（不计算损失）。"""
    tokens = tokens[:seq_len]
    padding = seq_len - len(tokens)
    return tokens + [pad_id] * padding, tokens + [-100] * padding


def trim_repetition(text: str, max_repeat: int = 3) -> str:
    """截断连续重复的字符（小模型容易陷入句号循环）。"""
    result = []
    repeat_count = 1
    for i, ch in enumerate(text):
        if i > 0 and ch == text[i - 1]:
            repeat_count += 1
            if repeat_count > max_repeat:
                break
        else:
            repeat_count = 1
        result.append(ch)
    return "".join(result)


def main():
    configure_console_output()

    print("=" * 60)
    print("  MiniLLM-Lab 快速上手")
    print("=" * 60)
    print()
    print("5 分钟内完成：检测硬件 → 创建模型 → 训练 200 步 → 生成文本")
    print()

    # 第 1 步：检测硬件
    print("[1/4] 检测硬件...")
    profile = detect_hardware()
    for line in profile.summary_lines():
        print(f"  {line}")
    device = resolve_device(profile, "auto")
    print()

    # 第 2 步：加载 tokenizer + 创建迷你 Transformer
    print("[2/4] 加载 tokenizer 和创建模型...")
    tokenizer = AutoTokenizer.from_pretrained(str(ROOT_DIR / "llm_lab" / "model"))
    print(f"  tokenizer 词表大小: {len(tokenizer)}")

    # 必须在建模型之前播种：权重初始化吃的就是全局随机源
    torch.manual_seed(SEED)
    if torch.cuda.is_available():
        torch.cuda.manual_seed_all(SEED)

    config = LLMConfig(
        hidden_size=256,
        num_layers=4,
        num_heads=4,
        num_kv_heads=2,
        vocab_size=len(tokenizer),
        max_seq_len=SEQ_LEN,
    )
    model = LLMForCausalLM(config).to(device)

    total_params = sum(p.numel() for p in model.parameters())
    print(f"  模型参数量: {total_params / 1e6:.1f} M")
    print(f"  运行设备: {device}")
    print()

    # 第 3 步：准备数据 + 训练 200 步
    print("[3/4] 准备数据并训练 200 步...")

    dummy_texts = [
        "你好，很高兴认识你。",
        "今天天气真好，适合出去散步。",
        "人工智能正在改变世界。",
        "学习新东西是一件有趣的事。",
        "模型通过训练学会了语言规律。",
        "深度学习让计算机变得更聪明。",
        "从数据中学习是 AI 的核心。",
        "训练过程就是不断调整参数。",
        "大模型由很多层神经网络组成。",
        "预测下一个词是语言模型的基本任务。",
    ]
    encoded_data = [tokenizer.encode(t, add_special_tokens=False)[:SEQ_LEN] for t in dummy_texts]
    print(f"  准备了 {len(dummy_texts)} 条训练数据")
    print()

    optimizer = torch.optim.AdamW(model.parameters(), lr=5e-4)
    model.train()
    pad_id = tokenizer.pad_token_id or 0

    print("  训练中（loss 从大变小）：")
    for step in range(200):
        tokens = encoded_data[step % len(encoded_data)]
        input_ids, label_ids = build_training_example(tokens, SEQ_LEN, pad_id)
        input_tensor = torch.tensor([input_ids], dtype=torch.long).to(device)
        labels = torch.tensor([label_ids], dtype=torch.long).to(device)

        # 前向：预测下一个字，算 loss；反向：梯度下降调参
        outputs = model(input_tensor, labels=labels)
        loss = outputs["loss"]
        optimizer.zero_grad()
        loss.backward()
        optimizer.step()

        if (step + 1) % 40 == 0:
            print(f"    Step {step + 1:3d}/200 | Loss: {loss.item():.4f}")

    print()
    print(f"  训练完成！最终 Loss: {loss.item():.4f}")
    print()

    # 第 4 步：生成文本
    print("[4/4] 生成文本...")
    print()

    model.eval()
    prompt = "人工智能"
    prompt_tokens = tokenizer.encode(prompt, add_special_tokens=False)
    print(f"  开头: {prompt}")
    print("  续写: ", end="", flush=True)

    with torch.no_grad():
        result = GenerationEngine(model, tokenizer).generate(
            GenerationRequest(
                input_ids=prompt_tokens,
                max_tokens=20,
                temperature=0.5,
                top_p=0.9,
                seed=SEED,
            )
        )

    # 过滤控制字符，截断重复循环
    generated = "".join(c for c in result.text if ord(c) >= 32 or c in "\n\t")
    generated = trim_repetition(generated.replace("\n", " "))
    print(generated[:80])
    print()

    # 总结
    print("=" * 60)
    print("  恭喜！你跑通了整个流程！")
    print("=" * 60)
    print()
    print("这就是大模型训练的完整流水线，虽然模型很小、文本不太通顺，")
    print("但原理和 GPT、Claude 等大模型是一样的。")
    print()
    print("下一步：")
    print("  1. 打开 docs/v2/site/index.html（或先读 docs/v2/content/ch0.md）系统学习")
    print("  2. 依次跑 labs/01 ~ labs/04 理解每个组件")
    print("  3. 跑 experiments/ 看性能优化对比")
    print()


if __name__ == "__main__":
    main()
