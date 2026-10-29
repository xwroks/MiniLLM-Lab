"""
Lab 35: 硬件自适应与评估框架

实验目标：
- 看到精度决策的三条分支：CPU 固定 fp32、新卡 bf16、老卡 fp16 + GradScaler
- 用「目标等效 batch」反推梯度累积步数，理解小显存也能凑出大 batch
- 用「显存模型」模拟实测校准：从理论值往下探测，留出安全余量
- 看到评估必须按「有效 token 加权」，而不是按 batch 平均

用法：
    uv run python labs/35_hardware_eval.py
"""

import math
from dataclasses import dataclass

from _common import banner, check, configure_console_output, expect, key_points, next_step


# ============================================
# 1. 硬件画像（真实实现会探测 CUDA；这里用可复现的模拟值）
# ============================================
@dataclass(frozen=True)
class MockHardware:
    has_cuda: bool
    total_vram_gb: float
    compute_major: int
    supports_bf16: bool
    sdpa_flash: bool
    fused_adamw: bool


CPU = MockHardware(False, 0.0, 0, False, False, False)
AMPERE = MockHardware(True, 8.0, 8, True, True, True)
OLDER_GPU = MockHardware(True, 6.0, 7, False, False, False)


def resolve_precision(hardware: MockHardware, preference: str = "auto"):
    """返回 (precision, use_amp, use_grad_scaler)。"""
    if not hardware.has_cuda:
        return "fp32", False, False
    if preference == "fp32":
        return "fp32", False, False
    if preference == "bf16":
        if hardware.supports_bf16:
            return "bf16", True, False
        return "fp32", False, False  # 用户要 bf16 但硬件不支持：退回 fp32 而不是硬上
    if hardware.supports_bf16:
        return "bf16", True, False
    return "fp16", True, True  # 老卡：fp16 必须配 GradScaler


def compute_accumulation_steps(micro_batch: int, target_effective: int) -> int:
    """把 micro batch 凑成目标等效 batch 需要几步累积（向上取整）。"""
    return max(1, math.ceil(target_effective / max(1, micro_batch)))


# ============================================
# 2. 显存模型 + 实测校准
# ============================================
BASE_GB = 1.2  # 权重 + 优化器 + 固定开销
PER_SAMPLE_GB = 0.08  # 每条样本的激活


def vram_usage(micro_batch: int) -> float:
    return BASE_GB + PER_SAMPLE_GB * micro_batch


def calibrate_micro_batch(theoretical: int, usable_vram_gb: float, safety: float = 0.90) -> int:
    """从理论值往下试，返回第一个放得下的 batch（留出安全余量）。"""
    candidate = max(1, theoretical)
    while candidate > 1 and vram_usage(candidate) > usable_vram_gb * safety:
        candidate //= 2
    return max(1, candidate)


# ============================================
# 3. 评估：按有效 token 加权
# ============================================
def naive_mean(losses: list[float]) -> float:
    return sum(losses) / len(losses)


def weighted_mean(losses: list[float], tokens: list[int]) -> float:
    total = sum(tokens)
    return sum(loss * weight for loss, weight in zip(losses, tokens, strict=True)) / total


def safe_perplexity(loss: float, limit: float = 20.0) -> float:
    return math.exp(min(loss, limit))


def preference_accuracy(chosen: list[float], rejected: list[float]) -> float:
    wins = sum(1 for c, r in zip(chosen, rejected, strict=True) if c > r)
    return wins / len(chosen)


