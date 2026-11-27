"""
Lab 07: 损失函数——模型用什么标准衡量对错

实验目标：
- 理解损失函数就是模型的扣分标准
- 对比 MSE（回归）和 MAE（回归）
- 理解为什么大模型用交叉熵
- 看到损失如何指导梯度下降

用法：
    uv run python labs/07_loss_function.py
"""

import math

import torch
import torch.nn.functional as F
from _common import (
    banner,
    check,
    configure_console_output,
    display_values,
    expect,
    key_points,
    next_step,
)


def main():
    configure_console_output()
    banner("Lab 07: 损失函数")
    print("损失函数告诉模型：你这次预测错了多少分。")
    print("分数越高（loss越大），错得越离谱，模型就要调整更多。")
    print()

    # [1] 什么是损失函数
    print("[1] 什么是损失函数？")
    print()
    print("  预测 → 和正确答案比较 → 算出一个数字（loss）")
    print("  loss 越大，错得越远；loss = 0，完全正确。")
    print("  训练的目标：让 loss 不断变小。")
    print()

    # [2] MSE：回归任务的损失
    print("[2] MSE（均方误差）——预测数字时用")
    print()
    print("  公式：MSE = 平均(预测值 - 真实值)²")
    print()
    pred = torch.tensor([2.5, 0.5, 1.8])
    target = torch.tensor([3.0, 1.0, 2.0])
    mse = F.mse_loss(pred, target)
    # 打印时保留 2 位小数；MSE/MAE 仍用原始 float32 计算。
    print(f"  预测值: {display_values(pred.tolist())}")
    print(f"  真实值: {display_values(target.tolist())}")
    print(f"  误差:   {display_values((pred - target).tolist())}")
    print(f"  MSE = (0.5² + 0.5² + 0.2²)/3 = {mse.item():.4f}")
    print()
    print("  适用场景：预测房价、温度、年龄等连续数值。")
    print()

    # [3] MAE：回归任务的另一种损失
    print("[3] MAE（平均绝对误差）——大错误按差值本身惩罚")
    print()
    print("  公式：MAE = 平均|预测值 - 真实值|")
    print()
    abs_error = (pred - target).abs()
    mae = F.l1_loss(pred, target)
    print(f"  预测值: {display_values(pred.tolist())}")
    print(f"  真实值: {display_values(target.tolist())}")
    print(f"  绝对误差: {display_values(abs_error.tolist())}")
    print(f"  MAE = (0.5 + 0.5 + 0.2)/3 = {mae.item():.4f}")
    print()
    print(f"  同一批预测：MSE = {mse.item():.4f}，MAE = {mae.item():.4f}")
    print("  （这批误差都不到 1，平方之后变小，所以这里 MSE < MAE）")
    print()
    print("  真正的差别在大错误上。把第一个预测从 2.5 改成 10.0：")
    big_pred = torch.tensor([10.0, 0.5, 1.8])
    big_mse = F.mse_loss(big_pred, target)
    big_mae = F.l1_loss(big_pred, target)
    print(f"    预测值: {display_values(big_pred.tolist())}")
    print(f"    MSE = {big_mse.item():.4f}（平方后被放大）")
    print(f"    MAE = {big_mae.item():.4f}（只按差值本身惩罚）")
    print()
    print("  MAE 对异常值更鲁棒，但 0 点不可导；MSE 处处可导，训练更稳。")
    print("  大模型做的是分类，用的是交叉熵，不是这两种。")
    print()

    # [4] 交叉熵：分类任务的损失
    print("[4] 交叉熵——预测类别时用")
    print()
    print("  大模型预测下一个词，就是分类任务（词表里选一个词）。")
    print("  所以大模型用交叉熵损失！")
    print()
    # 3个样本，5个类别
    logits = torch.tensor(
        [
            [2.0, 1.0, 0.5, 0.3, 0.1],  # 样本1
            [0.5, 2.5, 1.0, 0.2, 0.3],  # 样本2
            [0.1, 0.2, 0.3, 2.0, 1.0],  # 样本3
        ]
    )
    targets = torch.tensor([0, 1, 3])  # 正确类别
    ce = F.cross_entropy(logits, targets)
    print("  3个样本，每个预测5个类别的分数")
    print(f"  正确类别: {targets.tolist()}")
    print(f"  交叉熵损失: {ce.item():.4f}")
    print()

    # [5] 手算交叉熵验证
    print("[5] 手算验证第一个样本")
    print()
    probs = F.softmax(logits[0], dim=0)
    correct_prob = probs[targets[0]].item()

    manual_ce = -math.log(correct_prob)
    print("  样本1正确类别是第0类")
    print(f"  Softmax后第0类概率 = {correct_prob:.4f}")
    print(f"  -log(概率) = {manual_ce:.4f}")
    print("  （3个样本平均后就是总loss，和上面一致）")
    print()

    # [6] MSE vs 交叉熵
    print("[6] 为什么分类不用 MSE？")
    print()
    print("  MSE 假设误差是正态分布，适合回归。")
    print("  交叉熵假设输出是概率分布，适合分类。")
    print()
    print("  用MSE做分类的问题：")
    print("  - 正确类别应该输出1，其他输出0，约束太硬")
    print("  - 梯度在饱和区很小，训练慢")
    print("  - 交叉熵对错误预测的惩罚更合理")
    print()

    # [7] 损失如何指导训练
    print("[7] 损失如何指导梯度下降")
    print()
    print("  完整流程：")
    print("  1. 前向传播：输入 → 模型 → 预测")
    print("  2. 算损失：预测 vs 真实 → loss")
    print("  3. 反向传播：loss 对每个参数求梯度")
    print("  4. 更新参数：沿梯度反方向走一步")
    print("  5. 重复")
    print()
    print("  损失是整个训练的指挥棒：它告诉模型哪里错了，错多少。")
    print()

    # [8] 大模型的损失
    print("[8] 大模型的损失")
    print()
    print("  GPT训练时，每个位置都要预测下一个词：")
    print("  输入: 人工智 → 预测: 能")
    print("  输入: 人工智能 → 预测: 将")
    print("  ...")
    print("  每个位置算一个交叉熵，全部平均就是总loss。")
    print()
    print("  训练初期loss ~8-10（随机猜测），训练后降到 ~2-3。")
    print()

    # 自检
    # 自校验：MSE 手算与 PyTorch 一致
    check(abs(mse.item() - 0.18) < 1e-6, "MSE = 0.18")
    check(abs(mae.item() - 0.4) < 1e-6, "MAE = 0.4（平均绝对误差与手算一致）")
    check(big_mse.item() > big_mae.item(), "大误差时 MSE > MAE（平方放大了惩罚）")
    check(
        abs(manual_ce - F.cross_entropy(logits[0:1], targets[0:1]).item()) < 1e-6,
        "手算交叉熵与该样本的 PyTorch 值一致",
    )
    check(ce.item() > 0, "交叉熵是平均损失，数值大于 0")
    expect(
        [
            "损失函数 = 模型的扣分标准",
            "MSE 用于回归（预测数字），交叉熵用于分类（预测类别）",
            "MAE 也是回归损失：对异常值更鲁棒，但 0 点不可导",
            "大模型是分类任务，用交叉熵",
            "损失指导梯度下降，让模型不断改进",
        ]
    )
    key_points(
        [
            "选对损失函数是训练成功的前提",
            "loss 下降 = 模型在进步",
            "交叉熵 + Softmax 是分类的黄金组合",
        ]
    )
    print()
    next_step("跑 labs/08_backprop.py，看看梯度是怎么算出来的")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：三种损失随正确类概率 p 的变化。

    口径与正文一致：交叉熵 = -log(p)（正文 [5] 的手算方式）、
    MAE = |1 - p|、MSE = (1 - p)²；另外给出正文 [4] 那组 logits 的 softmax 分布，
    用来解释「p 是从哪来的」。
    """
    if chart_id == "loss-logits-vs-prob":
        # 正文 [6]：用 MSE 做分类时梯度被 sigmoid 压扁。
        # 交叉熵对 logit 的梯度 = p − y；MSE 对 logit 的梯度 = 2(p−y)·p·(1−p)。
        ce_grad = []
        mse_grad = []
        for index in range(1, 100):
            p = index / 100
            ce_grad.append([p, round(abs(p - 1.0), 6)])
            mse_grad.append([p, round(abs(2 * (p - 1.0) * p * (1 - p)), 6)])
        return {
            "id": "loss-logits-vs-prob",
            "target": 1.0,
            "curves": {"ce": ce_grad, "mse": mse_grad},
            "peaks": {
                "ce": max(point[1] for point in ce_grad),
                "mse": max(point[1] for point in mse_grad),
            },
        }

    ce = []
    mae = []
    mse = []
    for index in range(1, 101):
        p = index / 100
        ce.append([round(p, 4), round(-math.log(p), 6) + 0.0])
        mae.append([round(p, 4), round(abs(1 - p), 6)])
        mse.append([round(p, 4), round((1 - p) ** 2, 6)])
    logits = torch.tensor([2.0, 1.0, 0.5, 0.3, 0.1])
    distribution = F.softmax(logits, dim=0)
    return {
        "id": "loss-curves",
        "ce": ce,
        "mae": mae,
        "mse": mse,
        "softmax_example": {
            "probs": [round(value, 6) for value in distribution.tolist()],
            "target": 0,
        },
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 MSE 换成交叉熵"""
EXPECT = """对「自信的错误」惩罚更重"""
