"""
MiniLLM-Lab 核心模块单元测试

用法：
    uv run python tests/test_core.py

验证：
1.  配置加载（含新的自适应配置项）
2.  模型前向传播
3.  Tokenizer 加载
4.  显存计算（含 AMP / 检查点 / SDPA 的省显存对比）
5.  学习率调度
6.  DPO 损失
7.  Checkpoint 保存/加载
8.  硬件探测与运行时工具（精度决策 / 梯度累积 / autocast / 优化器）
9.  阶段运行时计划 build_stage_plan（CPU 自适应路径）
10. KV Cache 正确性（预填充 + 增量与全量前向一致）
11. 梯度检查点（可反传、参数都有梯度、与普通前向 loss 一致）
"""

import math
import sys
import tempfile
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

import torch
from transformers import AutoTokenizer

from core.output import configure_console_output

configure_console_output()


def test_config_loading():
    """测试配置加载"""
    print("[1/11] 测试配置加载...")
    from core.config import auto_calculate_batch_size, estimate_model_params, load_config

    config = load_config()
    # 新默认：显存上限为 None = 自动探测物理显存（8GB 只是保底，不再写死）
    assert config.hardware.vram_limit_gb is None, "默认显存上限应为 None（自动探测）"
    assert config.hardware.device == "auto", "默认设备应为 auto"
    assert config.hardware.precision == "auto", "默认精度应为 auto"
    assert config.hardware.gradient_checkpointing == "auto"
    assert config.hardware.auto_tune is True
    assert config.hardware.target_effective_batch_size > 0
    assert config.model.hidden_size > 0, "hidden_size 应该大于 0"
    assert config.hardware.on_oom == "auto_reduce", "默认 OOM 策略应该是 auto_reduce"
    assert config.hardware.warn_threshold == 0.85, "默认警告阈值应该是 0.85"
    assert config.dataset_size in ("miniature", "standard"), "数据量档位应合法"
    # 各阶段都应有梯度累积配置项（默认 None = 自动）
    assert hasattr(config.pretrain, "gradient_accumulation_steps")

    params = estimate_model_params(config.model)
    assert params > 0, "参数量应该大于 0"

    # 未指定显存（CPU / 自动）时给出保守 batch
    batch_size = auto_calculate_batch_size(
        config.model,
        None,
        config.pretrain.seq_len,
    )
    assert batch_size >= 1, "batch_size 应该至少是 1"

    print(f"  ✅ 配置加载正常 (~{params / 1e6:.1f}M, 自动 batch={batch_size})")


def test_model_forward():
    """测试模型前向传播"""
    print("\n[2/11] 测试模型前向传播...")
    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM, generate

    config = LLMConfig(
        hidden_size=256,
        num_layers=2,
        num_heads=4,
        num_kv_heads=2,
        vocab_size=6400,
        max_seq_len=64,
    )
    model = LLMForCausalLM(config)

    input_ids = torch.randint(0, 6400, (2, 32))
    outputs = model(input_ids)
    assert outputs["logits"].shape == (2, 32, 6400), f"logits shape 不对: {outputs['logits'].shape}"

    labels = input_ids.clone()
    outputs_with_loss = model(input_ids, labels=labels)
    assert outputs_with_loss["loss"] is not None and outputs_with_loss["loss"].item() > 0

    # 测试生成（默认走 KV cache）
    prompt = torch.randint(0, 6400, (1, 10))
    generated = generate(model, prompt, max_new_tokens=5, temperature=0.7)
    assert generated.shape[1] == 15, f"生成长度不对: {generated.shape[1]}"

    # 验证因果性：同一前缀前 10 个 token 应该不变
    assert torch.equal(generated[0, :10], prompt[0]), "生成不应改变前缀"

    print(f"  ✅ 模型前向/生成正常 (loss={outputs_with_loss['loss'].item():.4f})")