def main():
    configure_console_output()
    banner("Lab 35: 硬件自适应与评估框架")
    print("同一份代码，在 CPU / 新卡 / 老卡上必须都能跑，而且都用对精度。")
    print("训练完还要能算对指标——评估的第一个坑就是「怎么加权」。")
    print()

    # [1] 精度决策
    print("[1] 精度决策：设备与架构决定分支")
    for label, hardware in (("CPU", CPU), ("Ampere 8GB", AMPERE), ("老卡 6GB", OLDER_GPU)):
        precision, amp, scaler = resolve_precision(hardware)
        print(f"  {label:<12} → {precision:<5} use_amp={amp!s:<5} grad_scaler={scaler}")
    check(resolve_precision(CPU)[0] == "fp32", "CPU 固定 fp32")
    check(resolve_precision(AMPERE)[0] == "bf16", "支持 bf16 的卡优先 bf16")
    check(resolve_precision(OLDER_GPU)[0] == "fp16", "不支持 bf16 的卡用 fp16")
    check(resolve_precision(OLDER_GPU)[2] is True, "fp16 必须配 GradScaler")
    print()

    # [2] 梯度累积
    print("[2] 梯度累积：用小 micro batch 凑目标等效 batch")
    for micro in (2, 4, 8):
        steps = compute_accumulation_steps(micro, 32)
        print(f"  micro={micro:>2} → 累积 {steps:>2} 步 → 等效 batch={micro * steps}")
    check(compute_accumulation_steps(2, 32) == 16, "micro=2、目标 32 需要累积 16 步")
    check(compute_accumulation_steps(4, 32) == 8, "micro=4、目标 32 需要累积 8 步")
    print()

    # [3] 实测校准
    print("[3] 显存校准：理论值放不下就减半，留 10% 余量")
    usable = 8.0
    theoretical = 128
    measured = calibrate_micro_batch(theoretical, usable, safety=0.90)
    print(f"  理论 batch={theoretical}，估算显存 {vram_usage(theoretical):.2f} GB")
    print(f"  可用显存 {usable:.1f} GB × 0.90 = {usable * 0.9:.2f} GB")
    print(f"  校准后 batch={measured}，估算显存 {vram_usage(measured):.2f} GB")
    check(vram_usage(measured) <= usable * 0.90, "校准结果落在安全区间内")
    check(measured < theoretical, "校准确实把 batch 降下来了")
    print()

    # [4] 按 token 加权 vs 按 batch 平均
    print("[4] 评估加权：两种算法差多少")
    losses = [1.0, 3.0]
    tokens = [100, 10]
    naive = naive_mean(losses)
    weighted = weighted_mean(losses, tokens)
    print("  两个 batch：loss=1.0（100 token）、loss=3.0（10 token）")
    print(f"  按 batch 平均: {naive:.4f}")
    print(f"  按 token 加权: {weighted:.4f}")
    check(abs(weighted - 1.1818) < 1e-3, "按有效 token 加权得到 1.18")
    check(weighted < naive, "短样本不该和长样本等权")
    print()

    # [5] perplexity 与偏好准确率
    print("[5] 指标：perplexity 与偏好准确率")
    ppl = safe_perplexity(weighted)
    print(f"  perplexity = exp({weighted:.4f}) = {ppl:.4f}")
    check(abs(ppl - math.exp(weighted)) < 1e-9, "perplexity 就是 loss 的指数")

    chosen = [1.2, 0.8, 2.1, 0.3]
    rejected = [0.4, 1.0, 1.5, 0.9]
    accuracy = preference_accuracy(chosen, rejected)
    print(f"  偏好准确率 = {accuracy:.1%}（4 对里 2 对 chosen 更高）")
    check(abs(accuracy - 0.5) < 1e-9, "偏好准确率 = chosen 更高的比例")
    print()

    # [6] 结论
    expect(
        [
            "CPU 固定 fp32；支持 bf16 的卡用 bf16；老卡 fp16 + GradScaler",
            "micro batch × 累积步数 ≈ 目标等效 batch",
            "校准从理论值往下减半，直到落进显存安全区间",
            "评估按有效 token 加权，而不是按 batch 平均",
            "perplexity = exp(loss)，偏好准确率 = chosen 更高的比例",
        ]
    )
    key_points(
        [
            "精度决策是「硬件能力 + 用户偏好」的函数，不是一个常量",
            "梯度累积让逻辑 batch 与物理 batch 解耦，小卡也能稳定训练",
            "实测校准比理论公式可靠：理论只用来定起点",
            "指标口径错了，模型再好也会被误判——加权方式必须写清楚",
        ]
    )
    print()
    next_step("跑 labs/36_feature_lifecycle.py，用一个真实功能走完设计→实现→测试→发布")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `calibrate_micro_batch` 的 `safety` 从 `0.90` 改成 `0.50`"""
EXPECT = """校准出的 batch 更小，显存余量更大但吞吐下降"""
