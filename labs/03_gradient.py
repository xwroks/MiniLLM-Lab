"""
Lab 03: 梯度——蒙着眼睛怎么走到山谷最低点

实验目标：
- 理解梯度就是"下坡的方向和坡度"
- 学会梯度下降的三步：算梯度、更新参数、重复
- 看到学习率太大和太小的区别
- 用一个简单函数亲手演示梯度下降

用法：
    uv run python labs/03_gradient.py
"""

import torch
from _common import banner, configure_console_output, expect, key_points, next_step


def main():
    configure_console_output()
    banner("Lab 03: 梯度——蒙眼下山")
    print("模型「学习」的过程，就是不断调整参数，让损失（loss）变小。")
    print("梯度告诉我们：往哪个方向走，loss 会下降。")
    print()

    # [1] 什么是梯度
    print("[1] 什么是梯度？")
    print()
    x = torch.tensor(3.0, requires_grad=True)
    y = x**2  # y = x²，最小值在 x=0
    y.backward()
    print("  函数: y = x²")
    print(f"  在 x={x.item()} 处，y = {y.item():.1f}")
    print(f"  梯度 dy/dx = 2x = {x.grad.item():.1f}")
    print()
    print("  梯度是正数，说明 x 增大时 y 也增大。")
    print("  要让 y 变小，应该往 x 减小的方向走——即减去梯度。")
    print()

    # [2] 梯度下降三步
    print("[2] 梯度下降：三步走到最低点")
    print()
    x = torch.tensor(3.0, requires_grad=True)
    lr = 0.1  # 学习率
    print(f"  起点: x = {x.item():.1f}, 目标: 让 y=x² 最小（x=0）")
    print(f"  学习率: {lr}")
    print()

    for step in range(1, 11):
        y = x**2
        y.backward()
        with torch.no_grad():
            x -= lr * x.grad  # 核心：沿梯度反方向走一步
        x.grad.zero_()
        if step % 2 == 0 or step == 1:
            print(f"  Step {step:2d}: x = {x.item():.4f}, y = {y.item():.4f}")

    print()
    print(f"  ✅ 10 步后 x 从 3.0 降到了 {x.item():.4f}（接近 0）")
    print()

    # [3] 学习率太小
    print("[3] 学习率太小：走得慢")
    print()
    x = torch.tensor(3.0, requires_grad=True)
    lr = 0.01
    for step in range(10):
        y = x**2
        y.backward()
        with torch.no_grad():
            x -= lr * x.grad
        x.grad.zero_()
    print(f"  学习率 {lr}，10 步后 x = {x.item():.4f}（还离 0 很远）")
    print("  学习率太小，需要很多步才能收敛。")
    print()

    # [4] 学习率太大
    print("[4] 学习率太大：容易跳过最低点")
    print()
    x = torch.tensor(3.0, requires_grad=True)
    lr = 0.9
    print(f"  学习率 {lr}：")
    for step in range(1, 6):
        y = x**2
        y.backward()
        with torch.no_grad():
            x -= lr * x.grad
        x.grad.zero_()
        print(f"    Step {step}: x = {x.item():.4f}, y = {y.item():.4f}")
    print("  学习率太大，x 在最低点两边来回跳，甚至可能发散！")
    print()

    # [5] 真实模型中的梯度下降
    print("[5] 真实模型中的梯度下降")
    print()
    print("  上面是一个参数（x）的情况。真实模型有几百万个参数：")
    print()
    print("  1. 前向传播：把数据喂进去，算出 loss")
    print("  2. 反向传播：PyTorch 自动算出每个参数的梯度")
    print("  3. 优化器.step()：每个参数沿梯度反方向走一步")
    print("  4. 重复几百万次，参数就被调到了合适的值")
    print()
    print("  优化器（如 AdamW）比简单的 SGD 更聪明：")
    print("  它会给每个参数自适应调整学习率，还会记住之前的梯度。")
    print()

    # [6] 学习率调度
    print("[6] 学习率调度：先快后慢")
    print()
    print("  实际训练不会用固定学习率，而是：")
    print("  - Warmup：前几百步从 0 慢慢增大（初始参数随机，大步容易崩）")
    print("  - Cosine Decay：后期按余弦曲线缓慢下降（精细收敛）")
    print()
    print("  类比：开车起步慢加速，快到目的地慢刹车。")
    print()

    # 自检
    expect(
        [
            "梯度 = 函数在某点的斜率，指向「上坡」方向",
            "梯度下降 = 沿梯度反方向走一步（减去 学习率×梯度）",
            "学习率太小收敛慢，太大容易跳过最低点",
            "真实模型：前向算 loss → 反向算梯度 → 优化器更新参数",
        ]
    )
    key_points(
        [
            "你不需要手算梯度，PyTorch 的 backward() 自动算好",
            "你只需要选好学习率和优化器",
            "训练 = 梯度下降重复几百万次",
        ]
    )
    print()
    next_step("跑 labs/04_probability.py，看看模型输出为什么叫「概率」")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：y=x² 上三种学习率的下降轨迹。

    与正文 [2][3][4] 同口径：同样的起点 x=3、同样用 ``x -= lr * 2x`` 更新。
    """
    curve = [[round(x / 20, 6), round((x / 20) ** 2, 6)] for x in range(-60, 61)]
    runs = {}
    for lr in (0.05, 0.2, 0.9):
        x = 3.0
        trail = [[round(x, 6), round(x * x, 6)]]
        for _ in range(10):
            x -= lr * 2 * x
            trail.append([round(x, 6), round(x * x, 6)])
        runs[f"lr{lr}"] = trail
    return {
        "id": chart_id or "gradient-descent",
        "curve": curve,
        "runs": runs,
        "start": [3.0, 9.0],
        "steps": 10,
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把第 [4] 段的 `lr = 0.9` 改成 `1.1`"""
EXPECT = """步长因子 `1-2·lr` 变成 -1.2，x 震荡且幅度越来越大（发散）"""
