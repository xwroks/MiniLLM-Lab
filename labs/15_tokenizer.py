"""
Lab 15: Tokenizer——模型眼里的字

实验目标：
- 理解"token"是大模型和文字的接口
- 看到中文句子怎么被切成 token
- 看到每个 token 对应一个数字 id
- 理解编码（文字 -> id）和解码（id -> 文字）

用法：
    uv run python labs/15_tokenizer.py
"""

from _common import ROOT_DIR, banner, configure_console_output, expect, key_points, next_step
from transformers import AutoTokenizer


def main():
    configure_console_output()
    banner("Lab 15: Tokenizer——模型眼里的字")
    print("大模型不直接处理文字，而是处理数字。")
    print("Tokenizer 就是把文字变成数字的工具。")
    print()

    # 加载 tokenizer
    print("[1] 加载 tokenizer...")
    tokenizer_path = ROOT_DIR / "llm_lab" / "model"
    tokenizer = AutoTokenizer.from_pretrained(str(tokenizer_path))
    print("  ✅ tokenizer 加载完成")
    print(f"  词表大小: {len(tokenizer)}")
    print()

    # 测试编码和解码
    test_sentences = [
        "你好，很高兴认识你。",
        "人工智能正在改变世界。",
        "今天天气真好！",
    ]

    print("[2] 看看这些句子怎么被编码成数字：")
    print()

    for sentence in test_sentences:
        print(f"  原文: {sentence}")

        # 编码：文字 -> token id
        token_ids = tokenizer(sentence, add_special_tokens=False).input_ids
        pieces = [tokenizer.decode([token_id]) for token_id in token_ids]
        print(f"  字符数: {len(sentence)}")
        print(f"  Token ID: {token_ids}")
        print(f"  Token 数量: {len(token_ids)}")
        print(f"  切分: {' / '.join(pieces)}")

        # 解码：token id -> 文字（验证可逆）
        decoded = tokenizer.decode(token_ids)
        print(f"  解码回来: {decoded}")
        print()

    # 试一试：同一句话，不同长度
    print("[3] 试一试：改变句子长度，看 token 数量怎么变")
    print()

    short = "你好"
    long_text = "今天天气真好，我想去公园散步，看看花，晒晒太阳，喝杯咖啡，享受美好的下午时光。"

    short_ids = tokenizer(short, add_special_tokens=False).input_ids
    long_ids = tokenizer(long_text, add_special_tokens=False).input_ids

    print(f"  短句: '{short}' -> {len(short_ids)} 个 token")
    print(f"  长句: '{long_text[:20]}...' -> {len(long_ids)} 个 token")
    print()

    # 特殊 token
    print("[4] 认识特殊 token：")
    print()
    special_tokens = {
        "BOS (开始符)": tokenizer.bos_token_id,
        "EOS (结束符)": tokenizer.eos_token_id,
        "PAD (填充符)": tokenizer.pad_token_id,
    }
    for name, token_id in special_tokens.items():
        print(f"  {name}: id = {token_id}")
    print()

    # 自检
    expect(
        [
            "每个句子被编码成了一串数字 id",
            "解码后能还原成原来的中文",
            "句子越长，token 数量越多",
            "有 BOS/EOS/PAD 等特殊 token",
        ]
    )
    key_points(
        [
            "大模型眼里，文字就是一串数字 id",
            "Token 是模型和文字之间的桥梁",
            "编码 = 文字变数字，解码 = 数字变文字",
        ]
    )
    print()
    next_step("跑 labs/16_encoder_decoder.py，理解编码器和解码器的区别")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """往 `test_sentences` 里加一句中英混合文本"""
EXPECT = """同一句话的 token 数随切分方式变化"""