def test_tokenizer():
    """测试 tokenizer 加载和使用"""
    print("\n[3/11] 测试 Tokenizer...")
    tokenizer_path = ROOT_DIR / "llm_lab" / "model"
    tokenizer = AutoTokenizer.from_pretrained(str(tokenizer_path))

    assert len(tokenizer) == 6400, f"词表大小应该是 6400，实际: {len(tokenizer)}"

    text = "你好，世界！"
    tokens = tokenizer.encode(text)
    assert len(tokens) > 0
    # 编码-解码可逆
    decoded = tokenizer.decode(tokens)
    assert text in decoded, f"解码应还原原文: {decoded}"

    print(f"  ✅ Tokenizer 正常 (词表 {len(tokenizer)}, 编解码可逆)")


def test_vram_calculation():
    """测试显存计算（含 AMP / 梯度检查点 / SDPA 的省显存对比）"""
    print("\n[4/11] 测试显存计算与优化估算...")
    from core.config import ModelConfig, estimate_vram_usage

    config = ModelConfig(
        hidden_size=256, num_layers=4, num_heads=4, num_kv_heads=2, vocab_size=6400
    )
    usage = estimate_vram_usage(config, micro_batch_size=2, seq_len=128)
    assert usage["total_gb"] > 0

    # DPO 应该比 pretrain 多占显存（ref 模型 + 第二次前向激活）
    usage_dpo = estimate_vram_usage(config, micro_batch_size=2, seq_len=128, stage="dpo")
    assert usage_dpo["ref_model_gb"] > 0, "DPO 应该计算 ref 模型显存"
    assert usage_dpo["total_gb"] > usage["total_gb"], "DPO 总显存应该更大"

    # —— 优化开关的显存对比（这是本次性能优化的核心理论模型）——
    fp32 = estimate_vram_usage(config, 4, 128, precision="fp32", use_sdpa=True)
    bf16 = estimate_vram_usage(config, 4, 128, precision="bf16", use_sdpa=True)
    # 1) AMP(bf16) 激活值应约为 fp32 的一半
    assert bf16["activations_gb"] < fp32["activations_gb"], "bf16 激活显存应小于 fp32"
    # 2) 梯度检查点应进一步显著降低激活显存
    cp = estimate_vram_usage(
        config, 4, 128, precision="bf16", gradient_checkpointing=True, use_sdpa=True
    )
    assert cp["activations_gb"] < bf16["activations_gb"], "开检查点后激活显存应更小"
    # 3) 手写注意力（物化 seq×seq）应不小于 SDPA
    manual = estimate_vram_usage(config, 4, 128, precision="bf16", use_sdpa=False)
    assert manual["total_gb"] >= bf16["total_gb"], "手写注意力显存不应低于 SDPA"

    print(
        f"  ✅ 显存计算正常 (pretrain={usage['total_gb']:.2f}GB, dpo={usage_dpo['total_gb']:.2f}GB)"
    )
    print(
        f"     激活显存 fp32={fp32['activations_gb']:.3f} > bf16={bf16['activations_gb']:.3f} "
        f"> bf16+检查点={cp['activations_gb']:.3f} GB"
    )


def test_lr_schedule():
    """测试学习率调度（warmup + cosine）"""
    print("\n[5/11] 测试学习率调度...")
    from llm_lab.training.engine import get_lr

    base_lr = 1e-3
    total = 1000
    warmup = 100

    # warmup 起点 lr 应该是 0
    assert get_lr(0, total, base_lr, warmup) < 1e-9, "warmup 起点 lr 应接近 0"
    # warmup 结束时 lr 应达到 base_lr
    assert abs(get_lr(warmup, total, base_lr, warmup) - base_lr) < 1e-6, "warmup 结束应达到 base_lr"
    # 训练结束 lr 应降到 base_lr 的 10%
    final_lr = get_lr(total, total, base_lr, warmup)
    assert abs(final_lr - base_lr * 0.1) < 1e-6, f"结束 lr 应为 base_lr*0.1，实际 {final_lr}"
    # lr 应该单调（warmup 后递减）
    lrs = [get_lr(s, total, base_lr, warmup) for s in range(warmup, total, 100)]
    for a, b in zip(lrs, lrs[1:], strict=False):
        assert b <= a + 1e-9, "warmup 后 lr 应递减"

    print(f"  ✅ 学习率调度正常 (0 -> {base_lr} -> {base_lr * 0.1})")


