"""三阶段训练的统一装配入口。"""

from __future__ import annotations

import hashlib
import math
import random
from dataclasses import asdict
from pathlib import Path

import numpy as np
import torch
from torch.utils.data import DataLoader
from transformers import AutoTokenizer

from core.config import CONFIG_PATH, load_config
from core.hardware import autocast_context, build_optimizer, make_grad_scaler
from llm_lab.data import (
    DPODataset,
    LengthBucketBatchSampler,
    MemmapDataset,
    dynamic_collate,
    fingerprint_tokenizer_directory,
)
from llm_lab.hashing import sha256_file
from llm_lab.model.architecture import LLMConfig, LLMForCausalLM
from llm_lab.training.engine import (
    CKPT_DIR,
    PROCESSED_DIR,
    RUNS_DIR,
    build_stage_plan,
    calibrate_dpo_batch,
    get_lr,
)

from .artifacts import RunArtifacts
from .checkpoints import CheckpointCompatibility, CheckpointManager, _replace_with_retry
from .reference_cache import ReferenceCacheCompatibility, ReferenceLogProbCache
from .strategies import DPOContext, DPOStrategy, PretrainStrategy, SFTStrategy
from .trainer import Trainer


def seed_everything(seed: int) -> None:
    """为训练设置全部随机源。

    教学点：可复现性要求「同配置两次训练得到同一条 loss 曲线」。
    模型初始化、DataLoader shuffle、dropout 都从全局随机流出数，
    所以四路随机源必须同时固定；batch 顺序由 LengthBucketBatchSampler
    的 seed+epoch 规则单独覆盖。
    """
    random.seed(seed)
    np.random.seed(seed)
    torch.manual_seed(seed)
    if torch.cuda.is_available():
        torch.cuda.manual_seed_all(seed)


def build_lr_scheduler(optimizer, total_updates: int, warmup: int):
    """warmup + cosine 学习率调度。

    `LambdaLR` 的 `step` 从 0 开始，而 `get_lr(0)` 恒为 0。必须传 `step + 1`，
    否则第一次参数更新拿到 lr=0，等于空转一步（短训练里影响明显）。
    """
    return torch.optim.lr_scheduler.LambdaLR(
        optimizer,
        lambda step: get_lr(step + 1, total_updates, 1.0, warmup),
    )


def create_stage_strategy(stage: str, beta: float = 0.1, reference_mode: str = "auto"):
    """按阶段名创建对应的无状态训练策略。"""
    if stage == "pretrain":
        return PretrainStrategy()
    if stage == "sft":
        return SFTStrategy()
    if stage == "dpo":
        return DPOStrategy(beta=beta, reference_mode=reference_mode)
    raise ValueError(f"未知训练阶段: {stage}")


def _data_fingerprint(stage: str, processed_dir: Path, mode: str = "meta") -> str:
    """数据指纹 = meta + val 索引；content 模式再纳入所有二进制数组。"""
    if mode not in ("meta", "content"):
        raise ValueError(f"未知的数据指纹模式: {mode}")
    names = {f"{stage}_meta.json", f"{stage}_val_indices.bin"}
    if mode == "content":
        names.update(path.name for path in processed_dir.glob(f"{stage}_*.bin"))
    digest = hashlib.sha256()
    for name in sorted(names):
        digest.update(name.encode("utf-8"))
        digest.update(sha256_file(processed_dir / name).encode("ascii"))
    return digest.hexdigest()


def _load_upstream_weights(model, stage: str) -> None:
    if stage == "pretrain":
        return
    upstream = "pretrain_best.pth" if stage == "sft" else "sft_best.pth"
    path = CKPT_DIR / upstream
    if not path.exists():
        raise FileNotFoundError(f"{stage} 需要上游 checkpoint: {path}；请先完成前一阶段训练")
    model.load_state_dict(torch.load(path, map_location="cpu", weights_only=True))


def ensure_stage_data_matches_config(stage: str, dataset, expected_seq_len: int) -> None:
    """训练前核对数据行宽没有超过配置上界。

    prepare 按「数据里实际最长的样本」存储行宽（配置里的 seq_len 只是上界），
    所以数据比配置窄是正常的；比配置宽才说明这份数据是用更大的 seq_len
    准备的，必须重跑 prepare——否则训练会拿到与配置不一致的样本。
    """
    data_seq_len = int(dataset.meta["seq_len"])
    if data_seq_len > int(expected_seq_len):
        raise ValueError(
            f"{stage} 数据 seq_len={data_seq_len} 超过配置上界 seq_len={expected_seq_len}；"
            "请用同一份配置重新运行 MiniLLM-Lab prepare"
        )


