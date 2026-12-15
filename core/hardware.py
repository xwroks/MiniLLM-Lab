"""
硬件探测与运行时自适应模块

这个模块是 MiniLLM-Lab 的"智能调度中心"：
1. 启动时探测当前机器的真实 GPU 硬件（显存、计算能力、支持的精度）
2. 根据硬件自动选择最优的训练配置（精度、batch_size、梯度累积、checkpointing）
3. 在 GPU 上用"真实的一次前向+反向"实测显存，校准理论估算（理论永远有误差）

设备策略（重要）：
- **GPU 优先**：检测到 NVIDIA GPU 就用 GPU，并自动启用混合精度 / SDPA / TF32 / 实测校准等全套加速
- **CPU 兜底**：检测不到可用 CUDA 时回退 CPU + fp32，保证流程仍能跑通（适合跑概念、验证代码）
- 但 CPU 训练大模型非常慢，回退时会通过 resolve_device() 打印【非常醒目】的警告，
  并告诉用户如何安装 GPU 版 PyTorch；警告在一个进程内只打印一次

核心理念：
- 8GB 只是"保底基线"，不是上限
- 检测到 12/16/24GB 的卡，就自动用更大的 batch，训练更快
- 检测到 4/6GB 的卡，就自动收缩并开启省显存模式，保证不 OOM

教学点（这是现代深度学习工程的标配能力）：
- 混合精度（AMP）：bf16/fp16 让激活值显存减半、计算更快
- 梯度累积（gradient accumulation）：用小 batch 模拟大 batch
- 梯度检查点（gradient checkpointing）：用重算换显存
- 实测校准：与其相信公式，不如在这台机器上真跑一次测峰值
"""

from __future__ import annotations

import contextlib
import sys
from collections.abc import Callable
from dataclasses import dataclass

import torch

# ============================================
# CPU 兜底的醒目警告（一个进程只打印一次）
# ============================================
_CPU_WARNING_SHOWN = False


def is_macos() -> bool:
    """当前是否为 macOS（macOS 的 PyTorch 轮子不含 CUDA）。"""
    return sys.platform == "darwin"


def cpu_fallback_notice(reason: str | None = None) -> str:
    """生成 CPU 兜底时的醒目多行警告（同时负责打印，进程内只打印一次）。"""
    from core.output import configure_console_output

    configure_console_output()
    global _CPU_WARNING_SHOWN
    if reason is None:
        reason = (
            "当前平台 macOS 不提供 CUDA，项目以 CPU 运行"
            if is_macos()
            else "未检测到可用的 NVIDIA GPU / CUDA 版 PyTorch"
        )
    if is_macos():
        guidance = (
            "  · macOS 版 PyTorch 不含 CUDA；本项目在 macOS 上固定使用 CPU（未接入 MPS）\n"
            "  · macOS 的 setup-macos.sh 已自动安装 CPU 轮子，无需额外操作\n"
            "  · 需要 GPU 加速时，请在 Linux/Windows + NVIDIA GPU 上运行\n"
        )
    else:
        guidance = (
            "  · 若你有 NVIDIA 独显，请安装 GPU 版 PyTorch 以获得数十倍加速：\n"
            "      在项目目录执行  uv sync   （pyproject.toml 已配置 cu128 源）\n"
            "  · RTX 50 系（Blackwell, sm_120）必须使用 cu128 且 PyTorch >= 2.7\n"
        )
    bar = "=" * 62
    msg = (
        f"\n{bar}\n"
        f"⚠️  ⚠️  ⚠️  GPU 不可用，本次将使用【CPU】运行  ⚠️  ⚠️  ⚠️\n"
        f"{bar}\n"
        f"  原因：{reason}\n"
        f"  · CPU 训练大模型【非常慢】，仅建议用于跑通流程 / 教学验证 / 调试代码\n"
        f"{guidance}"
        f"  · 可运行 `uv run python check_env.py` 做一次完整体检\n"
        f"  · 切到 GPU 后，混合精度 / Flash 注意力 / TF32 / 实测校准会自动生效\n"
        f"{bar}\n"
    )
    if not _CPU_WARNING_SHOWN:
        print(msg)
        _CPU_WARNING_SHOWN = True
    return msg


