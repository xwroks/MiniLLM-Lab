"""兼容旧命令的安全推理服务入口。"""

from __future__ import annotations

import argparse
from pathlib import Path

import torch
from transformers import AutoTokenizer

from core.config import load_config
from core.hardware import detect_hardware, resolve_device
from llm_lab.api import create_app
from llm_lab.inference import GenerationEngine
from llm_lab.model.architecture import LLMConfig, LLMForCausalLM

ROOT_DIR = Path(__file__).resolve().parents[2]


def load_generation_engine(
    checkpoint_path: str | None = None, config_path: str | None = None
) -> GenerationEngine:
    """加载 checkpoint 与 tokenizer，构造可用的生成引擎。"""
    config = load_config(Path(config_path) if config_path else None)
    tokenizer = AutoTokenizer.from_pretrained(str(ROOT_DIR / "llm_lab" / "model"))
    model = LLMForCausalLM(
        LLMConfig(
            hidden_size=config.model.hidden_size,
            num_layers=config.model.num_layers,
            num_heads=config.model.num_heads,
            num_kv_heads=config.model.num_kv_heads,
            vocab_size=len(tokenizer),
            max_seq_len=max(config.pretrain.seq_len, config.sft.seq_len, config.dpo.seq_len),
        )
    )
    selected = (
        Path(checkpoint_path)
        if checkpoint_path
        else next(
            (
                ROOT_DIR / "checkpoints" / name
                for name in ("dpo_best.pth", "sft_best.pth", "pretrain_best.pth")
                if (ROOT_DIR / "checkpoints" / name).exists()
            ),
            None,
        )
    )
    if selected is not None:
        payload = torch.load(selected, map_location="cpu", weights_only=True)
        # 兼容两种格式：
        # - *_best.pth：裸 state_dict（阶段终点权重）
        # - *_state/latest.pth：CheckpointManager 保存的完整恢复点，权重在 "model" 下
        state = payload.get("model") if isinstance(payload, dict) else None
        if state is None:
            state = payload
        if not isinstance(state, dict):
            raise ValueError(
                f"checkpoint {selected} 不是可识别的模型权重格式；"
                "请使用训练产出的 *_best.pth 或 *_state/latest.pth"
            )
        try:
            model.load_state_dict(state)
        except RuntimeError as exc:
            details = [line.strip() for line in str(exc).splitlines() if line.strip()]
            interesting = next(
                (
                    line
                    for line in details
                    if line.startswith(("size mismatch", "Missing key", "Unexpected key"))
                ),
                details[0] if details else type(exc).__name__,
            )
            remaining = len(details) - 1
            suffix = f"（另有 {remaining} 行不匹配详情）" if remaining > 0 else ""
            raise ValueError(
                f"checkpoint {selected} 与当前模型结构不匹配；"
                "请用训练该 checkpoint 时的配置（--config）重新运行，"
                "或把 user_config.yaml 的 model.size_preset / model.custom 调整成同一结构。"
                f"首个不匹配: {interesting}{suffix}"
            ) from exc
    else:
        print("警告：未找到 checkpoint，服务使用随机初始化模型")
    device = resolve_device(detect_hardware(), config.hardware.device)
    return GenerationEngine(model.to(device).eval(), tokenizer)


def run_server(
    checkpoint_path: str | None = None,
    config_path: str | None = None,
    host: str = "127.0.0.1",
    port: int = 8998,
    max_concurrency: int = 1,
    *,
    reject_on_full: bool = False,
    queue_timeout: float | None = None,
) -> None:
    """启动 uvicorn 服务，阻塞直到收到中断。"""
    if host not in {"127.0.0.1", "localhost", "::1"}:
        print("安全警告：服务无内置认证，当前监听地址可能暴露给外部网络")
    build_server(
        checkpoint_path,
        config_path,
        host,
        port,
        max_concurrency,
        reject_on_full=reject_on_full,
        queue_timeout=queue_timeout,
    ).run()


def build_server(
    checkpoint_path: str | None = None,
    config_path: str | None = None,
    host: str = "127.0.0.1",
    port: int = 8998,
    max_concurrency: int = 1,
    *,
    reject_on_full: bool = False,
    queue_timeout: float | None = None,
):
    """构造可由 CLI 或 supervisor 驱动的同一 Uvicorn 服务实例。"""
    engine = load_generation_engine(checkpoint_path, config_path)
    import uvicorn

    config = uvicorn.Config(
        create_app(
            engine,
            "MiniLLM-Lab",
            max_concurrency,
            reject_on_full=reject_on_full,
            queue_timeout=queue_timeout,
        ),
        host=host,
        port=port,
        log_level="info",
    )
    return uvicorn.Server(config)


def main(argv: list[str] | None = None) -> None:
    """`python -m llm_lab.api.server` 的入口。"""
    parser = argparse.ArgumentParser(description="MiniLLM-Lab OpenAI Server")
    parser.add_argument("--checkpoint")
    parser.add_argument("--config")
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--port", type=int, default=8998)
    parser.add_argument("--max-concurrency", type=int, default=1)
    parser.add_argument("--reject-on-full", action="store_true")
    parser.add_argument("--queue-timeout", type=float, default=None)
    args = parser.parse_args(argv)
    run_server(
        args.checkpoint,
        args.config,
        args.host,
        args.port,
        args.max_concurrency,
        reject_on_full=args.reject_on_full,
        queue_timeout=args.queue_timeout,
    )


if __name__ == "__main__":
    main()
