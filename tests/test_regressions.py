"""MiniLLM-Lab 正确性回归测试。"""

from __future__ import annotations

import copy
import io
import sys
import tempfile
from pathlib import Path

import torch

ROOT_DIR = Path(__file__).resolve().parent.parent
if str(ROOT_DIR) not in sys.path:
    sys.path.insert(0, str(ROOT_DIR))


TESTS = []


def regression(fn):
    TESTS.append(fn)
    return fn


@regression
def test_console_output_replaces_unencodable_symbols():
    """GBK 控制台不应因状态符号终止程序；管道/重定向则统一 UTF-8。"""
    from core.output import make_console_safe

    # 终端直连：保持系统本机编码（GBK 终端按 UTF-8 输出反而会乱），
    # 无法表示的状态符号用 ? 替换而不是抛异常
    class _FakeTty:
        def __init__(self):
            self.options = {}

        def isatty(self):
            return True

        def reconfigure(self, **options):
            self.options.update(options)

    tty = _FakeTty()
    make_console_safe(tty)
    assert tty.options == {"errors": "replace"}

    # 管道/重定向：统一改为 UTF-8 —— 中文与 ✅ 都能原样落盘，
    # 读取端按 UTF-8 解码即可（不再依赖 PYTHONIOENCODING 环境变量）
    raw = io.BytesIO()
    stream = io.TextIOWrapper(raw, encoding="gbk", errors="strict")
    make_console_safe(stream)
    stream.write("状态：✅\n")
    stream.flush()
    assert raw.getvalue().decode("utf-8").splitlines() == ["状态：✅"]


@regression
def test_config_validation_reports_field_paths():
    """非法的模型、训练和硬件字段应在启动前一次性报告。"""
    from core.config import load_config, validate_config

    config = copy.deepcopy(load_config())
    config.model.hidden_size = 65
    config.model.num_heads = 4
    config.model.num_kv_heads = 3
    config.pretrain.seq_len = 0
    config.hardware.target_effective_batch_size = 0
    config.hardware.warn_threshold = 1.5
    config.dataset_size = "unknown"
    try:
        validate_config(config)
    except ValueError as exc:
        message = str(exc)
    else:
        raise AssertionError("非法配置未被拒绝")

    for field in (
        "model.hidden_size",
        "model.num_heads",
        "training.pretrain.seq_len",
        "hardware.target_effective_batch_size",
        "hardware.memory_safety.warn_threshold",
        "training.dataset_size",
    ):
        assert field in message, field


@regression
def test_runtime_plan_uses_configured_warning_threshold():
    """显存警告阈值必须从用户配置进入运行计划。"""
    from core.config import load_config
    from llm_lab.training.engine import build_stage_plan

    config = copy.deepcopy(load_config())
    config.hardware.auto_tune = False
    config.hardware.warn_threshold = 0.73
    config.pretrain.micro_batch_size = 1
    plan, _ = build_stage_plan(
        config, "pretrain", config.pretrain, config.model, model=None, verbose=False
    )
    assert plan.warn_threshold == 0.73


@regression
def test_quickstart_masks_padding_labels():
    """Quickstart 不得把 padding 当作训练目标。"""
    from quickstart import build_training_example

    input_ids, labels = build_training_example([7, 8], seq_len=5, pad_id=0)
    assert input_ids == [7, 8, 0, 0, 0]
    assert labels == [7, 8, -100, -100, -100]


@regression
def test_prepare_offline_missing_data_has_actionable_error():
    """离线预处理不得尝试网络，缺失文件时应说明放置位置。"""
    import llm_lab.data.prepare as prepare

    with tempfile.TemporaryDirectory() as tmpdir:
        original = prepare.RAW_DIR
        prepare.RAW_DIR = Path(tmpdir)
        try:
            try:
                prepare.download_dataset("pretrain", offline=True)
            except FileNotFoundError as exc:
                assert str(Path(tmpdir)) in str(exc) and "离线" in str(exc)
            else:
                raise AssertionError("离线缺少数据时必须失败")
        finally:
            prepare.RAW_DIR = original


