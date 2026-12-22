"""MiniLLM-Lab 的统一命令行入口。"""

from __future__ import annotations

import argparse
import secrets
import socket
import sys
import webbrowser
from collections.abc import Callable
from pathlib import Path

Handler = Callable[[argparse.Namespace], int | None]

PROJECT_ROOT = Path(__file__).resolve().parents[1]
CHECKPOINT_DIR = PROJECT_ROOT / "checkpoints"

# 旧命令名：项目更名后作为弃用别名保留，1.x 生命周期内仍可调用
LEGACY_PROGRAM_NAMES = frozenset({"LLM-Lab"})


def _warn_legacy_program_name() -> None:
    """以旧命令名调用时打印迁移提示（只提示，不影响退出码）。"""
    program = Path(sys.argv[0]).stem if sys.argv and sys.argv[0] else ""
    if program in LEGACY_PROGRAM_NAMES:
        print(
            "提示：命令 LLM-Lab 已更名为 MiniLLM-Lab，旧名将在后续版本移除，请改用 MiniLLM-Lab。",
            file=sys.stderr,
        )


def _doctor(args: argparse.Namespace) -> int:
    from llm_lab.readiness import run_doctor

    return run_doctor(output_format=args.format, output=args.output)


def _prepare(args: argparse.Namespace) -> int:
    from core.config import load_config
    from llm_lab.data.prepare import prepare_all

    config = load_config(Path(args.config) if args.config else None)
    prepare_all(
        dataset_size=config.dataset_size,
        seq_lens={stage: getattr(config, stage).seq_len for stage in ("pretrain", "sft", "dpo")},
        offline=args.offline or not config.data.auto_download,
        stages=args.stages,
        dataset_files=config.data.files,
        raw_dir=config.data.raw_dir,
        synthetic=args.synthetic,
        synthetic_seed=args.synthetic_seed,
    )
    return 0


def _ready(args: argparse.Namespace) -> int:
    from llm_lab.readiness import run_ready

    return run_ready(
        args.stage,
        config_path=args.config,
        allow_cpu=args.allow_cpu,
        min_free_disk_gb=args.min_free_disk_gb,
        project_root=args.project_root,
        output_format=args.format,
        output=args.output,
    )


def _train(args: argparse.Namespace) -> int:
    from llm_lab.training.runner import run_training_stage

    run_training_stage(
        args.stage,
        config_path=args.config,
        resume=args.resume,
        profile=args.profile,
        output_dir=args.output_dir,
    )
    return 0


def _generate(args: argparse.Namespace) -> int:
    from llm_lab.api.server import load_generation_engine
    from llm_lab.inference import GenerationRequest

    engine = load_generation_engine(args.checkpoint, args.config)
    result = engine.generate(
        GenerationRequest(
            prompt=args.prompt,
            max_tokens=args.max_tokens,
            temperature=args.temperature,
            top_p=args.top_p,
            seed=args.seed,
        )
    )
    print(result.text)
    return 0


def resolve_eval_checkpoint(
    stage: str,
    checkpoint: str | None,
    *,
    checkpoint_dir: Path | None = None,
) -> str:
    """返回评估用的 checkpoint：显式路径优先，否则只找该阶段自己的权重。

    不能沿用 `load_generation_engine(None)` 的全局优先顺序（dpo → sft →
    pretrain）：那会把 DPO 权重静默当成 SFT 模型评估。
    """
    if checkpoint:
        return checkpoint
    directory = Path(checkpoint_dir) if checkpoint_dir is not None else CHECKPOINT_DIR
    candidates = (
        directory / f"{stage}_best.pth",
        directory / f"{stage}_state" / "latest.pth",
    )
    for candidate in candidates:
        if candidate.is_file():
            return str(candidate)
    raise FileNotFoundError(
        f"找不到 {stage} 阶段的 checkpoint；请先完成该阶段训练，"
        "或用 --checkpoint 显式指定要评估的权重"
    )