def ensure_stage_processed(stage: str, config) -> None:
    """训练启动前检查 processed 数据；缺失时自动触发下载与预处理。"""
    if (PROCESSED_DIR / f"{stage}_meta.json").is_file():
        return
    from llm_lab.data.prepare import prepare_all

    print(f"[{stage}] 未发现已预处理数据，自动执行数据准备 ...")
    prepare_all(
        dataset_size=config.dataset_size,
        seq_lens={stage: getattr(config, stage).seq_len},
        offline=not config.data.auto_download,
        stages=[stage],
        dataset_files=config.data.files,
        raw_dir=config.data.raw_dir,
    )


def run_training_stage(
    stage: str,
    *,
    config_path: str | Path | None = None,
    resume: bool = True,
    resume_from: str | Path | None = None,
    profile: str | None = None,
    output_dir: str | Path | None = None,
    event_sink=None,
    control=None,
):
    """装配并执行一个训练阶段。"""
    config = load_config(Path(config_path) if config_path else CONFIG_PATH)
    if profile is not None:
        config.hardware.profile = profile
    ensure_stage_processed(stage, config)
    # 必须赶在模型初始化与 DataLoader 创建之前固定随机源，
    # 否则 seed 对权重初始化与采样顺序都不生效
    seed_everything(config.seed)
    stage_cfg = getattr(config, stage)
    tokenizer_dir = Path(__file__).resolve().parents[2] / "llm_lab" / "model"
    tokenizer = AutoTokenizer.from_pretrained(str(tokenizer_dir))
    if len(tokenizer) != config.model.vocab_size:
        raise ValueError(f"配置词表 {config.model.vocab_size} 与 tokenizer {len(tokenizer)} 不一致")

    if stage == "dpo":
        dataset = DPODataset(
            PROCESSED_DIR,
            include_index=stage_cfg.reference_mode != "online",
            split="train",
        )
    else:
        dataset = MemmapDataset(PROCESSED_DIR, stage, split="train")

    # 数据行宽必须与配置一致：这是 prepare 与训练之间的显式契约。
    ensure_stage_data_matches_config(stage, dataset, stage_cfg.seq_len)

    model_config = LLMConfig(
        hidden_size=config.model.hidden_size,
        num_layers=config.model.num_layers,
        num_heads=config.model.num_heads,
        num_kv_heads=config.model.num_kv_heads,
        vocab_size=config.model.vocab_size,
        max_seq_len=stage_cfg.seq_len,
    )
    model = LLMForCausalLM(model_config)
    _load_upstream_weights(model, stage)
    reference_model = None
    context = None
    if stage == "dpo":
        reference_model = LLMForCausalLM(model_config)
        reference_model.load_state_dict(model.state_dict())

    dpo_calibrate = None
    if stage == "dpo":

        def dpo_calibrate(plan, theoretical_batch):
            # DPO 的 chosen/rejected 加上参考模型会让峰值远高于单模型估算，
            # 必须用双模型实测校准；这里就地移动到计划设备，build_stage_plan
            # 返回后 runner 会再次 .to(plan.device)，对已就位的模型是无操作。
            model.to(plan.device)
            reference_model.to(plan.device)
            return calibrate_dpo_batch(
                model,
                reference_model,
                plan,
                stage_cfg.seq_len,
                config.model.vocab_size,
                theoretical_batch,
            )

    plan, _ = build_stage_plan(
        config,
        stage,
        stage_cfg,
        config.model,
        model=model if stage != "dpo" else None,
        custom_calibrate=dpo_calibrate,
    )
    model = model.to(plan.device)
    if plan.gradient_checkpointing:
        model.gradient_checkpointing_enable()
    if reference_model is not None:
        reference_model = reference_model.to(plan.device).eval()
        for parameter in reference_model.parameters():
            parameter.requires_grad = False
        context = DPOContext(reference_model)

    # 优先用「划分后」的顺序长度：验证集被排除后，采样器看到的是真实训练样本
    lengths = getattr(dataset, "sampling_lengths", None)
    if lengths is None:
        lengths = getattr(dataset, "lengths", None)
    if lengths is not None:
        sampler = LengthBucketBatchSampler(lengths, plan.micro_batch_size, seed=config.seed)
        dataloader = DataLoader(
            dataset,
            batch_sampler=sampler,
            num_workers=0,
            pin_memory=plan.device == "cuda",
            # 变长数据按 batch 内最长补齐（labels 用 -100 不计 loss）
            collate_fn=dynamic_collate,
        )
    else:
        dataloader = DataLoader(
            dataset,
            batch_size=plan.micro_batch_size,
            shuffle=True,
            num_workers=0,
            pin_memory=plan.device == "cuda",
            generator=torch.Generator().manual_seed(config.seed),
            collate_fn=dynamic_collate,
        )
    optimizer = build_optimizer(model, stage_cfg.learning_rate, plan)
    updates_per_epoch = math.ceil(len(dataloader) / max(1, plan.accumulation_steps))
    total_updates = max(1, updates_per_epoch * stage_cfg.epochs)
    warmup = {"pretrain": 100, "sft": 50, "dpo": 30}[stage]
    scheduler = build_lr_scheduler(optimizer, total_updates, warmup)
    scaler = make_grad_scaler(plan)

    compatibility = CheckpointCompatibility(
        # checkpoint 兼容性只严格校验语义层(模型结构/训练参数/seed);
        # 运行时层(设备/精度/内存策略)换机器继续训练是合法的,仅提示
        config_fingerprint=config.semantic_fingerprint(stage),
        runtime_fingerprint=config.runtime_fingerprint(),
        tokenizer_fingerprint=fingerprint_tokenizer_directory(tokenizer_dir),
        data_fingerprint=_data_fingerprint(stage, PROCESSED_DIR, config.data.fingerprint_mode),
        stage=stage,
    )
    if stage == "dpo" and stage_cfg.reference_mode != "online":
        cache_compatibility = ReferenceCacheCompatibility(
            checkpoint_fingerprint=sha256_file(CKPT_DIR / "sft_best.pth"),
            data_fingerprint=compatibility.data_fingerprint,
            tokenizer_fingerprint=compatibility.tokenizer_fingerprint,
            max_seq_len=stage_cfg.seq_len,
        )
        cache_dir = CKPT_DIR / "dpo_reference_cache"
        try:
            reference_cache = ReferenceLogProbCache.load(cache_dir, cache_compatibility)
        except ValueError:
            if stage_cfg.reference_mode == "cache":
                raise
            reference_cache = ReferenceLogProbCache.build(
                cache_dir, reference_model, dataset, cache_compatibility, device=plan.device
            )
        context = DPOContext(reference_model=None, reference_cache=reference_cache)
        del reference_model
    manager = CheckpointManager(CKPT_DIR / f"{stage}_state")
    artifacts = RunArtifacts.create(Path(output_dir) if output_dir else RUNS_DIR, stage)
    artifacts.write_json("resolved_config.json", asdict(config))
    artifacts.write_json("data_manifest.json", dataset.meta)
    artifacts.write_json("runtime_plan.json", asdict(plan))
    selected_resume = Path(resume_from) if resume_from is not None else None
    if resume and selected_resume is None:
        try:
            selected_resume = manager.latest_path()
        except FileNotFoundError:
            pass

    strategy = create_stage_strategy(
        stage, beta=stage_cfg.beta, reference_mode=stage_cfg.reference_mode
    )
    trainer = Trainer(
        model=model,
        optimizer=optimizer,
        scheduler=scheduler,
        strategy=strategy,
        dataloader=dataloader,
        checkpoint_manager=manager,
        compatibility=compatibility,
        epochs=stage_cfg.epochs,
        device=plan.device,
        context=context,
        scaler=scaler,
        accumulation_steps=plan.accumulation_steps,
        checkpoint_min_interval_seconds=2.0,
        autocast_factory=lambda: autocast_context(plan),
        artifacts=artifacts,
        event_sink=event_sink,
        control=control,
    )
    summary = trainer.fit(resume_from=selected_resume)
    CKPT_DIR.mkdir(parents=True, exist_ok=True)
    # 原子写:这个文件是下一阶段(sft/dpo)的强制上游依赖,进程崩溃时
    # 不能留下一份半写的 best 权重把下游 load_state_dict 毒死。
    # 与 checkpoints.py 的 tmp+os.replace 口径一致。
    best_path = CKPT_DIR / f"{stage}_best.pth"
    torch.save(model.state_dict(), best_path.with_suffix(".pth.tmp"))
    _replace_with_retry(best_path.with_suffix(".pth.tmp"), best_path)
    print(f"  最佳权重: {best_path}", flush=True)
    return summary
