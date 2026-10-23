"""
Lab 22: 梯度下降与优化器

实验目标：
- 理解学习率（步长）对收敛的影响
- 看到 SGD 在「狭长山谷」里为什么来回震荡
- 理解 Momentum（动量）如何积累方向、减少震荡
- 理解 Adam 如何为每个参数自适应调整步长

用法：
    uv run python labs/22_optimizers.py
"""

import sys
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

import torch

from core.output import configure_console_output


def loss_fn(point: torch.Tensor) -> float:
    """一个「狭长山谷」：x 方向平坦，y 方向陡峭。"""
    x, y = point[0], point[1]
    return float(0.5 * (x ** 2 + 20.0 * y ** 2))


def gradient(point: torch.Tensor) -> torch.Tensor:
    """解析梯度：dL/dx = x，dL/dy = 20y。"""
    x, y = point[0], point[1]
    return torch.tensor([float(x), float(20.0 * y)], dtype=torch.float64)


def run_sgd(lr: float, steps: int):
    point = torch.tensor([9.0, 1.0], dtype=torch.float64)
    losses = []
    for _ in range(steps):
        point = point - lr * gradient(point)
        losses.append(loss_fn(point))
    return point, losses


def run_momentum(lr: float, beta: float, steps: int):
    point = torch.tensor([9.0, 1.0], dtype=torch.float64)
    velocity = torch.zeros_like(point)
    losses = []
    for _ in range(steps):
        velocity = beta * velocity + gradient(point)
        point = point - lr * velocity
        losses.append(loss_fn(point))
    return point, losses


def run_adam(lr: float, steps: int):
    point = torch.tensor([9.0, 1.0], dtype=torch.float64)
    first = torch.zeros_like(point)
    second = torch.zeros_like(point)
    beta1, beta2, eps = 0.9, 0.999, 1e-8
    losses = []
    for step in range(1, steps + 1):
        grad = gradient(point)
        first = beta1 * first + (1 - beta1) * grad
        second = beta2 * second + (1 - beta2) * grad ** 2
        first_hat = first / (1 - beta1 ** step)
        second_hat = second / (1 - beta2 ** step)
        point = point - lr * first_hat / (second_hat.sqrt() + eps)
        losses.append(loss_fn(point))
    return point, losses


def report(name: str, point: torch.Tensor, losses: list[float]):
    print(f"  {name:<20} 最终点=({point[0]: .4f}, {point[1]: .4f})  "
          f"loss={losses[-1]:.6f}")
    marks = [losses[index] for index in (0, 29, 59, 89, 119) if index < len(losses)]
    print(f"  {'':<20} loss 轨迹: " + " → ".join(f"{value:.4f}" for value in marks))
    print()


def main():
    configure_console_output()
    print("=" * 60)
    print("  Lab 22: 梯度下降与优化器")
    print("=" * 60)
    print()
    print("损失函数像一个狭长的山谷：x 方向平坦、y 方向陡峭。")
    print("同一个起点，三种优化器的走法完全不同。")
    print()
    print("  目标函数: L(x, y) = 0.5 * (x² + 20y²)，最小值在 (0, 0)")
    print("  起点: (9.0, 1.0)")
    print()

    steps = 120
    print("[1] 三种优化器各走 120 步")
    print()
    report("SGD (lr=0.04)", *run_sgd(0.04, steps))
    report("Momentum (0.9)", *run_momentum(0.02, 0.9, steps))
    report("Adam (lr=0.15)", *run_adam(0.15, steps))

    print("  观察：SGD 在陡峭的 y 方向来回震荡，收敛慢；")
    print("  Momentum 把「下坡方向」累积起来，抵消左右摇摆；")
    print("  Adam 为每个参数维护不同的步长，在平坦/陡峭方向都能走得动。")
    print()

    # [2] 学习率的影响
    print("[2] 学习率太大/太小会怎样（SGD）")
    print()
    for lr in (0.005, 0.05, 0.12):
        point, losses = run_sgd(lr, steps)
        note = ""
        if lr >= 0.12:
            note = "  ⚠️ 在 y 方向反复过冲，甚至可能发散"
        print(f"  lr={lr:<6} 最终 loss={losses[-1]:10.3g}{note}")
    print()
    print("  学习率是「每一步迈多大」：太小走不动，太大跨过谷底。")
    print()

    # [3] 自检
    print("=" * 60)
    print("  ✅ 你应该看到：")
    print("=" * 60)
    print()
    print("  1. SGD 的 loss 下降慢且伴随震荡")
    print("  2. Momentum 比 SGD 更快接近 (0, 0)")
    print("  3. Adam 在狭长山谷里通常最稳、最快")
    print("  4. 学习率过大时 loss 可能不降反升")
    print()
    print("  💡 关键理解：")
    print("     - 梯度只告诉你方向，学习率决定步长")
    print("     - Momentum = 记住之前的运动方向（惯性）")
    print("     - Adam = 动量 + 每个参数的自适应步长")
    print("     - 大模型训练几乎都用 AdamW 这类自适应优化器")
    print()
    print("  👉 下一步：回到 labs/09_neural_network.py，把优化器换掉试试")
    print()


if __name__ == "__main__":
    main()