def resolve_eval_reference_checkpoint(
    checkpoint: str | None,
    *,
    checkpoint_dir: Path | None = None,
) -> str:
    """返回 DPO 评估的参考模型权重；默认使用 SFT 终点权重。"""
    if checkpoint:
        return checkpoint
    directory = Path(checkpoint_dir) if checkpoint_dir is not None else CHECKPOINT_DIR
    candidate = directory / "sft_best.pth"
    if not candidate.is_file():
        raise FileNotFoundError(
            "DPO 评估需要 SFT 参考模型 checkpoints/sft_best.pth；"
            "请先完成 SFT 训练，或用 --reference-checkpoint 显式指定"
        )
    return str(candidate)


def build_eval_strategy(stage: str, config):
    """构造评估策略；DPO 使用配置里的 beta，并强制在线参考模型。"""
    from llm_lab.training.runner import create_stage_strategy

    if stage == "dpo":
        # 评估时我们显式加载冻结的 SFT 参考模型，因此走 online 分支；
        # reference_mode=cache 只是训练期的性能优化，不改变 DPO 的数学定义。
        return create_stage_strategy("dpo", beta=config.dpo.beta, reference_mode="online")
    return create_stage_strategy(stage)


def _evaluate(args: argparse.Namespace) -> int:
    from torch.utils.data import DataLoader

    from core.config import load_config
    from llm_lab.api.server import load_generation_engine
    from llm_lab.data import DPODataset, MemmapDataset, dynamic_collate
    from llm_lab.evaluation import Evaluator
    from llm_lab.evaluation.evaluator import validate_eval_sequence_length
    from llm_lab.training import DPOContext
    from llm_lab.training.engine import PROCESSED_DIR

    config = load_config(Path(args.config) if args.config else None)
    checkpoint = resolve_eval_checkpoint(args.stage, args.checkpoint)
    engine = load_generation_engine(checkpoint, args.config)
    # 泛化能力只能在「模型没见过」的数据上衡量：评估固定使用验证集划分
    dataset = (
        DPODataset(PROCESSED_DIR, split="val")
        if args.stage == "dpo"
        else MemmapDataset(PROCESSED_DIR, args.stage, split="val")
    )
    validate_eval_sequence_length(
        args.stage,
        int(dataset.meta["seq_len"]),
        int(engine.model.config.max_seq_len),
    )
    strategy = build_eval_strategy(args.stage, config)
    context = None
    if args.stage == "dpo":
        reference_checkpoint = resolve_eval_reference_checkpoint(
            getattr(args, "reference_checkpoint", None)
        )
        if Path(reference_checkpoint).resolve() == Path(checkpoint).resolve():
            raise ValueError(
                "DPO 评估的 policy 与参考模型不能是同一个 checkpoint；"
                "参考模型应为 SFT 终点权重，或用 --reference-checkpoint 指定"
            )
        reference_engine = load_generation_engine(reference_checkpoint, args.config)
        reference_model = reference_engine.model
        reference_model.eval()
        for parameter in reference_model.parameters():
            parameter.requires_grad = False
        context = DPOContext(reference_model)
    result = Evaluator(args.output_dir, engine).evaluate(
        engine.model,
        DataLoader(dataset, batch_size=1, shuffle=False, collate_fn=dynamic_collate),
        strategy,
        context=context,
    )
    print(f"{result.stage}: {result.metrics}")
    return 0


def _serve(args: argparse.Namespace) -> int:
    from llm_lab.api.server import run_server

    run_server(
        checkpoint_path=args.checkpoint,
        config_path=args.config,
        host=args.host,
        port=args.port,
        max_concurrency=args.max_concurrency,
        reject_on_full=args.reject_on_full,
        queue_timeout=args.queue_timeout,
    )
    return 0