def resolve_device(profile: HardwareProfile, device_pref: str = "auto") -> str:
    """
    统一的设备决策入口（GPU 优先、CPU 兜底并醒目警告）。

    - 有 GPU 且未显式要求 cpu：返回 "cuda"
    - 显式 device="cuda" 但 GPU 不可用：警告后回退 "cpu"
    - 显式 device="cpu"：尊重选择，但仍提示 CPU 很慢
    - auto 且无 GPU：警告后回退 "cpu"
    """
    pref = str(device_pref).strip().lower()

    # 非法取值（常见为拼写错误，如 gpu / tpu / cuda:1）不能被静默当成 auto，明确提示
    if pref not in ("auto", "cuda", "cpu"):
        print(
            f'⚠️ user_config.yaml 中 device="{device_pref}" 不是合法取值'
            f"（可选 auto / cuda / cpu），已按 auto 处理。"
        )
        pref = "auto"

    if profile.has_cuda and pref != "cpu":
        return "cuda"

    # 以下情况都会落到 CPU
    if pref == "cuda":
        cpu_fallback_notice('配置要求 device="cuda"，但未检测到可用 GPU')
    elif pref == "cpu":
        cpu_fallback_notice('你在 user_config.yaml 中显式指定了 device="cpu"')
    else:
        cpu_fallback_notice()
    return "cpu"


# ============================================
# 第一步：硬件画像（探测这台机器有什么）
# ============================================
@dataclass
class HardwareProfile:
    """描述当前机器的硬件能力"""

    has_cuda: bool = False
    device: str = "cpu"  # "cuda" 或 "cpu"
    gpu_name: str = ""  # GPU 型号名
    total_vram_gb: float = 0.0  # 显存总量（GB）
    compute_major: int = 0  # 计算能力主版本号（如 8.6 的 8）
    compute_minor: int = 0  # 计算能力次版本号
    supports_bf16: bool = False  # 是否原生支持 bf16（Ampere 30系及以后）
    supports_tf32: bool = False  # 是否支持 TF32（Ampere 及以后，矩阵乘加速）
    sdpa_flash: bool = False  # SDPA 是否能用 Flash Attention 后端
    sdpa_mem_efficient: bool = False  # SDPA 是否能用内存高效后端
    fused_adamw: bool = False  # 是否能用 fused 版 AdamW（更快）
    cpu_threads: int = 1  # CPU 线程数（CPU 兜底时参考）

    def summary_lines(self) -> list[str]:
        """生成用于打印的硬件摘要"""
        lines = []
        if self.has_cuda:
            lines.append(f"GPU 型号: {self.gpu_name}")
            lines.append(f"显存总量: {self.total_vram_gb:.1f} GB")
            lines.append(f"计算能力: sm_{self.compute_major}{self.compute_minor}")
            lines.append(f"BF16 支持: {'是' if self.supports_bf16 else '否（回退 fp16）'}")
            lines.append(f"TF32 加速: {'是' if self.supports_tf32 else '否'}")
            backends = []
            if self.sdpa_flash:
                backends.append("FlashAttention")
            if self.sdpa_mem_efficient:
                backends.append("MemEfficient")
            backends.append("Math")
            lines.append(f"注意力后端: {' / '.join(backends)}")
        else:
            if is_macos():
                lines.append("⚠️ macOS 不提供 CUDA，本项目以 CPU 运行（fp32，仅用于跑通流程）")
            else:
                lines.append("⚠️ 未检测到 NVIDIA GPU，将使用 CPU（fp32，训练很慢，仅用于跑通流程）")
            lines.append(f"CPU 线程数: {self.cpu_threads}")
        return lines


