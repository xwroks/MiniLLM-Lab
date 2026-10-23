"""
配置加载与显存自动计算模块

这个模块负责：
1. 读取 user_config.yaml 用户配置
2. 根据模型大小档位（size_preset）选择模型参数
3. 根据显存上限自动计算合适的 batch_size
4. 打印显存预算表，让学生知道会不会 OOM
"""

from pathlib import Path
from dataclasses import dataclass
from typing import Optional

import yaml

# 类型统一：FullConfig / TrainingConfig / HardwareConfig 为
# llm_lab.config.schema 中对应类型的别名，避免双轨定义不一致。
# ModelConfig 保留在此处（教学示例 + 测试依赖），与 schema 中定义字段一致。
from llm_lab.config.schema import (
    ExperimentConfig as FullConfig,
    StageConfig as TrainingConfig,
    HardwareConfig,
)


# 项目根目录
ROOT_DIR = Path(__file__).resolve().parent.parent
CONFIG_PATH = ROOT_DIR / "user_config.yaml"


# ============================================
# 模型大小档位预设
# ============================================
MODEL_PRESETS = {
    "tiny": {
        "hidden_size": 256,
        "num_layers": 4,
        "num_heads": 4,
        "num_kv_heads": 2,
        "vocab_size": 6400,
    },
    "small": {
        "hidden_size": 512,
        "num_layers": 8,
        "num_heads": 8,
        "num_kv_heads": 4,
        "vocab_size": 6400,
    },
    "standard": {
        "hidden_size": 768,
        "num_layers": 12,
        "num_heads": 12,
        "num_kv_heads": 4,
        "vocab_size": 6400,
    },
}


# ============================================
# 数据类定义
# ============================================
@dataclass
class ModelConfig:
    """模型配置"""
    hidden_size: int = 512
    num_layers: int = 8
    num_heads: int = 8
    num_kv_heads: int = 4
    vocab_size: int = 6400

    @property
    def head_dim(self) -> int:
        return self.hidden_size // self.num_heads

    @property
    def intermediate_size(self) -> int:
        # SwiGLU FFN，约 hidden_size * 2.67
        return int(self.hidden_size * 8 / 3)


# FullConfig / TrainingConfig / HardwareConfig 已统一为
# llm_lab.config.schema 中的 ExperimentConfig / StageConfig / HardwareConfig
# （通过顶部 import 别名导入），此处不再重复定义。
# ModelConfig 保留在此处（教学示例 + 测试依赖）。


# ============================================
# 配置加载
# ============================================
def load_config(config_path: Optional[Path] = None) -> FullConfig:
    """
    加载用户配置文件

    Args:
        config_path: 配置文件路径，默认用项目根目录的 user_config.yaml

    Returns:
        FullConfig 完整配置对象
    """
    if config_path is None:
        if CONFIG_PATH.exists():
            config_path = CONFIG_PATH
        else:
            from llm_lab.config import DEFAULT_CONFIG_PATH
            config_path = DEFAULT_CONFIG_PATH
    from llm_lab.config import load_experiment_config

    return load_experiment_config(config_path)


def validate_config(config: FullConfig) -> None:
    """集中校验配置，启动前一次性报告所有字段错误。"""
    errors: list[str] = []
    model = config.model
    if model.hidden_size <= 0:
        errors.append("model.hidden_size 必须大于 0")
    if model.num_layers <= 0:
        errors.append("model.num_layers 必须大于 0")
    if model.num_heads <= 0:
        errors.append("model.num_heads 必须大于 0")
    if model.num_kv_heads <= 0:
        errors.append("model.num_kv_heads 必须大于 0")
    if model.vocab_size <= 0:
        errors.append("model.vocab_size 必须大于 0")
    if model.num_heads > 0 and model.hidden_size % model.num_heads != 0:
        errors.append("model.hidden_size 必须能被 model.num_heads 整除")
    if model.num_kv_heads > 0 and model.num_heads % model.num_kv_heads != 0:
        errors.append("model.num_heads 必须能被 model.num_kv_heads 整除")

    for name in ("pretrain", "sft", "dpo"):
        stage = getattr(config, name)
        prefix = f"training.{name}"
        if stage.epochs <= 0:
            errors.append(f"{prefix}.epochs 必须大于 0")
        if stage.learning_rate <= 0:
            errors.append(f"{prefix}.learning_rate 必须大于 0")
        if stage.seq_len <= 0:
            errors.append(f"{prefix}.seq_len 必须大于 0")
        if stage.micro_batch_size is not None and stage.micro_batch_size <= 0:
            errors.append(f"{prefix}.micro_batch_size 必须大于 0 或为 null")
        if (stage.gradient_accumulation_steps is not None
                and stage.gradient_accumulation_steps <= 0):
            errors.append(f"{prefix}.gradient_accumulation_steps 必须大于 0 或为 null")
    if config.dpo.beta <= 0:
        errors.append("training.dpo.beta 必须大于 0")

    hardware = config.hardware
    if hardware.target_effective_batch_size <= 0:
        errors.append("hardware.target_effective_batch_size 必须大于 0")
    if not 0 < hardware.warn_threshold <= 1:
        errors.append("hardware.memory_safety.warn_threshold 必须在 (0, 1] 范围内")
    if hardware.vram_limit_gb is not None and hardware.vram_limit_gb <= 0:
        errors.append("hardware.vram_limit_gb 必须大于 0 或为 null")
    if hardware.on_oom not in ("auto_reduce", "error"):
        errors.append("hardware.memory_safety.on_oom 只能是 auto_reduce 或 error")
    if config.dataset_size not in ("miniature", "standard"):
        errors.append("training.dataset_size 只能是 miniature 或 standard")

    if errors:
        raise ValueError("配置校验失败:\n- " + "\n- ".join(errors))