def _benchmark(args: argparse.Namespace) -> int:
    import torch

    from core.config import load_config
    from core.hardware import autocast_context, detect_hardware, make_grad_scaler
    from llm_lab.evaluation import run_benchmark
    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM
    from llm_lab.runtime import resolve_runtime_plan

    config = load_config(Path(args.config) if args.config else None)
    config.hardware.profile = args.profile
    hardware = detect_hardware()
    plan = resolve_runtime_plan(config, hardware)
    sequence_length = min(config.pretrain.seq_len, plan.sequence_length_limit)
    model = LLMForCausalLM(
        LLMConfig(
            hidden_size=config.model.hidden_size,
            num_layers=config.model.num_layers,
            num_heads=config.model.num_heads,
            num_kv_heads=config.model.num_kv_heads,
            vocab_size=config.model.vocab_size,
            max_seq_len=sequence_length,
        )
    ).to(plan.device)
    if plan.gradient_checkpointing:
        model.gradient_checkpointing_enable()
    optimizer = torch.optim.AdamW(model.parameters(), lr=1e-4)
    scaler = make_grad_scaler(plan)
    inputs = torch.randint(
        0, config.model.vocab_size, (plan.micro_batch_size, sequence_length), device=plan.device
    )

    def step():
        optimizer.zero_grad(set_to_none=True)
        with autocast_context(plan):
            output = model(inputs, labels=inputs)
        if scaler is not None:
            scaler.scale(output["loss"]).backward()
            scaler.step(optimizer)
            scaler.update()
        else:
            output["loss"].backward()
            optimizer.step()
        return inputs.numel()

    result = run_benchmark(
        step,
        output_path=args.output,
        profile=plan.profile,
        model_parameters=sum(parameter.numel() for parameter in model.parameters()),
        sequence_length=sequence_length,
        micro_batch=plan.micro_batch_size,
        effective_batch=plan.effective_batch_size,
        warmup_steps=args.warmup,
        measured_steps=args.steps,
        device=plan.device,
        toggles={
            "amp": plan.use_amp,
            "checkpoint": plan.gradient_checkpointing,
            "length_bucketing": True,
            "dpo_cache": True,
            "kv_cache": True,
        },
        cuda_only=args.cuda_only,
    )
    print(result)
    return 0


def _console(args: argparse.Namespace) -> int:
    if args.host != "127.0.0.1":
        raise ValueError("训练控制台仅允许监听 127.0.0.1")
    import uvicorn

    from llm_lab.console.app import ConsoleSettings, create_console_app

    port = args.port
    if port == 0:
        with socket.socket() as probe:
            probe.bind((args.host, 0))
            port = int(probe.getsockname()[1])
    token = secrets.token_urlsafe(32)
    origin = f"http://{args.host}:{port}"
    settings = ConsoleSettings(
        project_root=Path(__file__).resolve().parents[1],
        state_dir=Path(args.state_dir),
        host=args.host,
        port=port,
        session_token=token,
        allowed_origins={origin},
        allowed_hosts={f"{args.host}:{port}", f"localhost:{port}"},
    )
    url = f"{origin}/?token={token}"
    print(f"MiniLLM-Lab 控制台: {url}")
    if args.open:
        webbrowser.open(url)
    uvicorn.run(create_console_app(settings), host=args.host, port=port)
    return 0


DEFAULT_HANDLERS: dict[str, Handler] = {
    "doctor": _doctor,
    "prepare": _prepare,
    "ready": _ready,
    "train": _train,
    "evaluate": _evaluate,
    "generate": _generate,
    "serve": _serve,
    "benchmark": _benchmark,
    "console": _console,
}