def detect_hardware() -> HardwareProfile:
    """
    探测当前机器的硬件，返回 HardwareProfile。

    所有探测都做了容错：即使某项能力查询失败，也不会崩溃，
    而是保守地返回"不支持"，保证程序在各种环境下都能继续（必要时 CPU 兜底）。
    """
    profile = HardwareProfile()

    if not torch.cuda.is_available():
        # CPU 兜底路径
        profile.has_cuda = False
        profile.device = "cpu"
        try:
            profile.cpu_threads = torch.get_num_threads()
        except Exception:
            profile.cpu_threads = 1
        return profile

    # GPU 路径
    profile.has_cuda = True
    profile.device = "cuda"
    try:
        props = torch.cuda.get_device_properties(0)
    except Exception:
        props = None

    if props is not None:
        # 型号名（分项容错：避免某一属性改名导致整段探测被 except 吞掉）
        try:
            profile.gpu_name = getattr(props, "name", "") or ""
        except Exception:
            pass
        # 显存总量：新版 PyTorch 属性名为 total_memory，旧版别名 total_mem
        try:
            total_memory = getattr(props, "total_memory", getattr(props, "total_mem", 0))
            profile.total_vram_gb = total_memory / 1024**3
        except Exception:
            pass
        # 计算能力（决定 BF16 / TF32 等特性档位）
        try:
            profile.compute_major = int(getattr(props, "major", 0))
            profile.compute_minor = int(getattr(props, "minor", 0))
        except Exception:
            pass

    # BF16：Ampere（sm_80）及以后原生支持；用 PyTorch 官方接口最稳妥
    try:
        profile.supports_bf16 = torch.cuda.is_bf16_supported()
    except Exception:
        profile.supports_bf16 = profile.compute_major >= 8

    # TF32：Ampere（sm_80）及以后
    profile.supports_tf32 = profile.compute_major >= 8

    # fused AdamW：较新版本 PyTorch 在 CUDA 上支持
    try:
        # 用一个极小张量试构造，能成功就说明支持
        p = torch.nn.Parameter(torch.zeros(1, device="cuda"))
        torch.optim.AdamW([p], lr=1e-3, fused=True)
        profile.fused_adamw = True
        del p
    except Exception:
        profile.fused_adamw = False

    # SDPA 后端探测：不同 PyTorch/CUDA 版本可用后端不同
    try:
        from torch.backends.cuda import (
            flash_sdp_enabled,
            mem_efficient_sdp_enabled,
        )

        profile.sdpa_flash = bool(flash_sdp_enabled())
        profile.sdpa_mem_efficient = bool(mem_efficient_sdp_enabled())
    except Exception:
        # 老版本没有这些开关，但 F.scaled_dot_product_attention 仍可用 math 后端
        profile.sdpa_flash = False
        profile.sdpa_mem_efficient = False

    torch.cuda.empty_cache()
    return profile


# ============================================
# 第二步：运行时计划（决定这次训练具体怎么跑）
# ============================================
@dataclass
class RuntimePlan:
    """一次训练的具体运行时决策结果"""

    device: str = "cpu"
    precision: str = "fp32"  # "bf16" / "fp16" / "fp32"
    use_amp: bool = False  # 是否启用混合精度
    use_grad_scaler: bool = False  # fp16 需要 GradScaler，bf16 不需要
    gradient_checkpointing: bool = False  # 是否启用梯度检查点
    micro_batch_size: int = 1  # 每次前向反向的小 batch
    accumulation_steps: int = 1  # 梯度累积步数
    effective_batch_size: int = 1  # 等效大 batch = micro × accumulation
    use_tf32: bool = False  # 是否启用 TF32
    fused_optimizer: bool = False  # 是否用 fused AdamW
    optimizer_bytes_per_param: int = 8  # 优化器状态每参数字节数（fp32 AdamW=8）
    usable_vram_gb: float = 0.0  # 实际可用显存（扣除安全余量后）
    vram_limit_gb: float = 8.0  # 显存上限（用户指定或自动探测）
    vram_is_auto: bool = False  # 显存上限是否为自动探测
    calibrated: bool = False  # batch_size 是否经过 GPU 实测校准
    warn_threshold: float = 0.85  # 显存达到预算比例时提示
    profile: str = "balanced"
    sequence_length_limit: int = 512
    auto_tune_max_batch: int = 32
    decision_sources: dict[str, str] | None = None

    def summary_lines(self) -> list[str]:
        """生成用于打印的运行时计划摘要"""
        lines = []
        lines.append(
            f"计算设备: {self.device}" + ("" if self.device == "cuda" else "（CPU 兜底，训练很慢）")
        )
        lines.append(
            f"混合精度: {self.precision.upper()}"
            + ("（激活值显存减半、计算加速）" if self.use_amp else "（全精度，最稳但最费显存）")
        )
        if self.use_grad_scaler:
            lines.append("梯度缩放: 启用（fp16 防数值溢出）")
        lines.append(
            f"梯度检查点: {'启用（用重算换显存）' if self.gradient_checkpointing else '关闭'}"
        )
        lines.append(
            f"batch 策略: micro_batch={self.micro_batch_size} × "
            f"累积{self.accumulation_steps}步 = 等效batch {self.effective_batch_size}"
        )
        if self.use_tf32:
            lines.append("TF32 矩阵加速: 启用")
        if self.fused_optimizer:
            lines.append("优化器: fused AdamW（更快）")
        if self.device == "cuda":
            src = "GPU 实测校准" if self.calibrated else "理论估算"
            lines.append(f"可用显存预算: {self.usable_vram_gb:.2f} GB（{src}）")
        return lines