# ============================================
# 显存估算与 batch_size 自动计算
# ============================================
def estimate_model_params(model_cfg: ModelConfig) -> int:
    """
    估算模型参数量

    简化公式：
    - embedding: vocab_size * hidden_size
    - 每层：attention(q,k,v,o) + FFN(gate,up,down)
    - 最后 norm
    """
    # embedding（tied weights，只算一次）
    embed_params = model_cfg.vocab_size * model_cfg.hidden_size

    # 每层参数量
    per_layer = 0
    # Attention: q_proj, k_proj, v_proj, o_proj
    per_layer += model_cfg.hidden_size * (model_cfg.num_heads * model_cfg.head_dim)  # q
    per_layer += model_cfg.hidden_size * (model_cfg.num_kv_heads * model_cfg.head_dim)  # k
    per_layer += model_cfg.hidden_size * (model_cfg.num_kv_heads * model_cfg.head_dim)  # v
    per_layer += (model_cfg.num_heads * model_cfg.head_dim) * model_cfg.hidden_size  # o
    # FFN: gate, up, down (SwiGLU)
    intermediate = model_cfg.intermediate_size
    per_layer += model_cfg.hidden_size * intermediate  # gate
    per_layer += model_cfg.hidden_size * intermediate  # up
    per_layer += intermediate * model_cfg.hidden_size  # down

    total = embed_params + per_layer * model_cfg.num_layers
    return int(total)


def estimate_vram_usage(
    model_cfg: ModelConfig,
    micro_batch_size: int,
    seq_len: int,
    stage: str = "pretrain",
    precision: str = "bf16",
    gradient_checkpointing: bool = False,
    use_sdpa: bool = True,
    optimizer_bytes_per_param: int = 8,
) -> dict:
    """
    估算显存占用（理论值，与训练代码的真实精度保持一致）

    Args:
        model_cfg: 模型配置
        micro_batch_size: 每个 micro batch 的样本数
        seq_len: 序列长度
        stage: 训练阶段 (pretrain / sft / dpo)
        precision: 混合精度 "bf16"/"fp16"/"fp32"
                   注意：AMP 下主权重/梯度/优化器状态仍是 fp32，省的是激活值
        gradient_checkpointing: 是否启用梯度检查点（激活值约降到 30%）
        use_sdpa: 是否使用 SDPA/Flash Attention（不物化 seq×seq 注意力矩阵）
        optimizer_bytes_per_param: 优化器状态每参数字节数
                                    fp32 AdamW(m+v)=8，8-bit AdamW=2

    Returns:
        包含各项显存占用的字典（单位：GB，按 1024^3 换算）
    """
    params = estimate_model_params(model_cfg)
    GB = 1024**3

    # 1. 模型主权重（AMP 下也保持 fp32，保证数值稳定）
    params_gb = params * 4 / GB

    # 2. 梯度（fp32）
    grads_gb = params * 4 / GB

    # 3. 优化器状态（fp32 AdamW 的一阶/二阶矩 m、v）
    optimizer_gb = params * optimizer_bytes_per_param / GB

    # 4. 激活值 —— 这是随 batch/seq 增长、也最容易被优化的部分
    # 4.1 激活张量用什么精度存储（混合精度时为 bf16/fp16 = 2 字节，fp32 = 4 字节）
    act_bytes_per_element = 2 if precision in ("bf16", "fp16") else 4

    # 4.2 每层、每个 token 的激活元素数（以 hidden_size 为倍数单位）
    #   - q/k/v/o 投影、FFN(gate/up/down)、norm 与残差等，经验约 12 × hidden
    act_factor = 12.0
    #   - 手写注意力会额外物化 (heads × seq) 的注意力分数矩阵；
    #     SDPA/Flash Attention 不物化它，省掉这一大块
    if not use_sdpa:
        act_factor += model_cfg.num_heads * seq_len / model_cfg.hidden_size

    act_elements = (
        micro_batch_size
        * seq_len
        * model_cfg.hidden_size
        * model_cfg.num_layers
        * act_factor
    )
    # 4.3 梯度检查点：只保留少数检查点边界的激活，反向时重算其余部分
    if gradient_checkpointing:
        act_elements *= 0.30
    act_gb = act_elements * act_bytes_per_element / GB

    # 5. 固定开销（CUDA context、cuDNN workspace、PyTorch 缓存分配器等）
    fixed_gb = 0.6

    total = params_gb + grads_gb + optimizer_gb + act_gb + fixed_gb

    # DPO 额外开销：
    # - ref 模型：只有参数（冻结，无梯度无优化器），fp32 主权重
    # - policy 要对 chosen 和 rejected 各做一次前向，两次计算图都保留到
    #   backward，激活峰值约为单次的 2 倍
    ref_model_gb = 0
    dpo_extra_act_gb = 0
    if stage == "dpo":
        ref_model_gb = params * 4 / GB          # ref 模型参数
        dpo_extra_act_gb = act_gb               # policy 第二次前向（rejected）
        total += ref_model_gb + dpo_extra_act_gb

    return {
        "model_params_gb": round(params_gb, 2),
        "grads_gb": round(grads_gb, 2),
        "optimizer_gb": round(optimizer_gb, 2),
        "activations_gb": round(act_gb + dpo_extra_act_gb, 2) if stage == "dpo" else round(act_gb, 2),
        "fixed_gb": round(fixed_gb, 2),
        "ref_model_gb": round(ref_model_gb, 2),
        "total_gb": round(total, 2),
        "params_M": round(params / 1e6, 1),
    }


