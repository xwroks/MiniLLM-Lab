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

import sys
from pathlib import Path

# Windows 控制台 UTF-8 支持
if sys.platform == "win32":
    try:
        sys.stdout.reconfigure(encoding="utf-8")
    except Exception:
        pass

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

import torch
import torch.nn as nn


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
    print("=" * 60)
    print("  Lab 09: 神经网络基础")
    print("=" * 60)
    print()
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
    print(f"  (目标: weight = 2.0, bias = 1.0)")
    print()

    # [4] 训练
    print("[4] 开始训练（梯度下降）：")
    print()
    criterion = nn.MSELoss()  # 均方误差损失
    optimizer = torch.optim.SGD(model.parameters(), lr=0.1)  # 随机梯度下降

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
            print(f"  Step {step+1:3d}: loss = {loss.item():.6f}, "
                  f"weight = {w:.4f}, bias = {b:.4f}")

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
            print(f"  x = {x_val:5.1f} → 预测 y = {y_pred:7.4f}, "
                  f"真实 y = {y_true:5.1f}, 误差 = {abs(y_pred - y_true):.4f}")

    print()
    final_weight = model.linear.weight.item()
    final_bias = model.linear.bias.item()
    print(f"  最终参数: weight = {final_weight:.4f} (目标 2.0), "
          f"bias = {final_bias:.4f} (目标 1.0)")
    print()

    # [6] 自检
    print("=" * 60)
    print("  ✅ 你应该看到：")
    print("=" * 60)
    print()
    print("  1. loss 从大变小（从几十降到接近 0）")
    print("  2. weight 从随机值逐渐逼近 2.0")
    print("  3. bias 从随机值逐渐逼近 1.0")
    print("  4. 预测值和真实值的误差越来越小")
    print()
    print("  💡 关键理解：")
    print("     - 前向传播 = 输入经过参数计算得到预测")
    print("     - 损失 = 预测和真实答案的差距")
    print("     - 反向传播 = 算出每个参数该往哪调")
    print("     - 梯度下降 = 沿着让损失变小的方向更新参数")
    print("     - 大模型就是把这个过程重复几百万次、参数多几百万倍")
    print()
    print("  👉 下一步：跑 labs/10_ngram.py，理解语言模型的起点")
    print()


if __name__ == "__main__":
    main()
