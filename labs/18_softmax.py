"""
Lab 18: Softmax 与概率

实验目标：
- 理解 softmax 如何把任意分数变成「加起来等于 1」的概率
- 看到温度（temperature）如何改变概率分布的「锋利程度」
- 用 Shannon 熵量化概率分布有多「分散」
- 理解交叉熵为什么适合衡量「预测概率 vs 正确答案」
- 比较贪心解码与按概率采样的区别

用法：
    uv run python labs/18_softmax.py
"""

import math

import torch
import torch.nn.functional as F
from _common import banner, check, configure_console_output, expect, key_points, next_step


def softmax_with_temperature(logits: torch.Tensor, temperature: float) -> torch.Tensor:
    """带温度的 softmax：T<1 更确定，T>1 更随机。"""
    return F.softmax(logits / temperature, dim=-1)


def shannon_entropy(probs: torch.Tensor) -> float:
    """Shannon 熵 H(p) = -Σ p log p：数值越大，概率分布越分散、越随机。"""
    safe = probs.clamp_min(1e-12)
    return float(-(probs * safe.log()).sum().item())


def main():
    configure_console_output()
    banner("Lab 18: Softmax 与概率")
    print("模型输出的不是「答案」，而是一组分数（logits）。")
    print("softmax 负责把这些分数翻译成「下一个词的概率」。")
    print()

    # [1] 分数 → 概率
    print("[1] 一组 logits 怎么变成概率")
    print()
    words = ["苹果", "香蕉", "西瓜", "石头"]
    logits = torch.tensor([2.0, 1.0, 0.1, -1.0])
    probs = F.softmax(logits, dim=-1)
    for word, logit, prob in zip(words, logits.tolist(), probs.tolist()):
        print(f"  {word:<4} logit = {logit:5.2f} → 概率 = {prob:6.2%}")
    print(f"  概率总和 = {probs.sum().item():.6f}（一定是 1.0）")
    print()

    # [2] 温度
    print("[2] 温度 temperature：控制「坚定」还是「发散」")
    print()
    print(f"  {'T':<6}{'苹果':>10}{'香蕉':>10}{'西瓜':>10}{'石头':>10}{'熵':>10}")
    for temperature in (0.1, 1.0, 2.0):
        p = softmax_with_temperature(logits, temperature)
        row = "".join(f"{value:>10.2%}" for value in p.tolist())
        print(f"  {temperature:<6.1f}{row}{shannon_entropy(p):>10.4f}")
    print()
    print("  T 越小：最大概率越接近 100%，输出更稳定、更保守")
    print("  T 越大：分布越平，输出更多样，也更容易胡说")
    print()
    print("  熵（Shannon 熵）= -Σ p log p，衡量这个分布有多「分散」：")
    print("  熵越大 = 概率越均匀 = 越随机；熵越小 = 概率越集中 = 越确定。")
    print(f"  {len(words)} 个词完全均匀时熵最大 = log({len(words)}) = {math.log(len(words)):.4f}；")
    print("  全部概率压在一个词上时熵 = 0。")
    print()

    # [3] 交叉熵
    print("[3] 交叉熵：只关心「正确答案拿到了多少概率」")
    print()
    target = 0  # 正确答案是「苹果」
    for temperature in (0.5, 1.0, 2.0):
        p = softmax_with_temperature(logits, temperature)
        loss = F.cross_entropy((logits / temperature).unsqueeze(0), torch.tensor([target]))
        print(f"  T={temperature:<4} 正确答案概率={p[target]:6.2%} → 交叉熵 loss={loss.item():.4f}")
    print()
    print("  正确答案概率越高，loss 越小；概率接近 0 时 loss 会迅速变大。")
    print("  这就是语言模型训练时用的损失函数。")
    print()

    # [4] 贪心 vs 采样
    print("[4] 解码策略：贪心 vs 按概率采样")
    print()
    torch.manual_seed(7)
    print(f"  贪心（永远选最大）：{words[int(probs.argmax())]}")
    samples = torch.multinomial(probs, num_samples=10, replacement=True)
    sampled_words = [words[int(index)] for index in samples.tolist()]
    print(f"  采样 10 次（T=1.0）：{'、'.join(sampled_words)}")
    cold = softmax_with_temperature(logits, 0.2)
    samples = torch.multinomial(cold, num_samples=10, replacement=True)
    print(f"  采样 10 次（T=0.2）：{'、'.join(words[int(i)] for i in samples.tolist())}")
    print()

    # [5] 自检
    # 自校验：softmax 的输出是概率分布，温度越高越平坦
    check(abs(probs.sum().item() - 1.0) < 1e-6, "softmax 概率之和为 1")
    check(
        softmax_with_temperature(logits, 2.0).max().item()
        < softmax_with_temperature(logits, 0.1).max().item(),
        "温度越高，最大概率越小（分布更平坦）",
    )
    check(
        shannon_entropy(softmax_with_temperature(logits, 0.1))
        < shannon_entropy(softmax_with_temperature(logits, 2.0)),
        "温度越高，熵越大（分布越分散）",
    )
    check(
        abs(shannon_entropy(torch.full((4,), 0.25)) - math.log(4)) < 1e-6,
        "均匀分布的熵 = log(4) ≈ 1.3863",
    )
    expect(
        [
            "softmax 后的概率永远非负且总和为 1",
            "温度越低，最大概率越接近 1；温度越高，分布越平",
            "熵越大表示分布越分散：均匀分布的熵 = log(词表大小)",
            "交叉熵只由「正确答案的概率」决定",
            "贪心输出永远一样，采样每次不同；温度低时采样接近贪心",
        ]
    )
    key_points(
        [
            "softmax = 把分数变成概率的「归一化」",
            "温度 = 概率分布的「锐度旋钮」",
            "熵 = 分布分散程度的量化指标，熵大 = 更随机",
            "交叉熵 = 让正确答案的概率尽量接近 1",
            "LLM 每生成一个 token，都要做一次 softmax + 采样",
        ]
    )
    print()
    next_step("跑 labs/22_optimizers.py，看参数是怎么被优化的")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：同一组 logits 的 softmax 概率、熵与温度曲线。

    与正文 [1][2] 同口径：同一组 logits、同一个 ``softmax_with_temperature``、同一个熵函数。
    """
    words = ["苹果", "香蕉", "西瓜", "石头"]
    logits = torch.tensor([2.0, 1.0, 0.1, -1.0])
    probs = F.softmax(logits, dim=-1)
    temperatures = [0.1, 0.5, 1.0, 2.0]
    by_temperature = []
    for temperature in temperatures:
        p = softmax_with_temperature(logits, temperature)
        by_temperature.append(
            {
                "t": temperature,
                "probs": [round(value, 6) for value in p.tolist()],
                "entropy": round(shannon_entropy(p), 6),
            }
        )
    # 每个词的概率随温度变化的曲线（横轴取 log 温度，避免 0.1 处过挤）
    curves = {}
    for index, word in enumerate(words):
        curves[word] = [[row["t"], row["probs"][index]] for row in by_temperature]
    return {
        "id": chart_id or "softmax-temperature",
        "words": words,
        "logits": [round(value, 6) for value in logits.tolist()],
        "probs": [round(value, 6) for value in probs.tolist()],
        "by_temperature": by_temperature,
        "curves": curves,
        "max_entropy": round(math.log(len(words)), 6),
        "target": 0,
        "top_prob": round(probs.max().item(), 6),
        "cross_entropy": round(float(-torch.log(probs[0]).item()), 6),
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把温度列表改成 `(0.05, 1.0, 5.0)`"""
EXPECT = """低温度接近 one-hot，高温度接近均匀"""