def test_dpo_loss():
    """测试 DPO 损失函数"""
    print("\n[6/11] 测试 DPO 损失...")
    from llm_lab.training import dpo_loss

    torch.manual_seed(0)
    B = 8
    # 构造场景：policy 给 chosen 更高概率
    policy_chosen = torch.randn(B) + 1.0
    policy_rejected = torch.randn(B) - 1.0
    ref_chosen = torch.zeros(B)
    ref_rejected = torch.zeros(B)

    loss, cr, rr = dpo_loss(policy_chosen, policy_rejected, ref_chosen, ref_rejected, beta=0.1)
    assert loss.item() > 0, "loss 应大于 0"
    assert cr.item() > rr.item(), "chosen reward 应高于 rejected"

    # 初始状态（policy == ref）时，loss 应该约等于 ln(2) ≈ 0.693
    zero = torch.zeros(B)
    loss0, _, _ = dpo_loss(zero, zero, zero, zero, beta=0.1)
    assert abs(loss0.item() - math.log(2)) < 0.01, f"初始 DPO loss 应≈ln(2)，实际 {loss0.item()}"

    print(f"  ✅ DPO loss 正常 (初始={loss0.item():.4f}≈ln2, 偏好场景 loss={loss.item():.4f})")


def test_checkpoint_save_load():
    """测试 checkpoint 保存和加载"""
    print("\n[7/11] 测试 Checkpoint 保存/加载...")
    import llm_lab.training.engine as trainer_mod
    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM
    from llm_lab.training.engine import load_checkpoint, save_checkpoint

    config = LLMConfig(
        hidden_size=64, num_layers=1, num_heads=2, num_kv_heads=1, vocab_size=100, max_seq_len=16
    )
    model1 = LLMForCausalLM(config)

    with tempfile.TemporaryDirectory() as tmpdir:
        orig_ckpt = trainer_mod.CKPT_DIR
        trainer_mod.CKPT_DIR = Path(tmpdir)
        try:
            save_checkpoint(model1, "test", epoch=1, loss=5.0, is_best=True)
            model2 = LLMForCausalLM(config)
            model2 = load_checkpoint(model2, "test", use_best=True)

            # 验证权重一致
            for (n1, p1), (n2, p2) in zip(
                model1.named_parameters(), model2.named_parameters(), strict=True
            ):
                assert n1 == n2 and torch.equal(p1, p2), f"权重 {n1} 加载后不一致"

            assert (Path(tmpdir) / "test_best.pth").exists(), "best checkpoint 应存在"
            assert (Path(tmpdir) / "test_epoch1.pth").exists(), "epoch checkpoint 应存在"
        finally:
            trainer_mod.CKPT_DIR = orig_ckpt

    print("  ✅ Checkpoint 保存/加载正常（含 best）")


def test_hardware_runtime():
    """测试硬件探测与运行时工具"""
    print("\n[8/11] 测试硬件探测 / 精度决策 / 梯度累积 / 优化器...")
    from core.hardware import (
        RuntimePlan,
        autocast_context,
        build_optimizer,
        compute_accumulation_steps,
        detect_hardware,
        resolve_precision,
    )

    hw = detect_hardware()
    if hw.has_cuda:
        assert hw.device == "cuda" and hw.total_vram_gb > 0
        # auto 精度在 GPU 上必须是三者之一
        precision, use_amp, use_scaler = resolve_precision(hw, "auto")
        assert precision in ("bf16", "fp16")
        assert use_amp is True
        # fp16 才需要 scaler，bf16 不需要
        assert use_scaler == (precision == "fp16")
    else:
        assert hw.device == "cpu"
        precision, use_amp, use_scaler = resolve_precision(hw, "auto")
        assert precision == "fp32" and use_amp is False and use_scaler is False

    # 用户强制 fp32（即使 GPU）也应尊重
    p32, amp32, _ = resolve_precision(hw, "fp32")
    assert p32 == "fp32" and amp32 is False

    # 梯度累积步数：目标 32，micro=8 -> 累积 4 步
    assert compute_accumulation_steps(8, 32) == 4
    assert compute_accumulation_steps(6, 32) == 6  # 向上取整（32/6=5.33 -> 6）
    assert compute_accumulation_steps(0, 32) == 1  # 非法输入兜底
    assert compute_accumulation_steps(64, 32) == 1  # micro 已超过目标，不拆分

    # autocast 上下文在 CPU 上也应能正常进入、不报错
    plan = RuntimePlan(device=hw.device)
    with autocast_context(plan):
        x = torch.randn(4, 4)
    assert x.shape == (4, 4)

    # build_optimizer 应返回 AdamW（GPU 支持时内部自动 fused）
    tiny = torch.nn.Linear(3, 3)
    opt = build_optimizer(tiny, 1e-3, plan)
    assert isinstance(opt, torch.optim.AdamW), "应返回 AdamW"

    print(f"  ✅ 硬件运行时工具正常 (device={hw.device}, auto精度={precision})")