def resolve_usable_vram(
    profile: HardwareProfile, configured_limit: float | None
) -> tuple[float, bool]:
    """
    确定本次训练可用的显存上限。

    - 用户在配置里填了数字：尊重用户，但不超过物理显存
    - 用户填 null（自动）：用 物理显存 × 0.92（留 8% 给系统/桌面/CUDA context）
    - CPU 兜底：无显存概念，返回 0

    Returns:
        (可用显存 GB, 是否为自动探测)
    """
    if not profile.has_cuda:
        return 0.0, False

    physical = profile.total_vram_gb
    if configured_limit is not None and configured_limit > 0:
        # 用户手动指定：即使超过物理显存也以物理显存为准，防止配置错误
        return min(float(configured_limit), physical * 0.98), False

    auto_limit = physical * 0.92
    return auto_limit, True


def resolve_precision(
    profile: HardwareProfile, user_preference: str = "auto"
) -> tuple[str, bool, bool]:
    """
    决定混合精度模式。

    Args:
        profile: 硬件画像
        user_preference: "auto" / "bf16" / "fp16" / "fp32"

    Returns:
        (precision, use_amp, use_grad_scaler)
    """
    if not profile.has_cuda:
        # CPU 兜底：老老实实用 fp32（CPU bf16 往往更慢且兼容性差）
        return "fp32", False, False

    if user_preference == "fp32":
        return "fp32", False, False
    if user_preference == "bf16":
        # 用户明确要 bf16，但硬件不支持时回退（避免直接崩溃）
        if profile.supports_bf16:
            return "bf16", True, False
        return "fp16", True, True
    if user_preference == "fp16":
        return "fp16", True, True

    # auto：bf16 优先（数值稳、无需 scaler），否则 fp16
    if profile.supports_bf16:
        return "bf16", True, False
    return "fp16", True, True


def precision_to_dtype(precision: str) -> torch.dtype | None:
    """把精度名字转成 torch.dtype；fp32 返回 None（表示不开 autocast）"""
    if precision == "bf16":
        return torch.bfloat16
    if precision == "fp16":
        return torch.float16
    return None


@contextlib.contextmanager
def autocast_context(plan: RuntimePlan):
    """
    根据运行时计划返回 autocast 上下文。

    - GPU 且开了混合精度：进入 torch.autocast
    - 其它情况（fp32 或 CPU 兜底）：返回一个什么都不做的上下文

    教学点：autocast 会自动把"适合低精度的算子"（如矩阵乘）用 bf16/fp16 算，
    而"需要高精度的算子"（如 softmax、loss）仍保持 fp32，兼顾速度与稳定。
    """
    if plan.use_amp and plan.device == "cuda":
        amp_dtype = precision_to_dtype(plan.precision)
        with torch.autocast(device_type="cuda", dtype=amp_dtype):
            yield
    else:
        yield


def make_grad_scaler(plan: RuntimePlan):
    """
    创建梯度缩放器（仅 GPU + fp16 需要）。

    教学点：fp16 的数值范围小，梯度太小时会下溢成 0。GradScaler 先把 loss
    放大若干倍再反向传播，更新参数前再缩回来，避免小梯度"消失"。
    bf16 的动态范围和 fp32 一样大，所以不需要它。
    """
    if plan.use_grad_scaler and plan.device == "cuda":
        # torch.cuda.amp.GradScaler() 在 PyTorch ≥2.4 已弃用,每次 fp16
        # 训练都会打 FutureWarning 污染教学输出;新 API 是 torch.amp.*,
        # 设备名以字符串显式传给它
        return torch.amp.GradScaler("cuda")
    return None


def enable_tf32_if_needed(plan: RuntimePlan):
    """如硬件支持且计划启用，打开 TF32（让矩阵乘在 Ampere+ 上更快，精度损失极小）"""
    if plan.device == "cuda" and plan.use_tf32:
        try:
            torch.backends.cuda.matmul.allow_tf32 = True
            torch.backends.cudnn.allow_tf32 = True
        except Exception:
            pass