@regression
def test_generate_respects_full_context_boundary():
    """已占满上下文的 prompt 应原样返回，不得越过 RoPE 上限。"""
    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM, generate

    config = LLMConfig(
        hidden_size=32,
        num_layers=1,
        num_heads=4,
        num_kv_heads=2,
        vocab_size=32,
        max_seq_len=4,
    )
    model = LLMForCausalLM(config)
    prompt = torch.tensor([[1, 2, 3, 4]])
    output = generate(model, prompt, max_new_tokens=3, eos_token_id=31)
    assert torch.equal(output, prompt)


@regression
def test_zero_temperature_is_greedy():
    """temperature=0 必须是确定性贪心，而不是近零温度的随机采样。"""
    from llm_lab.model.architecture import _sample_next_token

    logits = torch.tensor([[0.1, 2.0, 1.9]])
    for _ in range(5):
        assert _sample_next_token(logits, 0.0, 0.1).item() == 1


@regression
def test_generate_tracks_eos_per_batch_item():
    """批量生成应分别跟踪完成状态，不能对多元素 Tensor 调用 item。"""
    from llm_lab.model.architecture import LLMConfig, LLMForCausalLM, generate

    torch.manual_seed(0)
    config = LLMConfig(
        hidden_size=32,
        num_layers=1,
        num_heads=4,
        num_kv_heads=2,
        vocab_size=32,
        max_seq_len=8,
    )
    model = LLMForCausalLM(config)
    prompt = torch.tensor([[1, 2], [3, 4]])
    output = generate(model, prompt, max_new_tokens=2, eos_token_id=31)
    assert output.shape == (2, 4)


@regression
def test_partial_accumulation_group_uses_actual_size():
    """最后不足完整累积步数的一组必须按实际 micro step 数归一化。"""
    from llm_lab.training.engine import accumulation_group_size

    sizes = [accumulation_group_size(i, total=5, configured=4) for i in range(5)]
    assert sizes == [4, 4, 4, 4, 1]

    # 参数 w=0，尾组只有目标 3：正确平均梯度为 -6；若仍除以 4 则为 -1.5。
    w = torch.tensor(0.0, requires_grad=True)
    loss = (w - 3.0).pow(2) / accumulation_group_size(4, total=5, configured=4)
    loss.backward()
    assert w.grad.item() == -6.0


@regression
def test_oom_retry_is_bounded_and_calls_rollback():
    """OOM 重试必须有限，每次重试前必须执行回滚。"""
    from llm_lab.training.engine import run_with_oom_retries

    attempts = []
    rollbacks = []

    def eventually_succeeds():
        attempts.append(len(attempts) + 1)
        if len(attempts) < 3:
            raise torch.cuda.OutOfMemoryError("simulated")
        return "ok"

    result = run_with_oom_retries(
        eventually_succeeds,
        on_retry=lambda retry: rollbacks.append(retry),
        max_retries=3,
    )
    assert result == "ok"
    assert attempts == [1, 2, 3]
    assert rollbacks == [1, 2]

    failed_attempts = []

    def always_fails():
        failed_attempts.append(1)
        raise torch.cuda.OutOfMemoryError("simulated")

    try:
        run_with_oom_retries(always_fails, on_retry=lambda retry: None, max_retries=2)
    except torch.cuda.OutOfMemoryError:
        pass
    else:
        raise AssertionError("重试耗尽后没有抛出 OOM")
    assert len(failed_attempts) == 3


@regression
def test_latest_checkpoint_uses_numeric_epoch_order():
    """epoch10 必须比 epoch9 新，不能按文件名字典序选择。"""
    import llm_lab.training.engine as trainer

    with tempfile.TemporaryDirectory() as tmpdir:
        original = trainer.CKPT_DIR
        trainer.CKPT_DIR = Path(tmpdir)
        try:
            for epoch in (2, 9, 10):
                (Path(tmpdir) / f"demo_epoch{epoch}.pth").touch()
            (Path(tmpdir) / "demo_epoch_bad.pth").touch()
            assert trainer.find_latest_checkpoint("demo").name == "demo_epoch10.pth"
        finally:
            trainer.CKPT_DIR = original


def main():
    failures = []
    for test in TESTS:
        try:
            test()
            print(f"[PASS] {test.__name__}")
        except Exception as exc:
            failures.append((test.__name__, exc))
            print(f"[FAIL] {test.__name__}: {exc}")
    if failures:
        raise AssertionError(failures)
    print(f"[PASS] {len(TESTS)} regression tests")


if __name__ == "__main__":
    main()
