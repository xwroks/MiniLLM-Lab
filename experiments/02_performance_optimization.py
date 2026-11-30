"""
对比实验 02：性能优化开关对比（省显存 vs 提速 vs 不损失效果）

实验目标：
    亲手"开关"现代大模型训练里最关键的几项性能优化，直观看到它们各自带来的
    显存、速度、loss 变化，理解 MiniLLM-Lab 默认自动开启它们的原因：

    [A] 注意力实现：手写注意力（物化 seq×seq 矩阵） vs SDPA/Flash Attention（不物化）
    [B] 混合精度 AMP：fp32 vs bf16/fp16（激活值显存减半、矩阵乘更快）
    [C] 梯度检查点 Gradient Checkpointing：用一点重算时间换大量激活显存
    [D] 推理 KV Cache：朴素全量重算 vs 增量缓存（生成长文本越快越明显）

用法：
    uv run python experiments/02_performance_optimization.py

说明：
    - 有 NVIDIA GPU 时：会同时报告"峰值显存(GB)"和"耗时"，差异最明显
    - 只有 CPU 时：显存列显示 N/A，AMP 会被自动跳过（CPU 固定 fp32），
      但注意力实现、梯度检查点的耗时差异、KV Cache 的提速依然能观察到
"""

import statistics
import sys
import time
from pathlib import Path

import torch

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

from core.hardware import (
    RuntimePlan,
    autocast_context,
    detect_hardware,
    make_grad_scaler,
    resolve_device,
)
from core.output import configure_console_output
from llm_lab.model.architecture import (
    LLMConfig,
    LLMForCausalLM,
    flash_self_attention,
    generate,
    manual_self_attention,
)


# --------------------------------------------
# 小工具：同步计时、峰值显存
# --------------------------------------------
def sync(device: str):
    """GPU 上必须 synchronize，否则计时会把异步 kernel 的时间算错"""
    if device == "cuda":
        torch.cuda.synchronize()


def reset_peak(device: str):
    if device == "cuda":
        torch.cuda.empty_cache()
        torch.cuda.reset_peak_memory_stats()


def peak_vram_gb(device: str):
    """返回本次区间的峰值显存（GB）；CPU 返回 None"""
    if device == "cuda":
        return torch.cuda.max_memory_allocated() / 1024**3
    return None


def fmt_vram(v):
    return f"{v:.3f} GB" if v is not None else "N/A(CPU)"


def fmt_time(t):
    return f"{t * 1000:.1f} ms"


def bench_repeats(fn, device: str, repeats: int) -> float:
    """跑 repeats 次，返回**中位数**耗时（均值会被偶发的系统毛刺拉飞）。"""
    samples = []
    for _ in range(repeats):
        sync(device)
        start = time.perf_counter()
        fn()
        sync(device)
        samples.append(time.perf_counter() - start)
    return statistics.median(samples)


# --------------------------------------------
# [A] 手写注意力 vs SDPA/Flash Attention
# --------------------------------------------
def bench_attention(device: str, seq_len=256, batch=2, heads=4, head_dim=32, repeats=8):
    print("\n[A] 注意力实现：手写 vs SDPA/Flash Attention")
    print("-" * 60)
    # 这里用 MHA（Q 头数 = KV 头数），便于两种实现用完全相同的 Q/K/V
    q = torch.randn(batch, heads, seq_len, head_dim, device=device)
    k = torch.randn(batch, heads, seq_len, head_dim, device=device)
    v = torch.randn(batch, heads, seq_len, head_dim, device=device)

    def run_sdpa():
        return flash_self_attention(q, k, v, heads, heads, is_causal=True)

    def run_manual():
        return manual_self_attention(q, k, v)

    # 先各跑一次，验证两种实现"数学上等价"
    with torch.no_grad():
        out_sdpa = run_sdpa()
        out_manual = run_manual()
    diff = (out_sdpa.float() - out_manual.float()).abs().max().item()
    print(f"  两种实现输出最大差异: {diff:.2e}（应接近 0，说明数学等价）")

    # 计时 + 显存：SDPA（中位数计时，比均值抗毛刺）
    for _ in range(2):  # warmup
        run_sdpa()
    sync(device)
    reset_peak(device)
    with torch.no_grad():
        sdpa_time = bench_repeats(run_sdpa, device, repeats)
    sdpa_vram = peak_vram_gb(device)

    # 计时 + 显存：手写
    for _ in range(2):
        run_manual()
    sync(device)
    reset_peak(device)
    with torch.no_grad():
        manual_time = bench_repeats(run_manual, device, repeats)
    manual_vram = peak_vram_gb(device)

    print(f"  {'实现':<22}{'单次耗时':<14}{'峰值显存'}")
    print(f"  {'SDPA/Flash(推荐)':<20}{fmt_time(sdpa_time):<14}{fmt_vram(sdpa_vram)}")
    print(f"  {'手写(物化seq×seq)':<19}{fmt_time(manual_time):<14}{fmt_vram(manual_vram)}")
    if manual_time > 1e-9:
        print(
            f"  SDPA 提速约 {manual_time / sdpa_time:.2f}×；"
            f"手写会额外物化 {heads}×{seq_len}×{seq_len} 的分数矩阵（随 seq² 暴涨）"
        )
    return sdpa_time, manual_time


