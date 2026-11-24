"""
Lab 05: 单个神经元——大模型最基本的计算单元

实验目标：
- 理解神经元 = 加权求和 + 偏置 + 激活函数
- 手算一个神经元的输出
- 看到多个神经元如何组成一层

用法：
    uv run python labs/05_neuron.py
"""

import torch
from _common import banner, check, configure_console_output, expect, key_points, next_step


def main():
    configure_console_output()
    torch.manual_seed(42)
    banner("Lab 05: 单个神经元")
    print("大模型有几十亿个参数，但最基本的计算单元只有一个：神经元。")
    print("理解了神经元，就理解了神经网络的基本积木。")
    print()

    # [1] 一个神经元做了什么
    print("[1] 一个神经元做了什么？")
    print()
    print("  公式：输出 = 激活函数(输入1×权重1 + 输入2×权重2 + ... + 偏置)")
    print()
    # 手算一个神经元
    x1, x2 = 0.5, 0.3  # 两个输入
    w1, w2 = 0.8, -0.5  # 两个权重
    b = 0.1  # 偏置
    z = x1 * w1 + x2 * w2 + b  # 加权求和
    output = max(0, z)  # ReLU 激活函数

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
    print("  输入: 天气好=1.0, 有空=0.0（天气好但没空）")
    print(f"  看重天气的人: 输出={out1.item():.2f}（倾向去）")
    print(f"  看重时间的人: 输出={out2.item():.2f}（倾向不去）")
    print()
    print("  训练的过程，就是不断调整权重，让神经元做出正确判断。")
    print()

    # [4] 多个神经元组成一层
    print("[4] 多个神经元组成一层")
    print()
    x = torch.randn(1, 4)  # 1个样本，4个输入特征
    linear = torch.nn.Linear(4, 3)  # 4个输入 → 3个神经元 → 3个输出
    y = linear(x)
    print(f"  输入形状: {x.shape}（1个样本，4个特征）")
    print("  线性层: 4输入 → 3输出（3个神经元）")
    print(f"  输出形状: {y.shape}")
    print(f"  参数量: 权重 4×3={4 * 3} + 偏置 3 = {4 * 3 + 3}")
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
    # 自校验：手算的 z 与 PyTorch 算出来的一致
    check(abs(z - 0.35) < 1e-6, "手算 z = 0.35")
    check(
        abs(output - 0.35) < 1e-6,
        "ReLU 输出与手算一致（z 为正时原样通过）",
    )
    expect(
        [
            "神经元 = 加权求和 + 偏置 + 激活函数",
            "权重决定神经元关注哪些输入特征",
            "多个神经元组成一层，用矩阵乘法高效计算",
            "大模型就是很多层堆叠在一起",
        ]
    )
    key_points(
        [
            "训练 = 调整所有权重和偏置",
            "推理 = 用调好的权重做加权求和",
            "90%的计算量是矩阵乘法（Lab 02学过的）",
        ]
    )
    print()
    next_step("跑 labs/06_activation.py，看看激活函数为什么必不可少")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：异或问题的四个点，以及「隐藏层能扭出的曲面」。

    异或真值：两个输入相同为 0、不同为 1。曲面用隐藏层两个 ReLU 的
    线性组合：z = |x−y| = ReLU(x−y) + ReLU(y−x)，沿对角线 x=y 折一下；
    四个角上的取值与真值表逐点相等（这是图上要看的结论）。
    """
    if chart_id == "xor-boundary":
        # 2D 视角：四个角点按对角分成两类；候选直线 x + y = 0.5。
        # 直线上方（x + y > 0.5）算 1 类：(0,1)、(1,0)、(1,1) 在正侧，
        # 只有 (1,1) 真值为 0，因此这条线刚好分对 3 个、分错 1 个——
        # 也是任意一条直线能达到的最好结果。
        corners = [
            [0.0, 0.0, 0],
            [0.0, 1.0, 1],
            [1.0, 0.0, 1],
            [1.0, 1.0, 0],
        ]
        return {
            "id": "xor-boundary",
            "corners": corners,
            "boundary": [[-0.08, 0.58], [0.58, -0.08]],
            "misclassified": 1,
        }

    corners = [[0.0, 0.0], [0.0, 1.0], [1.0, 0.0], [1.0, 1.0]]
    labels = [0, 1, 1, 0]
    xs = [round(i / 20, 6) for i in range(21)]
    ys = [round(j / 20, 6) for j in range(21)]
    zs = [[round(abs(x - y), 6) for x in xs] for y in ys]
    # 单层线性模型只能给出 z = a·x + b·y + c 这样的平面，四个角无法同时对上。
    return {
        "id": chart_id or "xor-hidden-layer",
        "xs": xs,
        "ys": ys,
        "zs": zs,
        "corners": [[x, y, label] for (x, y), label in zip(corners, labels)],
        "labels": labels,
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把偏置 `b` 从 `0.1` 改成 `0`"""
EXPECT = """输出整体平移，激活值变化"""
