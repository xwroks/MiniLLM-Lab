"""
Lab 34: 系统骨架

实验目标：
- 把「默认配置 + 用户覆盖」合并成一份可校验、可指纹化的配置
- 用 argparse 把多个子命令编排成一条命令入口，并验证非法参数被拒绝
- 用一组检查结果实现启动前门禁：fail 拦截、warn 放行
- 按显存选择运行时档位，并看到档位如何影响默认 batch/seq

用法：
    uv run python labs/34_system_skeleton.py
"""

import argparse
import copy
import hashlib
import io
import json
from contextlib import redirect_stderr

from _common import banner, check, configure_console_output, expect, key_points, next_step

# ============================================
# 1. 配置：默认值 → 用户覆盖 → 校验 → 指纹
# ============================================
DEFAULTS = {
    "device": "auto",
    "precision": "auto",
    "gradient_checkpointing": "auto",
    "train": {"lr": 5e-4, "seq_len": 512, "epochs": 3},
    "data": {"raw_dir": "data/raw"},
}


def merge(defaults: dict, overrides: dict) -> dict:
    """深合并：用户只覆盖自己写了的键，其余保留默认。"""
    result = copy.deepcopy(defaults)
    for key, value in overrides.items():
        if isinstance(value, dict) and isinstance(result.get(key), dict):
            result[key] = merge(result[key], value)
        else:
            result[key] = value
    return result


def validate(config: dict) -> None:
    """一次性报出所有字段错误，而不是遇到第一个就退出。"""
    errors: list[str] = []
    if config["device"] not in ("auto", "cuda", "cpu"):
        errors.append("device 只能是 auto/cuda/cpu")
    if config["precision"] not in ("auto", "bf16", "fp16", "fp32"):
        errors.append("precision 只能是 auto/bf16/fp16/fp32")
    if config["train"]["lr"] <= 0:
        errors.append("train.lr 必须大于 0")
    if config["train"]["seq_len"] <= 0:
        errors.append("train.seq_len 必须大于 0")
    if errors:
        raise ValueError("配置校验失败：\n- " + "\n- ".join(errors))


def semantic_fingerprint(config: dict) -> str:
    """决定「这条 loss 曲线长什么样」的字段。"""
    payload = json.dumps(
        {
            "lr": config["train"]["lr"],
            "seq_len": config["train"]["seq_len"],
            "epochs": config["train"]["epochs"],
        },
        sort_keys=True,
    )
    return hashlib.sha256(payload.encode()).hexdigest()[:10]


def runtime_fingerprint(config: dict) -> str:
    """只影响「在哪跑、跑多快」，换机器续训不应阻止。"""
    payload = json.dumps(
        {
            "device": config["device"],
            "precision": config["precision"],
            "checkpointing": config["gradient_checkpointing"],
        },
        sort_keys=True,
    )
    return hashlib.sha256(payload.encode()).hexdigest()[:10]


# ============================================
# 2. CLI：子命令编排
# ============================================
def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="LLM-Lab", description="最小系统骨架")
    sub = parser.add_subparsers(dest="command", required=True)

    train = sub.add_parser("train", help="训练一个阶段")
    train.add_argument("stage", choices=("pretrain", "sft", "dpo"))
    train.add_argument("--profile", choices=("minimal", "balanced", "throughput"))
    train.add_argument("--no-resume", dest="resume", action="store_false", default=True)

    ready = sub.add_parser("ready", help="训练就绪门禁")
    ready.add_argument("--stage", required=True, choices=("pretrain", "sft", "dpo"))

    sub.add_parser("doctor", help="环境诊断")
    return parser


def dispatch(argv: list[str]) -> tuple[str, dict]:
    """解析参数并返回 (子命令, 归一化后的参数)。"""
    args = build_parser().parse_args(argv)
    payload = {key: value for key, value in vars(args).items() if key != "command"}
    return args.command, payload


# ============================================
# 3. 就绪门禁
# ============================================
def gate_exit_code(checks: list[tuple[str, str, str]]) -> int:
    """fail 拦截（退出码 1）；warn 只提示（退出码 0）。"""
    return 1 if any(status == "fail" for _, status, _ in checks) else 0


# ============================================
# 4. 运行时档位
# ============================================
def select_profile(vram_gb: float) -> str:
    if vram_gb <= 4:
        return "minimal"
    if vram_gb <= 8:
        return "balanced"
    return "throughput"


PROFILE_DEFAULTS = {
    "minimal": {"seq_len": 256, "micro_batch": 4},
    "balanced": {"seq_len": 512, "micro_batch": 32},
    "throughput": {"seq_len": 1024, "micro_batch": 128},
}


