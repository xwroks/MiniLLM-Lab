"""
Lab 06: 激活函数——给神经网络注入非线性

实验目标：
- 理解为什么需要激活函数（没有它就是线性变换）
- 对比 Sigmoid / Tanh / ReLU / GELU 四种激活函数
- 用 ASCII 迷你曲线看清形状，用网格梯度看清梯度分布
- 理解梯度消失问题
- 分清 GELU 与 SwiGLU（本项目生产架构用 SwiGLU）

用法：
    uv run python labs/06_activation.py
"""

import sys

import torch
from _common import banner, check, configure_console_output, expect, key_points, next_step

BLOCKS = "▁▂▃▄▅▆▇█"
ASCII_BLOCKS = ".:-=+*#%@"


def curve_blocks() -> str:
    """方块字符在 GBK 终端里会变乱码，编码不支持时退回 ASCII 字符。"""
    encoding = getattr(sys.stdout, "encoding", None) or "utf-8"
    try:
        BLOCKS.encode(encoding)
    except (LookupError, UnicodeEncodeError):
        return ASCII_BLOCKS
    return BLOCKS


def mini_curve(values: torch.Tensor) -> str:
    """把一串数值画成迷你曲线：每个采样点一个字符，按自身最小/最大值归一化。"""
    numbers = [float(value) for value in values]
    blocks = curve_blocks()
    lowest = min(numbers)
    highest = max(numbers)
    span = highest - lowest
    if span == 0:
        return blocks[0] * len(numbers)
    levels = [round((number - lowest) / span * (len(blocks) - 1)) for number in numbers]
    return "".join(blocks[level] for level in levels)