def build_parser() -> argparse.ArgumentParser:
    """构造 CLI 解析器；测试与命令行共用这一份定义。"""
    parser = argparse.ArgumentParser(prog="MiniLLM-Lab", description="低资源大模型实验室")
    commands = parser.add_subparsers(dest="command", required=True)

    doctor = commands.add_parser("doctor", help="检查运行环境")
    doctor.add_argument("--format", choices=("text", "json"), default="text")
    doctor.add_argument("--output")

    prepare = commands.add_parser("prepare", help="预处理本地训练数据")
    prepare.add_argument("--config")
    prepare.add_argument("--offline", action="store_true", help="禁止下载，缺少本地数据时明确失败")
    prepare.add_argument(
        "--synthetic",
        action="store_true",
        help="生成极小的合成语料（几百 KB）再处理，不需要下载真实数据",
    )
    prepare.add_argument(
        "--synthetic-seed",
        type=int,
        default=42,
        help="合成语料的随机种子（默认 42）",
    )
    prepare.add_argument(
        "--stages",
        nargs="+",
        default=None,
        metavar="STAGE",
        help="只处理指定阶段，可写 pretrain、sft、dpo，或逗号分隔（默认全部）",
    )

    ready = commands.add_parser("ready", help="检查指定训练阶段是否已就绪")
    ready.add_argument("--stage", required=True, choices=("pretrain", "sft", "dpo"))
    ready.add_argument("--config")
    ready.add_argument("--format", choices=("text", "json"), default="text")
    ready.add_argument("--output")
    ready.add_argument("--allow-cpu", action="store_true")
    ready.add_argument("--min-free-disk-gb", type=float)
    ready.add_argument("--project-root", help=argparse.SUPPRESS)

    train = commands.add_parser("train", help="训练指定阶段")
    train.add_argument("stage", choices=("pretrain", "sft", "dpo"))
    train.add_argument("--config")
    train.add_argument("--profile", choices=("auto", "minimal", "balanced", "throughput"))
    train.add_argument("--output-dir")
    train.add_argument("--resume", action=argparse.BooleanOptionalAction, default=True)

    evaluate = commands.add_parser("evaluate", help="评估指定阶段")
    evaluate.add_argument("stage", choices=("pretrain", "sft", "dpo"))
    evaluate.add_argument("--config")
    evaluate.add_argument("--checkpoint")
    evaluate.add_argument(
        "--reference-checkpoint",
        help="DPO 评估的参考模型权重（默认 checkpoints/sft_best.pth）",
    )
    evaluate.add_argument("--output-dir", default="runs/evaluation")

    generate_parser = commands.add_parser("generate", help="生成文本")
    generate_parser.add_argument("--prompt", required=True)
    generate_parser.add_argument("--config")
    generate_parser.add_argument("--checkpoint")
    generate_parser.add_argument("--max-tokens", type=int, default=128)
    generate_parser.add_argument("--temperature", type=float, default=0.7)
    generate_parser.add_argument("--top-p", type=float, default=0.9)
    generate_parser.add_argument("--seed", type=int)

    serve = commands.add_parser("serve", help="启动 Chat Completions 服务")
    serve.add_argument("--config")
    serve.add_argument("--checkpoint")
    serve.add_argument("--host", default="127.0.0.1")
    serve.add_argument("--port", type=int, default=8998)
    serve.add_argument("--max-concurrency", type=int, default=1)
    serve.add_argument("--reject-on-full", action="store_true")
    serve.add_argument("--queue-timeout", type=float, default=None)
    benchmark = commands.add_parser("benchmark", help="运行可重复资源基准")
    benchmark.add_argument(
        "--profile", choices=("minimal", "balanced", "throughput"), default="minimal"
    )
    benchmark.add_argument("--steps", type=int, default=5)
    benchmark.add_argument("--warmup", type=int, default=1)
    benchmark.add_argument("--config")
    benchmark.add_argument("--output", default="runs/benchmark.json")
    benchmark.add_argument("--cuda-only", action="store_true")
    console = commands.add_parser("console", help="启动本地训练控制台")
    console.add_argument("--host", default="127.0.0.1")
    console.add_argument("--port", type=int, default=0)
    console.add_argument("--state-dir", default="runs/.console")
    console.add_argument(
        "--open",
        action=argparse.BooleanOptionalAction,
        default=True,
        help="自动打开浏览器",
    )
    return parser


def main(argv: list[str] | None = None, *, handlers: dict[str, Handler] | None = None) -> int:
    """命令行入口：解析参数并分发到 doctor/prepare/train 等子命令。"""
    from core.output import configure_console_output

    configure_console_output()
    _warn_legacy_program_name()
    args = build_parser().parse_args(argv)
    selected = (handlers or DEFAULT_HANDLERS).get(args.command)
    if selected is None:
        raise RuntimeError(f"未注册命令处理器: {args.command}")
    try:
        return int(selected(args) or 0)
    except (FileNotFoundError, ValueError) as exc:
        print(f"错误：{exc}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    raise SystemExit(main())
