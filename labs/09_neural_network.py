"""
Lab 09: 神经网络基础

实验目标：
- 理解神经网络的基本组成：参数、层、激活函数
- 看到前向传播：输入怎么一步步变成输出
- 看到反向传播：loss 怎么指导参数更新
- 理解梯度下降：参数怎么一步步逼近正确值

用法：
    uv run python labs/09_neural_network.py
"""

import torch
import torch.nn as nn
from _common import banner, check, configure_console_output, expect, key_points, next_step


def detect_device():
    """检测可用设备，GPU 优先，CPU 兜底。"""
    if torch.cuda.is_available():
        device = torch.device("cuda")
        gpu_name = torch.cuda.get_device_name(0)
        vram_gb = torch.cuda.get_device_properties(0).total_memory / 1024**3
        print(f"  🖥️  设备: GPU ({gpu_name}, {vram_gb:.1f}GB)")
    else:
        device = torch.device("cpu")
        print("  ⚠️  未检测到 GPU，使用 CPU 兜底（速度较慢）")
    return device


def main():
    configure_console_output()
    torch.manual_seed(42)
    banner("Lab 09: 神经网络基础")
    print("神经网络说穿了就是：一堆可调参数 + 一层层计算。")
    print("这个实验用 10 行代码搭一个最小网络，让它学 y = 2x + 1。")
    print()

    # [1] 检测设备
    print("[1] 检测计算设备...")
    device = detect_device()
    print()

    # [2] 准备数据
    print("[2] 准备训练数据：目标函数 y = 2x + 1")
    print()
    x_train = torch.tensor([[0.0], [1.0], [2.0], [3.0], [4.0]], device=device)
    y_train = torch.tensor([[1.0], [3.0], [5.0], [7.0], [9.0]], device=device)
    print("  x = [0, 1, 2, 3, 4]")
    print("  y = [1, 3, 5, 7, 9]  (y = 2x + 1)")
    print()

    # [3] 定义模型
    print("[3] 定义一个最简单的神经网络：")
    print("    输入(1个数字) → 线性层(1个参数+1个偏置) → 输出(1个数字)")
    print()

    class TinyNet(nn.Module):
        def __init__(self):
            super().__init__()
            self.linear = nn.Linear(1, 1)  # 1个输入，1个输出

        def forward(self, x):
            return self.linear(x)

    model = TinyNet().to(device)

    # 显示初始参数
    init_weight = model.linear.weight.item()
    init_bias = model.linear.bias.item()
    print(f"  初始参数: weight = {init_weight:.4f}, bias = {init_bias:.4f}")
    print("  (目标: weight = 2.0, bias = 1.0)")
    print()

    # [4] 训练
    print("[4] 开始训练（梯度下降）：")
    print()
    criterion = nn.MSELoss()  # 均方误差损失
    optimizer = torch.optim.SGD(model.parameters(), lr=0.1)  # 随机梯度下降

    with torch.no_grad():
        initial_loss = criterion(model(x_train), y_train).item()
    print(f"  初始 loss = {initial_loss:.4f}")
    print()

    for step in range(100):
        # 前向传播：输入 → 输出
        y_pred = model(x_train)

        # 算损失：预测和真实答案差多少
        loss = criterion(y_pred, y_train)

        # 反向传播：算每个参数的梯度
        optimizer.zero_grad()
        loss.backward()

        # 更新参数：沿着梯度方向微调
        optimizer.step()

        # 每10步打印一次
        if (step + 1) % 10 == 0:
            w = model.linear.weight.item()
            b = model.linear.bias.item()
            print(
                f"  Step {step + 1:3d}: loss = {loss.item():.6f}, weight = {w:.4f}, bias = {b:.4f}"
            )

    print()

    # [5] 验证结果
    print("[5] 训练完成，验证结果：")
    print()
    model.eval()
    with torch.no_grad():
        for x_val in [0.0, 1.0, 2.0, 5.0, 10.0]:
            x_tensor = torch.tensor([[x_val]], device=device)
            y_pred = model(x_tensor).item()
            y_true = 2 * x_val + 1
            print(
                f"  x = {x_val:5.1f} → 预测 y = {y_pred:7.4f}, "
                f"真实 y = {y_true:5.1f}, 误差 = {abs(y_pred - y_true):.4f}"
            )

    print()
    final_weight = model.linear.weight.item()
    final_bias = model.linear.bias.item()
    print(f"  最终参数: weight = {final_weight:.4f} (目标 2.0), bias = {final_bias:.4f} (目标 1.0)")
    print()

    # [6] 自检
    # 自校验：训练真的把参数推到了目标附近
    check(
        abs(model.linear.weight.item() - 2.0) < 0.05,
        "训练后 weight 逼近目标 2.0",
    )
    check(
        abs(model.linear.bias.item() - 1.0) < 0.05,
        "训练后 bias 逼近目标 1.0",
    )
    expect(
        [
            "loss 从约 10 降到接近 0",
            "weight 从随机值逐渐逼近 2.0",
            "bias 从随机值逐渐逼近 1.0",
            "预测值和真实值的误差越来越小",
        ]
    )
    key_points(
        [
            "前向传播 = 输入经过参数计算得到预测",
            "损失 = 预测和真实答案的差距",
            "反向传播 = 算出每个参数该往哪调",
            "梯度下降 = 沿着让损失变小的方向更新参数",
            "大模型就是把这个过程重复几百万次、参数多几百万倍",
        ]
    )
    print()
    next_step("跑 labs/10_ngram.py，理解语言模型的起点")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：梯度累积把 4 个 micro-batch 合成一次大更新。

    与正文同口径：同一份 y=2x+1 的数据、同一套 SGD 更新；
    这里用真实梯度验证「累积后与一次性大 batch 等价」。
    """
    torch.manual_seed(42)
    x = torch.tensor([[0.0], [1.0], [2.0], [3.0], [4.0]])
    y = torch.tensor([[1.0], [3.0], [5.0], [7.0], [9.0]])
    # 同一个模型（固定种子）：否则两次算的是不同权重的梯度，没法比较。
    model = nn.Linear(1, 1)

    def grads_of(batches):
        """累积梯度：每个 micro-batch 的 loss 除以批数（与 labs/35 的 grads_accum 同口径）。"""
        model.zero_grad(set_to_none=True)
        for xb, yb in batches:
            (((model(xb) - yb) ** 2).mean() / len(batches)).backward()
        return [parameter.grad.detach().clone() for parameter in model.parameters()]

    micro = [(x[i : i + 1], y[i : i + 1]) for i in range(4)]
    # 等价的「大 batch」必须同样取这 4 个样本：只有批大小相等且 loss 取平均时，
    # 「4 个 micro-batch 各除以 4 再相加」才等于「一次性算这 4 个样本」。
    once = grads_of([(x[:4], y[:4])])
    accumulated = grads_of(micro)
    diff = max(float((a - b).abs().max()) for a, b in zip(once, accumulated, strict=True))
    # 逐步累积时的梯度大小（占最终梯度的比例）：第 4 步应当等于一次性大 batch。
    model.zero_grad(set_to_none=True)
    steps = []
    for index, (xb, yb) in enumerate(micro):
        (((model(xb) - yb) ** 2).mean() / len(micro)).backward()
        norm = float(max(p.grad.abs().max() for p in model.parameters()))
        steps.append([index + 1, norm])
    full_norm = float(max(p.grad.abs().max() for p in model.parameters()))
    return {
        "id": chart_id or "gradient-accumulation",
        "micro_batches": 4,
        "micro_size": 1,
        "effective_batch": 4,
        "grad_diff": diff,
        "full_norm": round(full_norm, 8),
        "steps": [[step, round(norm / full_norm, 6)] for step, norm in steps],
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把训练步数从 `100` 改成 `20`"""
EXPECT = """loss 降得不够，预测误差变大"""
