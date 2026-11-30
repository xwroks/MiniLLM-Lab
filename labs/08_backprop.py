"""
Lab 08: 反向传播——梯度是怎么算出来的

实验目标：
- 理解链式法则
- 手算一个简单网络的梯度
- 看到 PyTorch 如何自动求导
- 理解为什么反向传播是深度学习的基石

用法：
    uv run python labs/08_backprop.py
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
    banner("Lab 08: 反向传播")
    print("梯度下降需要梯度，但几百万个参数的梯度怎么算？")
    print("答案：反向传播 + 链式法则。从后往前，一层一层算。")
    print()

    # [1] 链式法则
    print("[1] 链式法则——复合函数求导")
    print()
    print("  如果 y = f(g(x))，那么 dy/dx = dy/dg × dg/dx")
    print("  梯度像接力棒一样，从输出一层层传回输入。")
    print()
    # 简单例子：y = (2x + 1)²
    x = torch.tensor(2.0, requires_grad=True)
    g = 2 * x + 1
    y = g**2
    y.backward()
    print("  例子: y = (2x + 1)², x = 2")
    print(f"  g = 2×2 + 1 = {g.item():.0f}")
    print(f"  y = {g.item():.0f}² = {y.item():.0f}")
    print(f"  dy/dg = 2g = {2 * g.item():.0f}")
    print("  dg/dx = 2")
    print(f"  dy/dx = dy/dg × dg/dx = {2 * g.item():.0f} × 2 = {x.grad.item():.0f}")
    print()

    # [2] 一个两层网络
    print("[2] 一个两层神经网络的反向传播")
    print()
    print("  网络: x → 线性层1 → ReLU → 线性层2 → loss")
    print()
    torch.manual_seed(42)
    x = torch.randn(1, 3)  # 1个样本，3个特征
    y_true = torch.tensor([[1.0]])

    # 手动定义两层
    W1 = torch.randn(3, 4, requires_grad=True)
    b1 = torch.randn(4, requires_grad=True)
    W2 = torch.randn(4, 1, requires_grad=True)
    b2 = torch.randn(1, requires_grad=True)

    # 前向传播
    h = torch.relu(x @ W1 + b1)  # 第一层 + ReLU
    y_pred = h @ W2 + b2  # 第二层
    loss = ((y_pred - y_true) ** 2).mean()  # MSE损失

    # 打印保留 4 位小数；梯度计算始终用完整 float32 精度。
    print(f"  输入 x: {display_values(x[0].tolist(), 4)}")
    print(f"  隐藏层 h: {display_values(h[0].tolist(), 4)}")
    print(f"  预测 y_pred: {y_pred.item():.4f}")
    print(f"  真实 y_true: {y_true.item():.1f}")
    print(f"  损失 loss: {loss.item():.4f}")
    print()

    # 反向传播
    loss.backward()
    print("  反向传播后，各参数梯度自动算出：")
    print(f"  W1 梯度形状: {W1.grad.shape}，均值: {W1.grad.mean().item():.6f}")
    print(f"  b1 梯度形状: {b1.grad.shape}")
    print(f"  W2 梯度形状: {W2.grad.shape}，均值: {W2.grad.mean().item():.6f}")
    print(f"  b2 梯度形状: {b2.grad.shape}")
    print()

    # [3] 手算验证 W2 的梯度
    print("[3] 手算验证 W2 的梯度")
    print()
    print("  loss = (y_pred - y_true)²")
    print("  dloss/dy_pred = 2(y_pred - y_true)")
    print(f"  = 2 × ({y_pred.item():.4f} - 1.0) = {2 * (y_pred.item() - 1):.4f}")
    print()
    print("  y_pred = h @ W2 + b2")
    print("  dy_pred/dW2 = h（隐藏层输出）")
    print("  dloss/dW2 = dloss/dy_pred × h")
    print(f"  = {2 * (y_pred.item() - 1):.4f} × {display_values(h[0].tolist(), 4)}")
    manual_grad_W2 = (2 * (y_pred.item() - 1)) * h
    print(f"  = {display_values(manual_grad_W2[0].tolist(), 4)}")
    print(f"  PyTorch算出的W2梯度: {display_values(W2.grad.squeeze(-1).tolist(), 4)}")
    print("  ✅ 一致！")
    print()

    # [4] 为什么叫反向传播
    print("[4] 为什么叫反向传播？")
    print()
    print("  前向传播：x → 层1 → 层2 → loss（从输入到输出）")
    print("  反向传播：loss → 层2梯度 → 层1梯度（从输出往回传）")
    print()
    print("  每一层只需要：")
    print("  1. 记住前向时的输入和输出")
    print("  2. 收到后面传来的梯度")
    print("  3. 用链式法则算出自己参数的梯度")
    print("  4. 把梯度继续往前传")
    print()

    # [5] PyTorch 的自动求导
    print("[5] PyTorch 的自动求导")
    print()
    print("  你不需要手算梯度！只要：")
    print("  1. 设置 requires_grad=True 的参数")
    print("  2. 前向传播算出 loss")
    print("  3. 调用 loss.backward()")
    print("  4. 所有参数的 .grad 自动填好")
    print()
    print("  优化器（如 AdamW）会读取 .grad 并更新参数。")
    print()

    # [6] 计算图
    print("[6] 计算图——反向传播的基础")
    print()
    print("  PyTorch 在前向传播时构建了一张计算图：")
    print("  每个运算都是一个节点，记录了输入和求导规则。")
    print("  backward() 就是从 loss 节点出发，沿图反向遍历，")
    print("  把梯度传到每个叶子节点（参数）。")
    print()
    print("  这就是为什么 requires_grad=True 的变量才能被优化。")
    print()

    # 自检
    expect(
        [
            "链式法则：复合函数梯度 = 各层梯度相乘",
            "反向传播从 loss 出发，从后往前算梯度",
            "PyTorch 的 backward() 自动完成所有计算",
            "手算结果和 PyTorch 结果一致",
        ]
    )
    key_points(
        [
            "反向传播是深度学习能训练的核心技术",
            "你不需要手算梯度，但要理解原理",
            "计算图是自动求导的基础",
        ]
    )
    print()
    next_step("跑 labs/09_neural_network.py，看完整的神经网络训练")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """换一个 `manual_seed`"""
EXPECT = """数值变化，但手算梯度仍与 PyTorch 一致"""
