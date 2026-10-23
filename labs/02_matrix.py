"""
Lab 02: 矩阵与线性变换——神经网络每层在做什么

实验目标：
- 理解矩阵就是一张数字表格
- 学会矩阵乘法
- 理解线性变换（缩放、旋转）
- 看到神经网络中的矩阵乘法

用法：
    uv run python labs/02_matrix.py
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
    print("  Lab 02: 矩阵与线性变换")
    print("=" * 60)
    print()
    print("神经网络每一层，本质上就是做一次矩阵乘法。")
    print("理解了矩阵，就理解了神经网络 80% 的计算。")
    print()

    # [1] 什么是矩阵
    print("[1] 什么是矩阵？")
    print()
    A = torch.tensor([
        [1.0, 2.0, 3.0],
        [4.0, 5.0, 6.0],
    ])
    print(f"  这是一个 2×3 矩阵（2 行 3 列）：")
    print(f"  {A[0].tolist()}")
    print(f"  {A[1].tolist()}")
    print()
    print("  直觉：矩阵就是一张表格，每行是一个样本，每列是一个特征。")
    print()

    # [2] 矩阵乘法
    print("[2] 矩阵乘法——行乘列，再相加")
    print()
    B = torch.tensor([
        [7.0, 8.0],
        [9.0, 10.0],
        [11.0, 12.0],
    ])
    C = A @ B  # 2×3 乘 3×2 = 2×2
    print(f"  A (2×3) @ B (3×2) = C (2×2):")
    print(f"  {C[0].tolist()}")
    print(f"  {C[1].tolist()}")
    print()
    print(f"  手算验证 C[0][0] = 1×7 + 2×9 + 3×11 = {1*7+2*9+3*11}")
    print()
    print("  规则：第一个矩阵的列数 = 第二个矩阵的行数")
    print("  结果矩阵的形状 = (第一个的行数, 第二个的列数)")
    print()

    # [3] 线性变换：缩放
    print("[3] 线性变换 1：缩放矩阵")
    print()
    point = torch.tensor([1.0, 1.0])  # 平面上一个点
    scale = torch.tensor([
        [2.0, 0.0],
        [0.0, 3.0],
    ])
    scaled = scale @ point
    print(f"  原点: {point.tolist()}")
    print(f"  缩放矩阵: x 放大 2 倍, y 放大 3 倍")
    print(f"  变换后: {scaled.tolist()}")
    print()

    # [4] 线性变换：旋转
    print("[4] 线性变换 2：旋转矩阵")
    print()
    import math
    angle = math.pi / 4  # 45 度
    rotate = torch.tensor([
        [math.cos(angle), -math.sin(angle)],
        [math.sin(angle), math.cos(angle)],
    ])
    rotated = rotate @ point
    print(f"  原点: {point.tolist()}")
    print(f"  旋转 45° 后: ({rotated[0]:.3f}, {rotated[1]:.3f})")
    print()
    print("  缩放和旋转都是线性变换，都可以用矩阵乘法表示。")
    print()

    # [5] 神经网络中的矩阵乘法
    print("[5] 神经网络中的矩阵乘法")
    print()
    # 输入：1 个样本，4 个特征
    x = torch.randn(1, 4)
    # 权重矩阵：把 4 维输入变成 3 维输出
    W = torch.randn(4, 3)
    # 偏置
    b = torch.randn(3)
    # 线性层：y = x @ W + b
    y = x @ W + b
    print(f"  输入 x: 1×4（1 个样本，4 个特征）")
    print(f"  权重 W: 4×3（把 4 维变成 3 维）")
    print(f"  偏置 b: 3（每个输出维度一个偏置）")
    print(f"  输出 y = x @ W + b: 1×3")
    print(f"  y = {y[0].tolist()}")
    print()
    print("  ✅ 这就是神经网络每一层的核心计算！")
    print("  激活函数（如 ReLU）只是在后面加一个「弯折」。")
    print()

    # [6] 参数量
    print("[6] 参数量直觉")
    print()
    print(f"  上面这一层的参数量: W (4×3={4*3}) + b (3) = {4*3+3}")
    print(f"  大模型一层通常是: 4096×11008 ≈ 4500 万参数")
    print(f"  70B 模型有 700 亿参数，就是这么一层层堆出来的。")
    print()

    # 自检
    print("=" * 60)
    print("  ✅ 你应该看到：")
    print("=" * 60)
    print()
    print("  1. 矩阵是一张数字表格，形状是 行×列")
    print("  2. 矩阵乘法：行乘列再相加，形状 (m×n)@(n×k)=(m×k)")
    print("  3. 缩放和旋转都可以用矩阵乘法表示")
    print("  4. 神经网络每层 = 矩阵乘法 + 偏置 + 激活函数")
    print()
    print("  💡 关键理解：")
    print("     - 矩阵乘法是大模型 90% 以上的计算量")
    print("     - GPU 之所以快，就是因为专门优化了矩阵乘法")
    print("     - 模型大小 = 所有层的权重矩阵参数之和")
    print()
    print("  👉 下一步：跑 labs/03_gradient.py，看看模型怎么「学习」")
    print()


if __name__ == "__main__":
    main()
