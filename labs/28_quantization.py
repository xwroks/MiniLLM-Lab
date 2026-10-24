"""Lab 28: 量化——更小的数字，换来什么误差？

实验目标：
- 对比 fp32 与 int8 对称量化的存储大小
- 计算量化/反量化后的最大误差和平均误差
- 理解 per-tensor 与 per-channel 的差异

用法：
    uv run python labs/28_quantization.py
"""

import sys
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

import torch

from core.output import configure_console_output


def quantize_int8(tensor: torch.Tensor, per_channel: bool = False) -> torch.Tensor:
    if per_channel:
        scale = tensor.abs().amax(dim=1, keepdim=True) / 127.0
    else:
        scale = tensor.abs().max() / 127.0
    scale = scale.clamp_min(1e-8)
    quantized = torch.round(tensor / scale).clamp(-127, 127).to(torch.int8)
    return quantized, scale


def main():
    configure_console_output()
    torch.manual_seed(0)
    print("=" * 62)
    print("  Lab 28: 量化与高效推理")
    print("=" * 62)
    print()

    weight = torch.randn(128, 256) * 0.5
    fp32_bytes = weight.numel() * 4
    int8_bytes = weight.numel() * 1
    print(f"  参数量: {weight.numel():,}")
    print(f"  fp32: {fp32_bytes / 1024:.1f} KiB; int8: {int8_bytes / 1024:.1f} KiB")
    print()

    for label, per_channel in (("per-tensor", False), ("per-channel", True)):
        quantized, scale = quantize_int8(weight, per_channel=per_channel)
        restored = quantized.float() * (scale if per_channel else scale)
        error = (restored - weight).abs()
        print(f"  {label:<11} max_error={error.max():.5f}  mean_error={error.mean():.5f}")
    print()
    print("结论：量化省的是显存和带宽，代价是数值误差；")
    print("      权重分布越不均匀，越需要更细的 scale（如 per-channel）。")


if __name__ == "__main__":
    main()
