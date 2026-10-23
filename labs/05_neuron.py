"""
Lab 05: 单个神经元——大模型最基本的计算单元

实验目标：
- 理解神经元 = 加权求和 + 偏置 + 激活函数
- 手算一个神经元的输出
- 看到多个神经元如何组成一层

用法：
    uv run python labs/05_neuron.py
"""

import sys
from pathlib import Path

import torch

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

from core.output import configure_console_output


def main():
    configure_console_output()
    print("=" * 60)
    print("  Lab 05: 单个神经元")
    print("=" * 60)
    print()
    print("大模型有几十亿个参数，但最基本的计算单元只有一个：神经元。")
    print("理解了神经元，就理解了神经网络的基本积木。")
    print()

    # [1] 一个神经元做了什么
    print("[1] 一个神经元做了什么？")
    print()
    print("  公式：输出 = 激活函数(输入1×权重1 + 输入2×权重2 + ... + 偏置)")
    print()
    # 手算一个神经元
    x1, x2 = 0.5, 0.3       # 两个输入
    w1, w2 = 0.8, -0.5      # 两个权重
    b = 0.1                 # 偏置
    z = x1 * w1 + x2 * w2 + b  # 加权求和
    output = max(0, z)      # ReLU 激活函数

    print(f"  输入: x1={x1}, x2={x2}")
    print(f"  权重: w1={w1}, w2={w2}")
    print(f"  偏置: b={b}")
    print(f"  加权求和: z = {x1}×{w1} + {x2}×{w2} + {b} = {z:.3f}")
    print(f"  ReLU激活: output = max(0, {z:.3f}) = {output:.3f}")
    print()

    # [2] 用 PyTorch 实现
    print("[2] 用 PyTorch 实现一个神经元")
    print()
    x = torch.tensor([0.5, 0.3])
    w = torch.tensor([0.8, -0.5])
    b = torch.tensor(0.1)
    z = torch.dot(x, w) + b
    output = torch.relu(z)
    print(f"  PyTorch 计算结果: {output.item():.3f}（和手算一致）")
    print()

    # [3] 权重的意义
    print("[3] 权重决定了神经元关注什么")
    print()
    print("  假设输入是 [天气好, 有空]，输出是 [去不去公园]")
    print()
    # 场景1：天气权重高
    w_weather = torch.tensor([0.9, 0.1])
    # 场景2：时间权重高
    w_time = torch.tensor([0.2, 0.8])
    x = torch.tensor([1.0, 0.0])  # 天气好，但没空

    out1 = torch.relu(torch.dot(x, w_weather) + 0.0)
    out2 = torch.relu(torch.dot(x, w_time) + 0.0)
    print(f"  输入: 天气好=1.0, 有空=0.0（天气好但没空）")
    print(f"  看重天气的人: 输出={out1.item():.2f}（倾向去）")
    print(f"  看重时间的人: 输出={out2.item():.2f}（倾向不去）")
    print()
    print("  训练的过程，就是不断调整权重，让神经元做出正确判断。")
    print()

    # [4] 多个神经元组成一层
    print("[4] 多个神经元组成一层")
    print()
    x = torch.randn(1, 4)       # 1个样本，4个输入特征
    linear = torch.nn.Linear(4, 3)  # 4个输入 → 3个神经元 → 3个输出
    y = linear(x)
    print(f"  输入形状: {x.shape}（1个样本，4个特征）")
    print(f"  线性层: 4输入 → 3输出（3个神经元）")
    print(f"  输出形状: {y.shape}")
    print(f"  参数量: 权重 4×3={4*3} + 偏置 3 = {4*3+3}")
    print()
    print("  这就是神经网络的一层！大模型就是把这样的层堆叠几十上百次。")
    print()

    # [5] 从神经元到大模型
    print("[5] 从神经元到大模型")
    print()
    print("  1个神经元 → 1层（几百个神经元） → 1个Transformer块（多层）")
    print("  → 堆叠几十个块 → 大语言模型（几十亿参数）")
    print()
    print("  无论模型多大，每个参数做的事情都和这个神经元一样：")
    print("  加权求和 + 偏置 + 激活函数。")
    print()

    # 自检
    print("=" * 60)
    print("  ✅ 你应该看到：")
    print("=" * 60)
    print()
    print("  1. 神经元 = 加权求和 + 偏置 + 激活函数")
    print("  2. 权重决定神经元关注哪些输入特征")
    print("  3. 多个神经元组成一层，用矩阵乘法高效计算")
    print("  4. 大模型就是很多层堆叠在一起")
    print()
    print("  💡 关键理解：")
    print("     - 训练 = 调整所有权重和偏置")
    print("     - 推理 = 用调好的权重做加权求和")
    print("     - 90%的计算量是矩阵乘法（Lab 02学过的）")
    print()
    print("  👉 下一步：跑 labs/06_activation.py，看看激活函数为什么必不可少")
    print()


if __name__ == "__main__":
    main()
