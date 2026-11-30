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

import torch
from _common import (
    banner,
    configure_console_output,
    display_values,
    expect,
    key_points,
    next_step,
)


def main():
    configure_console_output()
    torch.manual_seed(42)
    banner("Lab 02: 矩阵与线性变换")
    print("神经网络每一层，本质上就是做一次矩阵乘法。")
    print("理解了矩阵，就理解了神经网络 80% 的计算。")
    print()

    # [1] 什么是矩阵
    print("[1] 什么是矩阵？")
    print()
    A = torch.tensor(
        [
            [1.0, 2.0, 3.0],
            [4.0, 5.0, 6.0],
        ]
    )
    print("  这是一个 2×3 矩阵（2 行 3 列）：")
    print(f"  {A[0].tolist()}")
    print(f"  {A[1].tolist()}")
    print()
    print("  直觉：矩阵就是一张表格，每行是一个样本，每列是一个特征。")
    print()

    # [2] 矩阵乘法
    print("[2] 矩阵乘法——行乘列，再相加")
    print()
    B = torch.tensor(
        [
            [7.0, 8.0],
            [9.0, 10.0],
            [11.0, 12.0],
        ]
    )
    C = A @ B  # 2×3 乘 3×2 = 2×2
    print("  A (2×3) @ B (3×2) = C (2×2):")
    print(f"  {C[0].tolist()}")
    print(f"  {C[1].tolist()}")
    print()
    print(f"  手算验证 C[0][0] = 1×7 + 2×9 + 3×11 = {1 * 7 + 2 * 9 + 3 * 11}")
    print()
    print("  规则：第一个矩阵的列数 = 第二个矩阵的行数")
    print("  结果矩阵的形状 = (第一个的行数, 第二个的列数)")
    print()

    # [3] 线性变换：缩放
    print("[3] 线性变换 1：缩放矩阵")
    print()
    point = torch.tensor([1.0, 1.0])  # 平面上一个点
    scale = torch.tensor(
        [
            [2.0, 0.0],
            [0.0, 3.0],
        ]
    )
    scaled = scale @ point
    print(f"  原点: {point.tolist()}")
    print("  缩放矩阵: x 放大 2 倍, y 放大 3 倍")
    print(f"  变换后: {scaled.tolist()}")
    print()

    # [4] 线性变换：旋转
    print("[4] 线性变换 2：旋转矩阵")
    print()
    import math

    angle = math.pi / 4  # 45 度
    rotate = torch.tensor(
        [
            [math.cos(angle), -math.sin(angle)],
            [math.sin(angle), math.cos(angle)],
        ]
    )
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
    print("  输入 x: 1×4（1 个样本，4 个特征）")
    print("  权重 W: 4×3（把 4 维变成 3 维）")
    print("  偏置 b: 3（每个输出维度一个偏置）")
    print("  输出 y = x @ W + b: 1×3")
    # 随机初始化的 y 是 float32，直接打印会带一长串小数；只收敛显示位数。
    print(f"  y = {display_values(y[0].tolist(), 4)}")
    print()
    print("  ✅ 这就是神经网络每一层的核心计算！")
    print("  激活函数（如 ReLU）只是在后面加一个「弯折」。")
    print()

    # [6] 参数量
    print("[6] 参数量直觉")
    print()
    print(f"  上面这一层的参数量: W (4×3={4 * 3}) + b (3) = {4 * 3 + 3}")
    print("  大模型一层通常是: 4096×11008 ≈ 4500 万参数")
    print("  70B 模型有 700 亿参数，就是这么一层层堆出来的。")
    print()

    # 自检
    expect(
        [
            "矩阵是一张数字表格，形状是 行×列",
            "矩阵乘法：行乘列再相加，形状 (m×n)@(n×k)=(m×k)",
            "缩放和旋转都可以用矩阵乘法表示",
            "神经网络每层 = 矩阵乘法 + 偏置 + 激活函数",
        ]
    )
    key_points(
        [
            "矩阵乘法是大模型 90% 以上的计算量",
            "GPU 之所以快，就是因为专门优化了矩阵乘法",
            "模型大小 = 所有层的权重矩阵参数之和",
        ]
    )
    print()
    next_step("跑 labs/03_gradient.py，看看模型怎么「学习」")


if __name__ == "__main__":
    main()


# 单位方格（首尾闭合）：矩阵变换画图时，用它看"空间被怎么拉伸"。
UNIT_SQUARE = [[0.0, 0.0], [1.0, 0.0], [1.0, 1.0], [0.0, 1.0], [0.0, 0.0]]


def _transform(matrix: list[list[float]], points: list[list[float]]) -> list[list[float]]:
    """用同一套矩阵乘法把一组点变换过去（与正文的 ``scale @ point`` 同源）。"""
    mat = torch.tensor(matrix, dtype=torch.float64)
    out = []
    for point in points:
        vec = mat @ torch.tensor(point, dtype=torch.float64)
        out.append([round(float(vec[0]), 6), round(float(vec[1]), 6)])
    return out


def _det(matrix: list[list[float]]) -> float:
    return round(matrix[0][0] * matrix[1][1] - matrix[0][1] * matrix[1][0], 6)


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：单位方格在缩放 / 剪切 / 旋转 / 复合变换下的像。

    口径与正文 [3][4] 一致：同一套矩阵、同一次乘法；行列式用同一公式算。
    """
    import math

    angle = math.pi / 4
    rotate = [
        [math.cos(angle), -math.sin(angle)],
        [math.sin(angle), math.cos(angle)],
    ]
    scale = [[2.0, 0.0], [0.0, 3.0]]
    shear = [[1.0, 1.0], [0.0, 1.0]]
    composite = [[2.0, 2.0], [0.0, 3.0]]  # 先剪切后缩放：scale @ shear

    transforms = {
        "scale": {"name": "缩放", "matrix": scale},
        "shear": {"name": "剪切", "matrix": shear},
        "rotate": {"name": "旋转", "matrix": rotate},
        "composite": {"name": "先剪切再缩放", "matrix": composite},
    }
    for item in transforms.values():
        item["image"] = _transform(item["matrix"], UNIT_SQUARE)
        item["det"] = _det(item["matrix"])

    return {
        "id": chart_id or "matrix-transform",
        "original": UNIT_SQUARE,
        "transforms": transforms,
        "rotate_deg": 45,
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把缩放矩阵改成 `[[1,0],[0,1]]`"""
EXPECT = """图形不再变化（单位矩阵）"""