def auto_calculate_batch_size(
    model_cfg: ModelConfig,
    vram_limit_gb: float,
    seq_len: int,
    stage: str = "pretrain",
    precision: str = "bf16",
    gradient_checkpointing: bool = False,
    use_sdpa: bool = True,
    safety_factor: float = 0.88,
) -> int:
    """
    根据显存上限自动估算合适的 micro_batch_size（理论值）。

    从 1 开始翻倍递增，直到接近显存上限（默认留 12% 余量），取 2 的幂次。
    GPU 上训练前还会用真实前向+反向实测校准（见 core/hardware.py），
    那个结果比这里的理论估算更准，会覆盖本值。

    Args:
        model_cfg: 模型配置
        vram_limit_gb: 显存上限（GB）
        seq_len: 序列长度
        stage: 训练阶段
        precision: 混合精度模式
        gradient_checkpointing: 是否启用梯度检查点
        use_sdpa: 是否使用 SDPA
        safety_factor: 安全系数

    Returns:
        建议的 micro_batch_size
    """
    if vram_limit_gb is None or vram_limit_gb <= 0:
        # CPU 兜底（没有显存预算）：给一个保守的小值，保证流程仍能跑通（但很慢）
        return 2

    safe_limit = vram_limit_gb * safety_factor

    # 从 1 开始翻倍，记录"最后一个放得下"的 2 的幂（与 GPU 实测校准同一思路）。
    # 注意不能在循环后统一 //=2：当最大安全 batch 恰好顶到上限 128 时，
    # 那样会把安全的 128 误降成 64。
    batch = 1
    best = 1
    while batch <= 128:  # 128 为上限保护
        usage = estimate_vram_usage(
            model_cfg, batch, seq_len, stage,
            precision=precision,
            gradient_checkpointing=gradient_checkpointing,
            use_sdpa=use_sdpa,
        )
        if usage["total_gb"] > safe_limit:
            break
        best = batch  # 当前 batch 仍在预算内，记为已知最安全值
        batch *= 2

    return max(1, best)


