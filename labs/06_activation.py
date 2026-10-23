"""
Lab 06: 激活函数——给神经网络注入非线性

实验目标：
- 理解为什么需要激活函数（没有它就是线性变换）
- 对比 Sigmoid / Tanh / ReLU / GELU 四种激活函数
- 理解梯度消失问题
- 知道 Transformer 用的是 GELU

用法：
    uv run python labs/06_activation.py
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
    print("  Lab 06: 激活函数")
    print("=" * 60)
    print()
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
    x = torch.tensor([-2.0, -1.0, -0.5, 0.0, 0.5, 1.0, 2.0])

    sigmoid = torch.sigmoid(x)
    tanh = torch.tanh(x)
    relu = torch.relu(x)
    gelu = torch.nn.functional.gelu(x)

    print(f"  {'输入':>6} | {'Sigmoid':>8} | {'Tanh':>8} | {'ReLU':>8} | {'GELU':>8}")
    print(f"  {'-'*6}-+-{'-'*8}-+-{'-'*8}-+-{'-'*8}-+-{'-'*8}")
    for i in range(len(x)):
        print(f"  {x[i]:6.1f} | {sigmoid[i]:8.4f} | {tanh[i]:8.4f} | {relu[i]:8.4f} | {gelu[i]:8.4f}")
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

    # [6] 大模型用什么
    print("[6] 大模型用什么激活函数？")
    print()
    print("  GPT 系列: GELU")
    print("  LLaMA 系列: SwiGLU（GELU的变体，效果更好）")
    print("  早期BERT: GELU")
    print("  CNN（图像）: ReLU")
    print()
    print("  本项目的模型用的是 GELU，和 GPT 一致。")
    print()

    # 自检
    print("=" * 60)
    print("  ✅ 你应该看到：")
    print("=" * 60)
    print()
    print("  1. 没有激活函数，多层网络等价于一层")
    print("  2. Sigmoid/Tanh 有梯度消失问题")
    print("  3. ReLU 简单高效，正区间梯度恒为1")
    print("  4. GELU 是 Transformer 的标准选择")
    print()
    print("  💡 关键理解：")
    print("     - 激活函数 = 非线性的来源")
    print("     - 选择激活函数会影响训练稳定性和效果")
    print("     - 大模型普遍使用 GELU 或其变体")
    print()
    print("  👉 下一步：跑 labs/07_loss_function.py，看看模型用什么标准衡量对错")
    print()


if __name__ == "__main__":
    main()
