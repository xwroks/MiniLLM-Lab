"""
Lab 22: 梯度下降与优化器

实验目标：
- 理解学习率（步长）对收敛的影响
- 看到 Momentum 在陡峭方向为什么会来回过冲
- 理解 Momentum（动量）如何积累方向、减少震荡
- 理解 Adam 如何为每个参数自适应调整步长

用法：
    uv run python labs/22_optimizers.py
"""

import torch
from _common import banner, check, configure_console_output, expect, key_points, next_step


def loss_fn(point: torch.Tensor) -> float:
    """一个「狭长山谷」：x 方向平坦，y 方向陡峭。"""
    x, y = point[0], point[1]
    return float(0.5 * (x**2 + 20.0 * y**2))


def gradient(point: torch.Tensor) -> torch.Tensor:
    """解析梯度：dL/dx = x，dL/dy = 20y。"""
    x, y = point[0], point[1]
    return torch.tensor([float(x), float(20.0 * y)], dtype=torch.float64)


def run_sgd(lr: float, steps: int, path: list | None = None):
    point = torch.tensor([9.0, 1.0], dtype=torch.float64)
    losses = []
    for _ in range(steps):
        point = point - lr * gradient(point)
        losses.append(loss_fn(point))
        if path is not None:
            path.append([float(point[0]), float(point[1])])
    return point, losses


def run_momentum(lr: float, beta: float, steps: int, path: list | None = None):
    point = torch.tensor([9.0, 1.0], dtype=torch.float64)
    velocity = torch.zeros_like(point)
    losses = []
    for _ in range(steps):
        velocity = beta * velocity + gradient(point)
        point = point - lr * velocity
        losses.append(loss_fn(point))
        if path is not None:
            path.append([float(point[0]), float(point[1])])
    return point, losses


def run_adam(lr: float, steps: int, path: list | None = None):
    point = torch.tensor([9.0, 1.0], dtype=torch.float64)
    first = torch.zeros_like(point)
    second = torch.zeros_like(point)
    beta1, beta2, eps = 0.9, 0.999, 1e-8
    losses = []
    for step in range(1, steps + 1):
        grad = gradient(point)
        first = beta1 * first + (1 - beta1) * grad
        second = beta2 * second + (1 - beta2) * grad**2
        first_hat = first / (1 - beta1**step)
        second_hat = second / (1 - beta2**step)
        point = point - lr * first_hat / (second_hat.sqrt() + eps)
        losses.append(loss_fn(point))
        if path is not None:
            path.append([float(point[0]), float(point[1])])
    return point, losses


def report(name: str, point: torch.Tensor, losses: list[float]):
    print(f"  {name:<20} 最终点=({point[0]: .4f}, {point[1]: .4f})  loss={losses[-1]:.6f}")
    marks = [losses[index] for index in (0, 29, 59, 89, 119) if index < len(losses)]
    print(f"  {'':<20} loss 轨迹: " + " → ".join(f"{value:.4f}" for value in marks))
    print()


def main():
    configure_console_output()
    torch.manual_seed(42)
    banner("Lab 22: 梯度下降与优化器")
    print("损失函数像一个狭长的山谷：x 方向平坦、y 方向陡峭。")
    print("同一个起点，三种优化器的走法完全不同。")
    print()
    print("  目标函数: L(x, y) = 0.5 * (x² + 20y²)，最小值在 (0, 0)")
    print("  起点: (9.0, 1.0)")
    print()

    steps = 120
    print("[1] 三种优化器各走 120 步")
    print()
    sgd_path: list[list[float]] = []
    momentum_path: list[list[float]] = []
    report("SGD (lr=0.04)", *run_sgd(0.04, steps, path=sgd_path))
    report("Momentum (0.9)", *run_momentum(0.02, 0.9, steps, path=momentum_path))
    report("Adam (lr=0.15)", *run_adam(0.15, steps))

    def y_sign_changes(points: list[list[float]]) -> int:
        changes = 0
        previous = 0
        for _, y in points:
            sign = 1 if y > 0 else -1 if y < 0 else 0
            if sign and previous and sign != previous:
                changes += 1
            if sign:
                previous = sign
        return changes

    check(y_sign_changes(sgd_path) == 0, "SGD 在陡峭的 y 方向单调收敛")
    check(y_sign_changes(momentum_path) > 0, "Momentum 因惯性在 y 方向来回过冲")
    print("  观察：SGD 在陡峭的 y 方向单调收敛；")
    print("  Momentum 因惯性在 y 方向来回过冲，但整体更快接近谷底；")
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
    expect(
        [
            "SGD 在 y 方向单调收敛，但 x 方向较慢",
            "Momentum 因惯性在 y 方向来回过冲，整体更快接近 (0, 0)",
            "Adam 在狭长山谷里通常最稳、最快",
            "学习率过大时 loss 可能不降反升",
        ]
    )
    key_points(
        [
            "梯度只告诉你方向，学习率决定步长",
            "Momentum = 记住之前的运动方向（惯性）",
            "Adam = 动量 + 每个参数的自适应步长",
            "大模型训练几乎都用 AdamW 这类自适应优化器",
        ]
    )
    print()
    next_step("回到 labs/09_neural_network.py，把优化器换掉试试")


if __name__ == "__main__":
    main()


def chart_data() -> dict:
    """给教程图表用的数据：三种优化器在狭长山谷上的路径与损失轨迹。

    起点、目标函数与超参与正文 [1] 完全一致，图上的轨迹就是实验跑出来的轨迹。
    """
    steps = 120
    runners = (
        ("sgd", run_sgd, {"lr": 0.04}),
        ("momentum", run_momentum, {"lr": 0.02, "beta": 0.9}),
        ("adam", run_adam, {"lr": 0.15}),
    )
    paths: dict[str, list] = {}
    losses: dict[str, list] = {}
    for name, runner, kwargs in runners:
        trail: list = []
        _, trajectory = runner(steps=steps, path=trail, **kwargs)
        paths[name] = trail
        losses[name] = [round(value, 8) for value in trajectory]
    return {
        "id": "optimizer-comparison",
        "objective": "0.5 * (x^2 + 20 * y^2)",
        "start": [9.0, 1.0],
        "paths": paths,
        "losses": losses,
        "final_loss": {name: values[-1] for name, values in losses.items()},
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 SGD 的 `lr` 从 `0.04` 改成 `0.15`（和 Adam 对齐）"""
EXPECT = """y 方向曲率是 20，步长因子 `1-0.15×20<0` 且绝对值大于 1，loss 直接发散"""