def test_stage_plan():
    """测试 build_stage_plan 在当前设备上的自适应决策"""
    print("\n[9/11] 测试阶段运行时计划 build_stage_plan...")
    from core.config import load_config
    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM
    from llm_lab.training.engine import build_stage_plan

    cfg = load_config()
    # 缩小模型与序列，测试跑得快
    cfg.model.hidden_size = 64
    cfg.model.num_layers = 2
    cfg.model.num_heads = 4
    cfg.model.num_kv_heads = 2
    cfg.model.vocab_size = 256
    cfg.pretrain.seq_len = 32
    cfg.hardware.target_effective_batch_size = 4

    mcfg = LLMConfig(
        hidden_size=64, num_layers=2, num_heads=4, num_kv_heads=2, vocab_size=256, max_seq_len=32
    )
    model = LLMForCausalLM(mcfg)

    plan, hw = build_stage_plan(cfg, "pretrain", cfg.pretrain, cfg.model, model=model)

    assert plan.micro_batch_size >= 1
    assert plan.accumulation_steps >= 1
    assert plan.effective_batch_size == plan.micro_batch_size * plan.accumulation_steps
    # 自动模式下等效 batch 不应小于目标太多（这里 micro=2、目标4 -> 累积2 -> 恰好4）
    if not hw.has_cuda:
        assert plan.device == "cpu" and plan.precision == "fp32"
        assert plan.micro_batch_size == 2, "CPU 理论 micro_batch 保守值应为 2"
        assert plan.accumulation_steps == 2
    else:
        assert plan.device == "cuda"

    print(
        f"  ✅ build_stage_plan 正常 (device={plan.device}, precision={plan.precision}, "
        f"micro={plan.micro_batch_size}, accum={plan.accumulation_steps}, "
        f"effective={plan.effective_batch_size}, 实测={plan.calibrated})"
    )


def test_kv_cache():
    """测试 KV Cache：预填充与增量前向都应与全量前向数值一致"""
    print("\n[10/11] 测试 KV Cache 数值正确性...")
    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM

    torch.manual_seed(0)
    mcfg = LLMConfig(
        hidden_size=64, num_layers=2, num_heads=4, num_kv_heads=2, vocab_size=256, max_seq_len=64
    )
    model = LLMForCausalLM(mcfg)
    model.eval()

    ids = torch.randint(0, 256, (1, 16))
    with torch.no_grad():
        # 1) 全量前向
        full_logits = model(ids)["logits"]

        # 2) cache 预填充：末位 logits 应与全量前向一致
        out = model(ids, use_cache=True)
        pkv = out["past_key_values"]
        prefill_last = out["logits"][:, -1, :]
        assert len(pkv) == mcfg.num_layers, "每层都应有一份 KV cache"
        err_prefill = (prefill_last - full_logits[:, -1, :]).abs().max().item()
        assert err_prefill < 1e-4, f"预填充 logits 与全量不一致: {err_prefill}"

        # 3) 增量一步：只喂 1 个新 token，末位 logits 应与"全量 17 token"一致
        next_tok = torch.randint(0, 256, (1, 1))
        inc = model(next_tok, past_key_values=pkv, use_cache=True)
        full17 = model(torch.cat([ids, next_tok], dim=1))["logits"]
        err_inc = (inc["logits"][:, -1, :] - full17[:, -1, :]).abs().max().item()
        assert err_inc < 1e-3, f"增量前向 logits 与全量不一致: {err_inc}"

    print(f"  ✅ KV Cache 正确 (预填充误差 {err_prefill:.2e}, 增量误差 {err_inc:.2e})")