# --------------------------------------------
# [B]+[C] 混合精度 / 梯度检查点（完整模型前向+反向）
# --------------------------------------------
def make_plan(device: str, precision: str, checkpointing: bool) -> RuntimePlan:
    """构造一次训练的运行时计划（CPU 上强制 fp32、不开 AMP）"""
    use_amp = device == "cuda" and precision in ("bf16", "fp16")
    use_scaler = device == "cuda" and precision == "fp16"
    return RuntimePlan(
        device=device,
        precision=precision if device == "cuda" else "fp32",
        use_amp=use_amp,
        use_grad_scaler=use_scaler,
        gradient_checkpointing=checkpointing,
    )


def bench_train_step(model, ids, device, plan, repeats=3):
    """跑 repeats 次 前向+反向（不 step），返回平均耗时、峰值显存、loss"""
    if plan.gradient_checkpointing:
        model.gradient_checkpointing_enable()
    else:
        model.gradient_checkpointing_disable()
    model.train()
    scaler = make_grad_scaler(plan)

    def step_once():
        model.zero_grad(set_to_none=True)
        with autocast_context(plan):
            out = model(ids, labels=ids)
            loss = out["loss"]
        if scaler is not None:
            scaler.scale(loss).backward()
        else:
            loss.backward()
        return loss.item()

    step_once()  # warmup
    sync(device)
    reset_peak(device)
    times = []
    last_loss = 0.0
    for _ in range(repeats):
        sync(device)
        t0 = time.perf_counter()
        last_loss = step_once()
        sync(device)
        times.append(time.perf_counter() - t0)
    elapsed = statistics.median(times)  # 中位数：偶发毛刺不拉飞结论
    return elapsed, peak_vram_gb(device), last_loss


def bench_precision_checkpoint(device: str, hw):
    print("\n[B/C] 混合精度 AMP + 梯度检查点（前向+反向）")
    print("-" * 60)

    # 小模型，CPU 也能快速跑完
    mcfg = LLMConfig(
        hidden_size=128,
        num_layers=4,
        num_heads=4,
        num_kv_heads=4,
        vocab_size=1000,
        max_seq_len=256,
    )
    ids = torch.randint(0, 1000, (4, 256), device=device)

    # 根据硬件决定要对比哪几档
    if device == "cuda":
        amp_precision = "bf16" if hw.supports_bf16 else "fp16"
        configs = [
            ("fp32（无优化）", make_plan(device, "fp32", False)),
            (f"{amp_precision.upper()} AMP", make_plan(device, amp_precision, False)),
            (f"{amp_precision.upper()} AMP+检查点", make_plan(device, amp_precision, True)),
        ]
    else:
        print("  CPU 环境：AMP 自动跳过（固定 fp32），这里对比检查点的时间/空间权衡")
        configs = [
            ("fp32（无优化）", make_plan(device, "fp32", False)),
            ("fp32 + 梯度检查点", make_plan(device, "fp32", True)),
        ]

    results = []
    for name, plan in configs:
        # 每档用相同的初始权重，保证 loss 可比
        torch.manual_seed(123)
        model = LLMForCausalLM(mcfg).to(device)
        elapsed, vram, loss = bench_train_step(model, ids, device, plan)
        results.append((name, elapsed, vram, loss))
        del model

    print(f"  {'配置':<24}{'单次耗时':<13}{'峰值显存':<14}{'Loss'}")
    base_time, base_vram = results[0][1], results[0][2]
    for name, elapsed, vram, loss in results:
        speed = f"{base_time / elapsed:.2f}×" if elapsed > 0 else "-"
        print(f"  {name:<22}{fmt_time(elapsed):<13}{fmt_vram(vram):<14}{loss:.4f}  ({speed})")

    if len(results) >= 3:
        amp_speed = base_time / results[1][1] if results[1][1] > 0 else 0.0
        amp_vram = results[1][2] / base_vram if base_vram else 0.0
        print(
            f"  本机实测：AMP 耗时 {amp_speed:.2f}×（>1 为更快），"
            f"峰值显存 {amp_vram:.2f}×；loss 几乎不变。"
        )
        print("        是否提速取决于 GPU 与张量形状，以上表为准；激活显存通常下降。")
    else:
        print("  CPU 环境：AMP 自动跳过，只能对比梯度检查点的时间/空间权衡。")
    print("        再开梯度检查点，显存进一步下降，代价是慢一些（反向时重算部分前向）。")
    if len(results) >= 2:
        before, after = results[-2][1], results[-1][1]
        if before > 0:
            overhead = (after / before - 1) * 100
            print(
                f"  本机实测：检查点让这一步慢 {overhead:.0f}%（模型越大、层数越多，比例会变化）。"
            )
    return results