def print_vram_budget(config: FullConfig, show_profile: bool = True) -> None:
    """
    打印显存预算表

    自动探测当前硬件，确定精度/梯度检查点策略后，逐阶段展示显存预算，
    让学生清楚看到每个阶段会用多少显存、batch 会取多大。

    Args:
        show_profile: 是否在表头打印硬件画像。check_env 已单独展示画像时可传 False。
    """
    # 延迟导入，避免 config ↔ hardware 循环依赖
    from core.hardware import detect_hardware, resolve_precision

    hw = detect_hardware()

    # 确定精度与检查点策略（与真实训练保持一致）
    precision, use_amp, _ = resolve_precision(hw, config.hardware.precision)
    use_sdpa = True

    # 可用显存上限
    if hw.has_cuda:
        if config.hardware.vram_limit_gb:
            usable = min(float(config.hardware.vram_limit_gb), hw.total_vram_gb * 0.98)
            limit_source = f"手动上限 {config.hardware.vram_limit_gb:.1f} GB"
        else:
            usable = hw.total_vram_gb * 0.92
            limit_source = f"自动探测 {usable:.1f} GB（物理 {hw.total_vram_gb:.1f} GB × 0.92）"
    else:
        usable = 8.0  # CPU 环境仅用于打印一份理论参考
        limit_source = "CPU 环境（假设一张 8GB 现代 GPU 的理论参考）"
        # 这份参考表按现代 GPU 默认的 bf16 混合精度估算（激活按 2 字节），
        # 才能贴近你将来切到 GPU 时的真实占用；CPU 本身实际仍固定 fp32（见文末说明）。
        precision, use_amp = "bf16", True

    # auto 模式下，显存紧张时开梯度检查点
    cp_pref = str(config.hardware.gradient_checkpointing).lower()
    if cp_pref == "true":
        checkpointing = True
    elif cp_pref == "false":
        checkpointing = False
    else:
        checkpointing = hw.has_cuda and usable < 7.0

    print("=" * 60)
    print("=== 硬件画像与显存预算表 ===")
    if show_profile:
        for line in hw.summary_lines():
            print(line)
    print("-" * 60)
    print(f"显存预算: {limit_source}")
    print(f"混合精度: {precision.upper()} | SDPA/Flash注意力: {'是' if use_sdpa else '否'} | "
          f"梯度检查点: {'是' if checkpointing else '否'}")
    print(f"模型档位: hidden={config.model.hidden_size}, "
          f"layers={config.model.num_layers}, "
          f"~{estimate_model_params(config.model)/1e6:.1f}M params")
    print("-" * 60)

    stage_keys = [
        ("预训练 (pretrain)", "pretrain", config.pretrain),
        ("监督微调 (sft)", "sft", config.sft),
        ("偏好对齐 (dpo)", "dpo", config.dpo),
    ]

    for stage_name, stage_key, stage_cfg in stage_keys:
        if stage_cfg.micro_batch_size is not None:
            batch = stage_cfg.micro_batch_size
            batch_source = "手动指定"
        else:
            batch = auto_calculate_batch_size(
                config.model,
                usable,
                stage_cfg.seq_len,
                stage_key,
                precision=precision,
                gradient_checkpointing=checkpointing,
                use_sdpa=use_sdpa,
            )
            batch_source = "自动估算(GPU训练前还会实测校准)"

        usage = estimate_vram_usage(
            config.model,
            batch,
            stage_cfg.seq_len,
            stage_key,
            precision=precision,
            gradient_checkpointing=checkpointing,
            use_sdpa=use_sdpa,
        )

        if hw.has_cuda:
            ratio = usage["total_gb"] / usable
            status = "✅ 安全" if ratio < 0.85 else "⚠️ 偏紧" if ratio < 0.95 else "❌ 可能 OOM"
        else:
            ratio = 0
            status = "ℹ️ CPU 训练"

        print(f"\n[{stage_name}]")
        print(f"  micro_batch_size: {batch} ({batch_source})")
        print(f"  seq_len: {stage_cfg.seq_len}")
        print(f"  预估总显存: {usage['total_gb']:.2f} GB "
              + (f"({ratio*100:.1f}%) {status}" if hw.has_cuda else status))
        print(f"    - 模型参数: {usage['model_params_gb']:.2f} GB")
        print(f"    - 梯度: {usage['grads_gb']:.2f} GB")
        print(f"    - 优化器: {usage['optimizer_gb']:.2f} GB")
        print(f"    - 激活值: {usage['activations_gb']:.2f} GB")
        if usage["ref_model_gb"] > 0:
            print(f"    - DPO ref 模型: {usage['ref_model_gb']:.2f} GB")

    if not hw.has_cuda:
        print("\nℹ️  当前为 CPU：上表是按一张 8GB 现代 GPU、bf16 混合精度估算的理论参考，仅用于理解显存构成；")
        print("    CPU 实际训练会固定 micro_batch_size=2、使用 fp32（慢，只用于跑通流程）。")
        print("    安装 CUDA 版 PyTorch 后，这里会按真实显存自动估算，并在训练前实测校准。")
        # 统一的醒目 CPU 兜底警告（含如何安装 GPU 版 PyTorch）
        from core.hardware import cpu_fallback_notice
        cpu_fallback_notice()

    print("\n" + "=" * 60)


if __name__ == "__main__":
    # 直接运行此文件时，打印当前配置的显存预算
    cfg = load_config()
    print_vram_budget(cfg)