def test_gradient_checkpointing():
    """测试梯度检查点：能正常反传、参数都有梯度、且【梯度数值】与普通前向逐层一致"""
    print("\n[11/11] 测试梯度检查点...")
    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM

    torch.manual_seed(0)
    # 必须用【多层】模型：单层无法暴露"检查点重算时循环闭包误用最后一层"的问题
    mcfg = LLMConfig(
        hidden_size=64, num_layers=4, num_heads=4, num_kv_heads=2, vocab_size=256, max_seq_len=32
    )
    ids = torch.randint(0, 256, (2, 32))

    # 参考：普通前向 + 反向（fp32，梯度精确）
    model_ref = LLMForCausalLM(mcfg)
    model_ref.train()
    ref_out = model_ref(ids, labels=ids)
    ref_out["loss"].backward()
    ref_loss = ref_out["loss"].item()

    # 被测：同权重、开启梯度检查点
    model = LLMForCausalLM(mcfg)
    model.load_state_dict(model_ref.state_dict())
    model.train()
    model.gradient_checkpointing_enable()
    assert model.gradient_checkpointing is True
    out = model(ids, labels=ids)
    out["loss"].backward()

    # 1) 所有可训练参数都应收到梯度
    missing = [n for n, p in model.named_parameters() if p.requires_grad and p.grad is None]
    assert len(missing) == 0, f"这些参数没有梯度: {missing}"

    # 2) 检查点只是重算激活，前向 loss 应与普通前向一致
    assert abs(out["loss"].item() - ref_loss) < 1e-4, (
        f"检查点前向 loss 应与普通前向一致: {out['loss'].item()} vs {ref_loss}"
    )

    # 3) 【关键回归守护】逐层梯度数值必须一致。
    #    若检查点在层循环里用闭包直接引用循环变量 layer，反向重算会全部落到最后一层，
    #    此时前向 loss 仍正确、参数也"有梯度"，但前面层梯度是错的——只有逐层比对才能抓到。
    worst = 0.0
    worst_name = ""
    for (_n_ref, p_ref), (n_cp, p_cp) in zip(
        model_ref.named_parameters(), model.named_parameters(), strict=True
    ):
        if p_ref.grad is not None and p_cp.grad is not None:
            d = (p_ref.grad - p_cp.grad).abs().max().item()
            if d > worst:
                worst, worst_name = d, n_cp
    assert worst < 1e-4, (
        f"检查点梯度与普通前向不一致（最大误差 {worst:.3e} @ {worst_name}）；"
        f"很可能是反向重算时用错了 Transformer 层"
    )

    # 能正常关闭
    model.gradient_checkpointing_disable()
    assert model.gradient_checkpointing is False

    print(
        f"  ✅ 梯度检查点正常 (loss={out['loss'].item():.4f} 一致、全部参数有梯度、"
        f"逐层梯度最大误差 {worst:.1e})"
    )


def main():
    print("=" * 60)
    print("  MiniLLM-Lab 核心模块单元测试")
    print("=" * 60)
    print()

    tests = [
        test_config_loading,
        test_model_forward,
        test_tokenizer,
        test_vram_calculation,
        test_lr_schedule,
        test_dpo_loss,
        test_checkpoint_save_load,
        test_hardware_runtime,
        test_stage_plan,
        test_kv_cache,
        test_gradient_checkpointing,
    ]

    try:
        for t in tests:
            t()

        print()
        print("=" * 60)
        print(f"  ✅ 全部 {len(tests)} 项测试通过！")
        print("=" * 60)
        print()
        print("  下一步：")
        print("    1. uv run python quickstart.py")
        print("    2. 查看 docs/guide.md 开始系统学习")
        print()

    except AssertionError as e:
        print()
        print("=" * 60)
        print("  ❌ 测试失败！")
        print("=" * 60)
        print(f"  错误: {e}")
        import traceback

        traceback.print_exc()
        sys.exit(1)


if __name__ == "__main__":
    main()