def compute_accumulation_steps(micro_batch: int, target_effective_batch: int) -> int:
    """
    根据 micro_batch 和目标等效 batch，计算梯度累积步数。

    例如目标等效 batch=32，micro_batch=8，则累积 4 步再更新一次参数。
    至少为 1。

    向上取整，所以实际等效 batch 可能略超目标（最多超 micro_batch-1）：
    宁可略大也不要低于用户设定的目标。运行计划会打印真实的等效 batch。
    """
    if micro_batch <= 0:
        return 1
    steps = max(1, (target_effective_batch + micro_batch - 1) // micro_batch)
    return int(steps)


# ============================================
# 第三步：GPU 实测校准（用真实前向+反向测显存，最准）
# ============================================
def is_cuda_oom(error: BaseException) -> bool:
    """判断异常是否为 GPU 显存不足（兼容不同 PyTorch 版本的异常类型）。

    新版 PyTorch 在部分 CUDA 后端会抛 ``torch.AcceleratorError`` 而不是
    ``torch.cuda.OutOfMemoryError``，两者互不为子类；因此同时检查异常类型与消息。
    只匹配含 ``cuda`` 的显存不足，避免把主机内存不足误判为 GPU OOM。
    """
    oom_type = getattr(torch.cuda, "OutOfMemoryError", None)
    if isinstance(oom_type, type) and isinstance(error, oom_type):
        return True
    message = str(error).lower()
    if "out of memory" not in message:
        return False
    accelerator_error = getattr(torch, "AcceleratorError", None)
    if isinstance(accelerator_error, type) and isinstance(error, accelerator_error):
        return True
    return "cuda" in message


def calibrate_micro_batch(
    forward_backward_fn: Callable[[int], None],
    usable_vram_gb: float,
    theoretical_batch: int,
    optimizer_state_gb: float,
    safety_factor: float = 0.90,
    hard_max: int = 128,
    verbose: bool = True,
) -> int:
    """
    在 GPU 上用真实的"前向+反向"逐级试探，找出当前机器能承受的最大 micro_batch。

    为什么需要实测？
    - 理论公式只能估算"大头"，PyTorch 内部缓存、cuDNN workspace、不同算子的
      临时显存都难以精确建模
    - 同样的模型，在不同显卡、不同 CUDA/PyTorch 版本上占用都不同
    - 真跑一次测 torch.cuda.max_memory_allocated()，比任何公式都准

    本函数只做 forward + backward（不调用 optimizer.step），所以：
    - 会真实分配：参数 + 梯度 + 激活（最不确定的部分被精确测到）
    - 不会分配：AdamW 的 m/v 状态（其显存确定 = 参数字节数，用 optimizer_state_gb 理论补上）
    - 不会污染模型权重（没有参数更新）

    CPU 兜底时不做实测，直接返回理论值。

    Args:
        forward_backward_fn: 接收 batch_size，执行一次 zero_grad→forward→backward（不 step）
        usable_vram_gb: 可用显存上限
        theoretical_batch: 理论估算的 batch，作为试探起点参考
        optimizer_state_gb: 优化器状态显存（GB，理论精确值）
        safety_factor: 安全系数，峰值显存不超过 可用显存 × 该系数
        hard_max: batch 上限保护
        verbose: 是否打印探测过程

    Returns:
        实测安全的最大 micro_batch_size
    """
    if not torch.cuda.is_available():
        # CPU 兜底：无法测显存，直接用理论值（调用方通常给的是保守小值）
        return max(1, theoretical_batch)

    budget = usable_vram_gb * safety_factor

    def probe_once(batch: int) -> float | None:
        """跑一次前向反向，返回（峰值显存+优化器状态）；OOM 则返回 None"""
        torch.cuda.empty_cache()
        torch.cuda.reset_peak_memory_stats()
        try:
            forward_backward_fn(batch)
        except RuntimeError as e:
            # 不同 PyTorch 版本的 OOM 异常类型不同（OutOfMemoryError /
            # AcceleratorError / 带关键字的 RuntimeError），统一用 is_cuda_oom 判断
            if is_cuda_oom(e):
                torch.cuda.empty_cache()
                return None
            raise
        peak = torch.cuda.max_memory_allocated() / 1024**3
        # 反向后激活会释放，这里主动清理梯度引用，避免逐级试探时累积
        torch.cuda.empty_cache()
        return peak + optimizer_state_gb

    # 指数递增：1,2,4,8... 找到第一个超限或 OOM 的点
    best = 0
    batch = 1
    while batch <= hard_max:
        projected = probe_once(batch)
        if projected is None:
            if verbose:
                print(f"    校准: batch={batch} 触发 OOM")
            break
        if verbose:
            print(f"    校准: batch={batch} -> 预计峰值 {projected:.2f} GB / 预算 {budget:.2f} GB")
        if projected > budget:
            break
        best = batch
        batch *= 2

    if best == 0:
        # batch=1 都放不下：交给调用方处理（通常意味着要开 checkpointing 或降模型档位）
        return 1
    return best


# ============================================
# 便捷入口：一行拿到完整运行时计划（不含实测，实测需在模型创建后做）
# ============================================
def plan_runtime(
    profile: HardwareProfile,
    precision_pref: str = "auto",
    checkpoint_pref: str = "auto",
    configured_vram_limit: float | None = None,
    theoretical_batch: int = 1,
    target_effective_batch: int = 32,
    force_checkpointing_threshold_gb: float = 7.0,
) -> RuntimePlan:
    """
    根据硬件画像和用户偏好，生成运行时计划（理论部分）。

    micro_batch 的"实测校准"需要模型已经创建，所以这里先给理论值，
    训练脚本在模型创建后再调用 calibrate_micro_batch 覆盖它。

    Args:
        profile: detect_hardware() 的结果
        precision_pref: "auto"/"bf16"/"fp16"/"fp32"
        checkpoint_pref: "auto"/"true"/"false"（是否梯度检查点）
        configured_vram_limit: 用户配置的显存上限，None=自动探测
        theoretical_batch: 理论估算的 batch_size
        target_effective_batch: 期望的等效大 batch
        force_checkpointing_threshold_gb: auto 模式下，可用显存低于该值强制开检查点
    """
    plan = RuntimePlan()
    plan.device = profile.device

    # 显存预算
    usable, is_auto = resolve_usable_vram(profile, configured_vram_limit)
    plan.usable_vram_gb = usable
    plan.vram_limit_gb = (
        configured_vram_limit
        if (configured_vram_limit and not is_auto)
        else (profile.total_vram_gb if profile.has_cuda else 0.0)
    )
    plan.vram_is_auto = is_auto

    # 精度
    precision, use_amp, use_scaler = resolve_precision(profile, precision_pref)
    plan.precision = precision
    plan.use_amp = use_amp
    plan.use_grad_scaler = use_scaler

    # 梯度检查点
    if checkpoint_pref in ("true", "True", True):
        plan.gradient_checkpointing = True
    elif checkpoint_pref in ("false", "False", False):
        plan.gradient_checkpointing = False
    else:
        # auto：GPU 显存紧张时开启（用一点速度换不 OOM）；CPU 兜底不需要
        plan.gradient_checkpointing = profile.has_cuda and usable < force_checkpointing_threshold_gb

    # TF32 / fused（仅 GPU 且支持时）
    plan.use_tf32 = profile.has_cuda and profile.supports_tf32
    plan.fused_optimizer = profile.has_cuda and profile.fused_adamw

    # batch（理论值，后续可被实测覆盖）
    plan.micro_batch_size = max(1, theoretical_batch)
    plan.accumulation_steps = compute_accumulation_steps(
        plan.micro_batch_size, target_effective_batch
    )
    plan.effective_batch_size = plan.micro_batch_size * plan.accumulation_steps

    return plan


def build_optimizer(model: torch.nn.Module, lr: float, plan: RuntimePlan):
    """
    创建 AdamW 优化器，GPU 支持时自动用 fused 版本（kernel 融合，更快更省临时显存）。
    不支持时（或 CPU 兜底）自动回退普通版本。
    """
    kwargs = {"lr": lr}
    if plan.fused_optimizer and plan.device == "cuda":
        try:
            return torch.optim.AdamW(model.parameters(), fused=True, **kwargs)
        except Exception:
            pass
    return torch.optim.AdamW(model.parameters(), **kwargs)


if __name__ == "__main__":
    # 直接运行此文件可查看当前机器的硬件画像
    hw = detect_hardware()
    print("=" * 60)
    print("当前硬件画像")
    print("=" * 60)
    for line in hw.summary_lines():
        print("  " + line)
    print()
    if hw.has_cuda:
        plan = plan_runtime(hw, configured_vram_limit=None, theoretical_batch=8)
        print("-" * 60)
        print("默认运行时计划（自动显存）")
        print("-" * 60)
        for line in plan.summary_lines():
            print("  " + line)
    else:
        # CPU 兜底时给出醒目提示
        cpu_fallback_notice()
