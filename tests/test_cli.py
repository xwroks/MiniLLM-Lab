"""统一 CLI 参数路由测试。"""

from __future__ import annotations

import sys
from pathlib import Path
from types import SimpleNamespace

import pytest

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def test_commands_dispatch_without_side_effects():
    from llm_lab.cli import main

    calls = []
    handlers = {
        name: (lambda args, command=name: calls.append((command, args)) or 0)
        for name in ("doctor", "prepare", "train", "evaluate", "generate", "serve", "benchmark")
    }
    commands = [
        ["doctor"],
        ["prepare", "--config", "custom.yaml", "--offline"],
        ["train", "sft", "--no-resume", "--profile", "minimal"],
        ["evaluate", "dpo", "--output-dir", "out"],
        ["generate", "--prompt", "你好", "--max-tokens", "8"],
        ["serve", "--host", "127.0.0.1", "--port", "9000"],
        ["benchmark", "--profile", "minimal", "--steps", "2"],
    ]
    for argv in commands:
        assert main(argv, handlers=handlers) == 0
    assert [call[0] for call in calls] == [item[0] for item in commands]
    assert calls[2][1].stage == "sft"
    assert calls[1][1].offline is True
    assert calls[2][1].resume is False
    assert calls[4][1].max_tokens == 8


def test_train_requires_valid_stage():
    from llm_lab.cli import main

    for argv in (["train"], ["train", "invalid"]):
        try:
            main(argv, handlers={})
        except SystemExit as exc:
            assert exc.code != 0
        else:
            raise AssertionError("非法训练阶段应由 argparse 拒绝")


def test_console_cli_refuses_public_host():
    from llm_lab.cli import main

    assert main(["console", "--host", "0.0.0.0", "--no-open"]) == 2


def test_train_accepts_auto_profile():
    from llm_lab.cli import build_parser

    args = build_parser().parse_args(["train", "sft", "--profile", "auto"])
    assert args.profile == "auto"


def test_serve_exposes_admission_flags():
    from llm_lab.cli import build_parser

    parser = build_parser()
    args = parser.parse_args(["serve", "--reject-on-full", "--queue-timeout", "3"])
    assert args.reject_on_full is True
    assert args.queue_timeout == 3.0

    defaults = parser.parse_args(["serve"])
    assert defaults.reject_on_full is False
    assert defaults.queue_timeout is None


def test_cli_configures_console_output(monkeypatch):
    import core.output
    from llm_lab.cli import main

    calls = []
    monkeypatch.setattr(core.output, "configure_console_output", lambda: calls.append(True))

    assert main(["doctor"], handlers={"doctor": lambda _args: 0}) == 0
    assert calls == [True]


def _touch(path: Path) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(b"checkpoint")


def test_eval_checkpoint_prefers_stage_specific_best(tmp_path):
    from llm_lab.cli import resolve_eval_checkpoint

    _touch(tmp_path / "dpo_best.pth")
    _touch(tmp_path / "sft_best.pth")

    selected = resolve_eval_checkpoint("sft", None, checkpoint_dir=tmp_path)
    assert Path(selected).name == "sft_best.pth"


def test_eval_checkpoint_falls_back_to_state_latest(tmp_path):
    from llm_lab.cli import resolve_eval_checkpoint

    _touch(tmp_path / "sft_state" / "latest.pth")

    selected = resolve_eval_checkpoint("sft", None, checkpoint_dir=tmp_path)
    assert Path(selected).as_posix().endswith("sft_state/latest.pth")


def test_eval_checkpoint_missing_stage_checkpoint_is_clear(tmp_path):
    from llm_lab.cli import resolve_eval_checkpoint

    _touch(tmp_path / "dpo_best.pth")

    with pytest.raises(FileNotFoundError, match="sft"):
        resolve_eval_checkpoint("sft", None, checkpoint_dir=tmp_path)


def test_eval_checkpoint_explicit_path_is_respected(tmp_path):
    from llm_lab.cli import resolve_eval_checkpoint

    explicit = tmp_path / "custom.pth"
    assert resolve_eval_checkpoint("sft", str(explicit), checkpoint_dir=tmp_path) == str(explicit)


def test_dpo_eval_strategy_uses_config_beta_and_online_reference():
    from llm_lab.cli import build_eval_strategy

    config = SimpleNamespace(dpo=SimpleNamespace(beta=0.37))
    strategy = build_eval_strategy("dpo", config)

    assert strategy.name == "DPO"
    assert strategy.beta == 0.37
    assert strategy.reference_mode == "online"


def test_dpo_eval_reference_defaults_to_sft_best(tmp_path):
    from llm_lab.cli import resolve_eval_reference_checkpoint

    _touch(tmp_path / "sft_best.pth")
    selected = resolve_eval_reference_checkpoint(None, checkpoint_dir=tmp_path)
    assert Path(selected).name == "sft_best.pth"

    explicit = tmp_path / "reference.pth"
    assert resolve_eval_reference_checkpoint(str(explicit), checkpoint_dir=tmp_path) == str(
        explicit
    )


if __name__ == "__main__":
    tests = [
        test_commands_dispatch_without_side_effects,
        test_train_requires_valid_stage,
        test_console_cli_refuses_public_host,
        test_serve_exposes_admission_flags,
    ]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} CLI tests")