def main():
    configure_console_output()
    banner("Lab 06: 激活函数")
    print("如果没有激活函数，神经网络不管多少层都等价于一层线性变换。")
    print("激活函数给网络注入了非线性，让它能学习复杂的模式。")
    print()

    # [1] 为什么需要激活函数
    print("[1] 为什么需要激活函数？")
    print()
    print("  两层线性变换：y = W2 × (W1 × x) = (W2×W1) × x = W × x")
    print("  结果还是一层线性变换！多层没有意义。")
    print()
    print("  加入激活函数后：y = W2 × ReLU(W1 × x)")
    print("  ReLU 打破了线性，多层才能表达复杂函数。")
    print()

    # [2] 四种激活函数对比
    print("[2] 四种激活函数对比")
    print()
    x = torch.linspace(-6.0, 6.0, 21)  # 21 个等间距采样点，覆盖 [-6, 6]

    sigmoid = torch.sigmoid(x)
    tanh = torch.tanh(x)
    relu = torch.relu(x)
    gelu = torch.nn.functional.gelu(x)

    print(f"  {'输入':>6} | {'Sigmoid':>8} | {'Tanh':>8} | {'ReLU':>8} | {'GELU':>8}")
    print(f"  {'-' * 6}-+-{'-' * 8}-+-{'-' * 8}-+-{'-' * 8}-+-{'-' * 8}")
    for i in range(len(x)):
        print(
            f"  {x[i]:6.1f} | {sigmoid[i]:8.4f} | {tanh[i]:8.4f} | {relu[i]:8.4f} | {gelu[i]:8.4f}"
        )
    print()
    print("  ASCII 迷你曲线（每列一个采样点，从左到右 x = -6 → 6）：")
    for name, values in (
        ("Sigmoid", sigmoid),
        ("Tanh   ", tanh),
        ("ReLU   ", relu),
        ("GELU   ", gelu),
    ):
        low = float(values.min())
        high = float(values.max())
        print(f"    {name}: {mini_curve(values)}   取值范围 [{low:6.3f}, {high:6.3f}]")
    print()
    print("  每条曲线按自己的最小/最大值归一化：看形状，高度看后面的区间。")
    print("  ReLU 一眼可见——负半轴贴地，正半轴是一条直线。")
    print("  Sigmoid/Tanh 两端被压平（饱和），GELU 则是 ReLU 的平滑版。")
    print()

    # [3] 各激活函数特点
    print("[3] 各激活函数的特点")
    print()
    print("  Sigmoid: 输出 (0,1)，可以当概率用。但输入大/小时梯度接近0，")
    print("           会导致梯度消失。早期神经网络常用，现在少用。")
    print()
    print("  Tanh:    输出 (-1,1)，以0为中心。比Sigmoid好，但仍有梯度消失。")
    print()
    print("  ReLU:    输入>0时输出=输入，否则=0。计算简单，梯度不会消失")
    print("           （正区间）。但负区间梯度为0，可能神经元死亡。")
    print("           大多数神经网络的默认选择。")
    print()
    print("  GELU:    高斯误差线性单元。平滑版的ReLU，在0附近有渐变。")
    print("           Transformer（GPT/BERT）用的就是 GELU！")
    print()

    # [4] 梯度消失演示
    print("[4] 梯度消失：Sigmoid 的问题")
    print()
    x_large = torch.tensor(10.0, requires_grad=True)
    y = torch.sigmoid(x_large)
    y.backward()
    print(f"  输入 x=10（很大），Sigmoid 输出 = {y.item():.6f}（接近1）")
    print(f"  梯度 = {x_large.grad.item():.6f}（几乎为0！）")
    print()
    x_small = torch.tensor(-10.0, requires_grad=True)
    y = torch.sigmoid(x_small)
    y.backward()
    print(f"  输入 x=-10（很小），Sigmoid 输出 = {y.item():.6f}（接近0）")
    print(f"  梯度 = {x_small.grad.item():.6f}（几乎为0！）")
    print()
    print("  梯度接近0意味着：多层堆叠后，梯度传不到前面的层，")
    print("  前面的层无法学习。这就是梯度消失问题。")
    print()

    # [5] ReLU 的梯度
    print("[5] ReLU 没有梯度消失（正区间）")
    print()
    x_pos = torch.tensor(5.0, requires_grad=True)
    y = torch.relu(x_pos)
    y.backward()
    print(f"  输入 x=5，ReLU 输出 = {y.item():.1f}")
    print(f"  梯度 = {x_pos.grad.item():.1f}（恒为1，不会消失！）")
    print()
    print("  这就是 ReLU 成为默认选择的原因：简单且不会梯度消失。")
    print()

    # [6] 在网格上批量算梯度
    print("[6] 在网格上批量算梯度（一次 backward 拿到 21 个点的梯度）")
    print()
    grid_grads = {}
    for name, fn in (
        ("Sigmoid", torch.sigmoid),
        ("Tanh", torch.tanh),
        ("ReLU", torch.relu),
        ("GELU", torch.nn.functional.gelu),
    ):
        leaf = x.clone().requires_grad_(True)
        fn(leaf).sum().backward()
        grid_grads[name] = leaf.grad
    print(f"  {'输入':>6} | {'Sigmoid':>10} | {'Tanh':>10} | {'ReLU':>10} | {'GELU':>10}")
    print(f"  {'-' * 6}-+-{'-' * 10}-+-{'-' * 10}-+-{'-' * 10}-+-{'-' * 10}")
    for idx in (0, 5, 10, 15, 20):
        row = "".join(
            f" | {grid_grads[name][idx]:10.6f}" for name in ("Sigmoid", "Tanh", "ReLU", "GELU")
        )
        print(f"  {x[idx]:6.1f}{row}")
    print()
    print("  梯度迷你曲线（同样按各自范围归一化）：")
    for name in ("Sigmoid", "Tanh", "ReLU", "GELU"):
        grads = grid_grads[name]
        low = float(grads.min())
        high = float(grads.max())
        print(f"    {name:<8}: {mini_curve(grads)}   取值范围 [{low:7.4f}, {high:7.4f}]")
    print()
    print("  Sigmoid/Tanh 的梯度在两端趋近 0（这就是梯度消失），")
    print("  ReLU 的梯度在负半轴恒为 0、正半轴恒为 1，GELU 则处处平滑。")
    print()

    # [7] 大模型用什么
    print("[7] 大模型用什么激活函数？")
    print()
    print("  GPT 系列: GELU")
    print("  LLaMA 系列: SwiGLU（用 SiLU 当门控的 FFN 结构，不是单个激活函数）")
    print("  早期BERT: GELU")
    print("  CNN（图像）: ReLU")
    print()
    print("  本项目生产架构的 FFN 用的是 SwiGLU（SiLU 门控）；")
    print("  早期 GPT/BERT 系列用 GELU——两者都是平滑激活，但 SwiGLU 多了一路门控。")
    print()

    # 自检
    # 自校验：激活函数的关键性质
    # 不同平台的 torch.linspace 在区间中点可能给出 ±1e-7 而非精确 0.0，
    # 不能依赖 x == 0.0 恰好命中；取离 0 最近的采样点作为 x=0 的近似。
    zero_index = int(x.abs().argmin().item())
    check(abs(sigmoid[zero_index].item() - 0.5) < 1e-6, "sigmoid(0) = 0.5")
    check(
        relu[0].item() == 0.0 and relu[-1].item() == x[-1].item(),
        "ReLU 负半轴归零、正半轴原样",
    )
    check(abs(x_large.grad.item() - 0.0000454) < 1e-5, "sigmoid(10) 处梯度趋近 0")
    check(
        grid_grads["ReLU"][-1].item() > 0.9,
        "网格上 ReLU 正半轴的梯度约为 1",
    )
    check(
        grid_grads["Sigmoid"][zero_index].item() > grid_grads["Sigmoid"][0].item(),
        "网格上 Sigmoid 的梯度在 x=0 处最大，两端更小",
    )
    expect(
        [
            "没有激活函数，多层网络等价于一层",
            "Sigmoid/Tanh 有梯度消失问题",
            "ReLU 简单高效，正区间梯度恒为1",
            "GELU 是 GPT/BERT 等 Transformer 的常用选择",
            "ASCII 迷你曲线能一眼看出形状，网格梯度能看出梯度在哪",
        ]
    )
    key_points(
        [
            "激活函数 = 非线性的来源",
            "选择激活函数会影响训练稳定性和效果",
            "迷你曲线看形状，网格梯度看训练信号往哪传",
            "大模型常用 GELU，或把 SiLU 当门控的 SwiGLU 前馈层",
        ]
    )
    print()
    next_step()


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：四种激活函数的取值与导数。

    导数用 PyTorch 自动微分算（与正文 [4] 的 ``y.backward()`` 同一套），
    不是手写公式，所以图上的曲线和脚本算出来的梯度一致。
    """
    xs = [round(-6 + i * 0.25, 6) for i in range(49)]
    values = {}
    grads = {}
    for name, fn in (
        ("sigmoid", torch.sigmoid),
        ("tanh", torch.tanh),
        ("relu", torch.relu),
        ("gelu", torch.nn.functional.gelu),
    ):
        value_points = []
        grad_points = []
        for x in xs:
            xv = torch.tensor(x, requires_grad=True)
            out = fn(xv)
            out.backward()
            value_points.append([x, round(float(out.item()), 6)])
            grad_points.append([x, round(float(xv.grad.item()), 6)])
        values[name] = value_points
        grads[name] = grad_points
    # 图里要显示 10 层连乘的量级，必须用未四舍五入的导数；
    # 只保留 6 位会给 10 次幂带来约 9% 的误差（3.41e-44 vs 3.73e-44）。
    sigmoid_10 = float(torch.sigmoid(torch.tensor(10.0)))
    saturated_grad = sigmoid_10 * (1 - sigmoid_10)
    return {
        "id": chart_id or "activation-gradients",
        "xs": xs,
        "values": values,
        "grads": grads,
        "saturated_grad": round(saturated_grad, 6),
        "saturated_grad_10": saturated_grad**10,
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 ReLU 换成 tanh"""
EXPECT = """负半轴不再为 0，曲线更平滑"""