def main():
    configure_console_output()
    banner("Lab 34: 系统骨架")
    print("一条 `LLM-Lab train pretrain` 背后有四件事：读配置、解析命令、查就绪、选档位。")
    print("这个实验把四件事各做一个最小实现，并给每一步一个可验证的判据。")
    print()

    # [1] 配置合并
    print("[1] 合并配置：用户只覆盖写了的键")
    user = {"precision": "bf16", "train": {"lr": 1e-3}}
    config = merge(DEFAULTS, user)
    print(f"  precision: default=auto → {config['precision']}")
    print(f"  train.lr : default=5e-4 → {config['train']['lr']}")
    print(f"  train.seq_len 保留默认: {config['train']['seq_len']}")
    check(config["precision"] == "bf16", "用户覆盖生效")
    check(config["train"]["seq_len"] == 512, "未覆盖的键保留默认值")
    print()

    # [2] 校验
    print("[2] 校验：非法精度必须被拒绝，并指出字段")
    bad = merge(DEFAULTS, {"precision": "fp8"})
    rejected = False
    try:
        validate(bad)
    except ValueError as error:
        rejected = True
        print(f"  拒绝：{str(error).splitlines()[-1]}")
    check(rejected, "非法配置被拒绝")
    validate(config)
    print()

    # [3] 两种指纹
    print("[3] 指纹：改学习率 vs 改设备")
    base_semantic = semantic_fingerprint(config)
    base_runtime = runtime_fingerprint(config)
    tuned = merge(config, {"train": {"lr": 2e-3}})
    moved = merge(config, {"device": "cpu"})
    print(f"  原配置: semantic={base_semantic} runtime={base_runtime}")
    print(f"  改 lr : semantic={semantic_fingerprint(tuned)} runtime={runtime_fingerprint(tuned)}")
    print(f"  改设备: semantic={semantic_fingerprint(moved)} runtime={runtime_fingerprint(moved)}")
    check(semantic_fingerprint(tuned) != base_semantic, "改学习率会改变语义指纹")
    check(runtime_fingerprint(moved) != base_runtime, "改设备会改变运行时指纹")
    check(semantic_fingerprint(moved) == base_semantic, "改设备不影响语义指纹")
    print()

    # [4] 子命令编排
    print("[4] 命令解析：train / ready / doctor，非法参数退出码 2")
    command, payload = dispatch(["train", "pretrain", "--no-resume"])
    print(f"  dispatch(['train','pretrain','--no-resume']) → {command}, {payload}")
    check(command == "train" and payload["stage"] == "pretrain", "子命令与位置参数被正确解析")
    check(payload["resume"] is False, "--no-resume 被映射成 resume=False")

    rejected = False
    try:
        # argparse 默认会把用法打到 stderr；这里只想演示"退出码 2"，把噪声收起来
        with redirect_stderr(io.StringIO()):
            dispatch(["train", "unknown-stage"])
    except SystemExit as error:
        rejected = error.code == 2
    check(rejected, "非法子命令参数以退出码 2 结束")
    print()

    # [5] 就绪门禁
    print("[5] 门禁：fail 拦截、warn 放行")
    ok_checks = [
        ("config", "pass", "配置校验通过"),
        ("tokenizer", "pass", "tokenizer 存在"),
        ("hardware.vram", "warn", "显存偏紧"),
    ]
    bad_checks = ok_checks + [("data.pretrain", "fail", "缺少 pretrain.jsonl")]
    print(f"  只有 warn: exit={gate_exit_code(ok_checks)}")
    print(f"  含 fail  : exit={gate_exit_code(bad_checks)}")
    check(gate_exit_code(ok_checks) == 0, "只有 warn 时门禁放行")
    check(gate_exit_code(bad_checks) == 1, "出现 fail 时门禁拦截")
    print()

    # [6] 档位
    print("[6] 档位：显存决定默认 seq_len 与 micro batch")
    for vram in (4, 8, 24):
        profile = select_profile(vram)
        default = PROFILE_DEFAULTS[profile]
        print(
            f"  {vram:>2} GB → {profile:<10} seq_len={default['seq_len']} micro_batch={default['micro_batch']}"
        )
    check(select_profile(24) == "throughput", "24GB 选择 throughput")
    check(select_profile(8) == "balanced", "8GB 选择 balanced")
    check(select_profile(4) == "minimal", "4GB 选择 minimal")
    print()

    # [7] 结论
    expect(
        [
            "用户只覆盖写了的键，其余保留默认",
            "非法精度被拒绝并指出字段",
            "改学习率动语义指纹，改设备只动运行时指纹",
            "非法子命令以退出码 2 结束",
            "门禁 fail 拦截、warn 放行",
            "档位随显存从 minimal 到 throughput",
        ]
    )
    key_points(
        [
            "配置系统 = 默认值 + 深合并 + 集中校验 + 两种指纹",
            "CLI 只做「解析 + 分发」，不承载业务逻辑",
            "就绪门禁把「能不能跑」变成退出码，脚本才好判",
            "档位是默认值集合，不是硬编码：用户显式值永远优先",
        ]
    )
    print()
    next_step("跑 labs/35_hardware_eval.py，看硬件自适应与评估框架怎么接上")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `select_profile` 的 8GB 阈值改成 12GB"""
EXPECT = """12GB 的卡从 balanced 变成 throughput"""