# --------------------------------------------
# [D] 推理 KV Cache 开 / 关
# --------------------------------------------
def bench_kv_cache(device: str):
    print("\n[D] 推理 KV Cache：朴素全量重算 vs 增量缓存")
    print("-" * 60)
    mcfg = LLMConfig(
        hidden_size=128,
        num_layers=4,
        num_heads=4,
        num_kv_heads=4,
        vocab_size=1000,
        max_seq_len=256,
    )
    torch.manual_seed(7)
    model = LLMForCausalLM(mcfg).to(device)
    model.eval()

    prompt = torch.randint(0, 1000, (1, 64), device=device)
    new_tokens = 32

    with torch.no_grad():
        # 关 cache
        sync(device)
        t0 = time.perf_counter()
        out_full = generate(
            model, prompt, max_new_tokens=new_tokens, temperature=0.0, use_cache=False
        )
        sync(device)
        full_time = time.perf_counter() - t0

        # 开 cache（temperature=0 贪心：两条路径的输出必须逐 token 一致）
        sync(device)
        t0 = time.perf_counter()
        out_cache = generate(
            model, prompt, max_new_tokens=new_tokens, temperature=0.0, use_cache=True
        )
        sync(device)
        cache_time = time.perf_counter() - t0

    # 数学等价性检查：贪心下两条路径选出的 token 相同——
    # KV Cache 只是省时间/显存，不能改变输出
    outputs_match = torch.equal(out_full, out_cache)
    print(f"  两条路径输出一致: {'是 ✅' if outputs_match else '否 ❌'}")

    print(f"  生成 {new_tokens} 个新 token：")
    print(f"  {'方式':<20}{'总耗时':<14}输出长度")
    print(f"  {'KV Cache(推荐)':<18}{fmt_time(cache_time):<14}{out_cache.shape[1]}")
    print(f"  {'全量重算':<20}{fmt_time(full_time):<14}{out_full.shape[1]}")
    print(f"  KV Cache 提速约 {full_time / cache_time:.2f}×")
    print("  原理：不用 cache 时每生成一个 token 都把整段序列重算一遍（O(n²) 重复）；")
    print("        开 cache 后历史 K/V 直接复用，每个新 token 只做一次增量前向。")
    return full_time, cache_time


def main():
    # 与实验 01/03 同口径：先配置输出流（管道下 UTF-8、编码不可表示时替换），
    # 再打印——否则 GBK 管道会先乱码、遇到 ² 等字符直接 UnicodeEncodeError
    configure_console_output()
    print("=" * 60)
    print("  对比实验 02：性能优化开关对比")
    print("=" * 60)

    hw = detect_hardware()
    device = resolve_device(hw, "auto")  # GPU 优先；CPU 兜底时打印醒目警告
    print(f"\n计算设备: {device}")
    if hw.has_cuda:
        print(
            f"GPU: {hw.gpu_name} | 显存 {hw.total_vram_gb:.1f} GB | "
            f"BF16: {'是' if hw.supports_bf16 else '否'}"
        )
    else:
        print("（无 GPU：显存列显示 N/A，AMP 自动跳过；其余对比照常）")

    bench_attention(device)
    bench_precision_checkpoint(device, hw)
    bench_kv_cache(device)

    print("\n" + "=" * 60)
    print("  ✅ 实验结论")
    print("=" * 60)
    print("""
  1. SDPA/Flash 注意力：与手写数学等价，但不物化 seq×seq 分数矩阵，
     长序列又快又省显存 —— 项目默认开启。
  2. 混合精度 AMP(bf16/fp16)：目标是降低激活显存并利用硬件矩阵乘加速；
     是否提速取决于 GPU 与张量形状，以上表实测为准，loss 几乎不变。
     硬件支持 bf16 时优先 bf16（无需梯度缩放），老卡自动回退 fp16+GradScaler。
  3. 梯度检查点：用额外重算时间（本机实测见上方 B/C 表）换激活显存大幅下降，
     显存紧张（小卡 / 大模型 / DPO 双模型）时自动开启。
  4. KV Cache：推理生成从"每步全量重算"变"增量计算"，长文本通常提速，
     幅度随序列长度与实现变化；贪心解码下与朴素路径逐 token 一致（只省算力，不改变输出）。

  这些优化在 pretrain/sft/dpo 中都会根据你机器的真实 GPU 自动决策，
  也都能在 user_config.yaml 里手动开关做进一步对比。
  👉 想看注意力本身的原理：labs/13_attention.py
""")


if __name__ == "__main__":
    main()
