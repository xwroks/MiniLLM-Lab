"""
Lab 04: 概率与交叉熵——模型输出为什么叫"概率"

实验目标：
- 理解模型输出的是每个词的概率分布
- 学会 Softmax：把任意分数变成加起来等于 1 的概率
- 理解交叉熵损失：怎么衡量"预测概率"和"正确答案"的差距
- 用完整的数值例子走一遍

用法：
    uv run python labs/04_probability.py
"""

import torch
import torch.nn.functional as F
from _common import banner, check, configure_console_output, expect, key_points, next_step


def main():
    configure_console_output()
    banner("Lab 04: 概率与交叉熵")
    print("大模型预测下一个词时，输出的不是「一个词」，")
    print("而是词表里每个词的概率。概率最高的那个，就是模型的预测。")
    print()

    # [1] 模型输出是什么
    print("[1] 模型输出：每个词一个分数")
    print()
    # 假设词表只有 5 个词：我、你、他、吃、喝
    vocab = ["我", "你", "他", "吃", "喝"]
    logits = torch.tensor([2.5, 1.0, 0.5, 3.0, -1.0])  # 模型原始输出（logits）
    print(f"  词表: {vocab}")
    print(f"  模型输出分数: {logits.tolist()}")
    print()
    print("  这些分数叫 logits，可以是任意大小，加起来不等于 1。")
    print("  我们需要把它们变成概率。")
    print()

    # [2] Softmax
    print("[2] Softmax：把分数变成概率")
    print()
    probs = F.softmax(logits, dim=0)
    print(f"  Softmax 后概率: {[f'{p:.4f}' for p in probs.tolist()]}")
    print(f"  概率之和: {probs.sum().item():.4f}（等于 1）")
    print()
    print(f"  概率最高的词: 「{vocab[probs.argmax().item()]}」（概率 {probs.max().item():.2%}）")
    print()
    print("  Softmax 公式：每个分数取指数，再除以所有指数之和。")
    print("  直觉：分数高的词概率大，分数低的词概率小，但都有机会。")
    print()

    # [3] 手算 Softmax
    print("[3] 手算验证 Softmax")
    print()
    exp_logits = torch.exp(logits)
    sum_exp = exp_logits.sum()
    manual_probs = exp_logits / sum_exp
    print(f"  每个分数取指数: {[f'{e:.4f}' for e in exp_logits.tolist()]}")
    print(f"  指数之和: {sum_exp:.4f}")
    print(f"  第一个词的概率 = {exp_logits[0]:.4f} / {sum_exp:.4f} = {manual_probs[0]:.4f}")
    print()

    # [4] 交叉熵损失
    print("[4] 交叉熵损失：衡量预测得有多准")
    print()
    print("  假设正确答案是「吃」（索引 3）。")
    print("  模型给「吃」的概率越高，损失越小；概率越低，损失越大。")
    print()
    target = torch.tensor(3)  # "吃"的索引
    loss = F.cross_entropy(logits.unsqueeze(0), target.unsqueeze(0))
    print(f"  正确答案: 「{vocab[target.item()]}」（索引 {target.item()}）")
    print(f"  模型给它的概率: {probs[target].item():.4f}")
    print(f"  交叉熵损失: {loss.item():.4f}")
    print()

    # [5] 手算交叉熵
    print("[5] 手算交叉熵")
    print()
    import math

    correct_prob = probs[target].item()
    manual_loss = -math.log(correct_prob)
    print("  交叉熵 = -log(正确答案的概率)")
    print(f"         = -log({correct_prob:.4f})")
    print(f"         = {manual_loss:.4f}")
    print()
    print("  直觉：")
    print("  - 正确答案概率 1.0 → loss = 0（完美预测）")
    print("  - 正确答案概率 0.5 → loss = 0.69（一般）")
    print("  - 正确答案概率 0.1 → loss = 2.30（很差）")
    print("  - 正确答案概率 0.01 → loss = 4.61（非常差）")
    print()

    # [6] 对比：好预测 vs 差预测
    print("[6] 对比：预测得准 vs 预测得差")
    print()
    # 好预测：正确答案概率很高
    good_logits = torch.tensor([0.5, 0.3, 0.2, 5.0, 0.1])  # "吃"分数最高
    good_loss = F.cross_entropy(good_logits.unsqueeze(0), target.unsqueeze(0))
    good_prob = F.softmax(good_logits, dim=0)[target].item()

    # 差预测：正确答案概率很低
    bad_logits = torch.tensor([5.0, 4.0, 3.0, 0.1, 2.0])  # "吃"分数最低
    bad_loss = F.cross_entropy(bad_logits.unsqueeze(0), target.unsqueeze(0))
    bad_prob = F.softmax(bad_logits, dim=0)[target].item()

    print(f"  好预测: 给「吃」的概率 {good_prob:.2%}, loss = {good_loss.item():.4f}")
    print(f"  差预测: 给「吃」的概率 {bad_prob:.2%}, loss = {bad_loss.item():.4f}")
    print()
    print("  ✅ 预测越准，loss 越小。训练就是让 loss 不断变小。")
    print()

    # [7] 大模型中的交叉熵
    print("[7] 大模型中的交叉熵")
    print()
    print("  大模型训练时，每个位置都要预测下一个词：")
    print("  输入: 「人工智」 → 预测下一个词是「能」")
    print("  模型输出词表中每个词的概率，用交叉熵算 loss")
    print("  把所有位置的 loss 平均，就是这一步的总 loss")
    print()
    print(
        "  这就是为什么训练时 loss 会从接近 ln(词表大小) 的高位（词表 1 万时约 9）慢慢降到个位数；具体数字随词表和数据而变。"
    )
    print()

    # 自检
    # 自校验：softmax 的输出是一个合法的概率分布
    check(abs(probs.sum().item() - 1.0) < 1e-6, "softmax 概率之和为 1")
    check(
        abs(manual_probs.sum().item() - 1.0) < 1e-6,
        "手算 softmax 概率之和同样为 1",
    )
    expect(
        [
            "模型输出 logits（任意大小的分数）",
            "Softmax 把 logits 变成加起来等于 1 的概率",
            "交叉熵 = -log(正确答案的概率)",
            "预测越准，交叉熵越小",
        ]
    )
    key_points(
        [
            "大模型的训练目标就是最小化交叉熵",
            "loss 下降 = 模型给正确答案的概率在升高",
            "Softmax + 交叉熵是分类任务的标准组合",
        ]
    )
    print()
    next_step("跑 labs/05_neuron.py，看看一个神经元是怎么工作的")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `logits` 里「吃」的 `3.0` 改成 `0.0`"""
EXPECT = """最高分变成「我」，而目标仍是「吃」，交叉熵明显变大"""
