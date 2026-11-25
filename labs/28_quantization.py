"""Lab 28: 量化——更小的数字，换来什么误差？

实验目标：
- 对比 fp32、int8、4bit 的存储大小
- 计算 per-tensor / per-channel / group-wise 的量化误差
- 观察离群值如何毁掉 per-tensor 量化

用法：
    uv run python labs/28_quantization.py
"""

import torch
import torch.nn.functional as F
from _common import configure_console_output


def quantize(
    tensor: torch.Tensor,
    bits: int = 8,
    granularity: str = "tensor",
    group_size: int = 32,
) -> tuple[torch.Tensor, float]:
    qmax = 2 ** (bits - 1) - 1
    rows, cols = tensor.shape

    if granularity == "tensor":
        scale = tensor.abs().max() / qmax
        scale = scale.clamp_min(1e-8)
        quantized = torch.round(tensor / scale).clamp(-qmax, qmax)
        return quantized * scale, tensor.numel() * bits / 8 + 4

    if granularity == "channel":
        scale = tensor.abs().amax(dim=1, keepdim=True) / qmax
        scale = scale.clamp_min(1e-8)
        quantized = torch.round(tensor / scale).clamp(-qmax, qmax)
        return quantized * scale, tensor.numel() * bits / 8 + rows * 4

    # group-wise：每 group_size 个权重共享一个 scale
    pad = (-cols) % group_size
    padded = F.pad(tensor, (0, pad))
    groups = padded.view(rows, -1, group_size)
    scale = groups.abs().amax(dim=2, keepdim=True) / qmax
    scale = scale.clamp_min(1e-8)
    quantized = torch.round(groups / scale).clamp(-qmax, qmax)
    restored = (quantized * scale).view(rows, -1)[:, :cols]
    group_count = groups.shape[0] * groups.shape[1]
    return restored, tensor.numel() * bits / 8 + group_count * 4


def report(label: str, original: torch.Tensor, restored: torch.Tensor, storage: float) -> None:
    error = (restored - original).abs()
    print(
        f"  {label:<16} max_error={error.max():.5f}  mean_error={error.mean():.5f}  "
        f"storage={storage / 1024:.1f} KiB"
    )


def main():
    configure_console_output()
    torch.manual_seed(0)
    print("=" * 70)
    print("  Lab 28: 量化与低比特推理")
    print("=" * 70)
    print()

    weight = torch.randn(64, 128) * 0.3
    weight[0] = weight[0] * 20  # 一行离群值
    fp32_storage = weight.numel() * 4
    print(f"  参数量: {weight.numel():,}，fp32 存储: {fp32_storage / 1024:.1f} KiB")
    print("  其中第 0 行被人为放大 20 倍（模拟离群通道）")
    print()

    print("[1] 8bit：粒度越细，离群值的影响越小")
    for label, granularity, bits in (
        ("per-tensor", "tensor", 8),
        ("per-channel", "channel", 8),
        ("group-32", "group", 8),
        ("group-32 4bit", "group", 4),
    ):
        restored, storage = quantize(weight, bits=bits, granularity=granularity)
        report(f"{label} ({bits}bit)", weight, restored, storage)
    print()

    print("[2] 显存估算（只看权重，十进制 GB）")
    params = 7_000_000_000
    for label, bytes_per_param in (("fp32", 4), ("fp16", 2), ("int8", 1), ("4bit", 0.5)):
        print(f"  {label:<6} {params * bytes_per_param / 1e9:5.1f} GB")
    print("  1 GB = 10^9 字节；若按 GiB（1024^3）算，fp16 约为 13.0 GiB。")
    print("  实际还要加 KV Cache、激活和框架开销。")
    print()

    print("[3] 同样的 4bit，粒度不同，误差也不同（存储按 KiB，1 KiB = 1024 字节）")
    for group_size in (16, 32, 64, 128):
        restored, storage = quantize(weight, bits=4, granularity="group", group_size=group_size)
        error = (restored - weight).abs()
        print(
            f"  group_size={group_size:<4} max_error={error.max():.5f}  "
            f"mean_error={error.mean():.5f}  storage={storage / 1024:.1f} KiB"
        )
    print()
    print("结论：量化省的是显存和带宽，代价是数值误差；")
    print("      离群值会撑大 scale，粒度越细越能把它隔离在局部。")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：量化格点、离群值与各粒度的误差。

    与正文 [1][3] 同口径：同一份带离群通道的权重、同一个 quantize 函数。
    """
    torch.manual_seed(0)
    weight = torch.randn(64, 128) * 0.3
    weight[0] = weight[0] * 20
    rows = []
    for label, granularity, bits in (
        ("per-tensor", "tensor", 8),
        ("per-channel", "channel", 8),
        ("group-32", "group", 8),
        ("group-32 4bit", "group", 4),
    ):
        restored, storage = quantize(weight, bits=bits, granularity=granularity)
        error = (restored - weight).abs()
        rows.append(
            {
                "label": label,
                "bits": bits,
                "max_error": round(float(error.max()), 6),
                "mean_error": round(float(error.mean()), 6),
                "storage_kib": round(storage / 1024, 4),
            }
        )
    # 一行离群值撑大 scale 的直观证据：同一行里各点的量化格点。
    outlier = weight[0][:8].tolist()
    restored, _ = quantize(weight, bits=8, granularity="tensor")
    restored_row = restored[0][:8].tolist()
    restored4, _ = quantize(weight, bits=4, granularity="tensor")
    restored_row_4bit = restored4[0][:8].tolist()
    # 4bit 的格点密度（只有 15 个可用值）与 8bit（255 个）。
    grids = []
    for bits in (8, 4):
        qmax = 2 ** (bits - 1) - 1
        grids.append({"bits": bits, "levels": qmax * 2 + 1})
    return {
        "id": chart_id or "quantize-grid",
        "weight_shape": list(weight.shape),
        "fp32_kib": round(weight.numel() * 4 / 1024, 4),
        "rows": rows,
        "outlier_row": [round(value, 6) for value in outlier],
        "restored_row": [round(value, 6) for value in restored_row],
        "restored_row_4bit": [round(value, 6) for value in restored_row_4bit],
        "grids": grids,
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 per-channel 那行的 `bits` 从 `8` 改成 `4`"""
EXPECT = """`max_error` 从约 0.08 跳到约 1.45；`mean_error` 反而和 per-tensor 8bit 接近，说明位宽比粒度更致命"""
