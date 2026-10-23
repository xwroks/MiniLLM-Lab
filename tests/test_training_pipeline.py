"""统一三阶段装配测试。"""

from __future__ import annotations

import sys
from pathlib import Path


ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def test_runner_creates_each_stage_strategy():
    from llm_lab.training.runner import create_stage_strategy
    from llm_lab.training import DPOStrategy, PretrainStrategy, SFTStrategy

    assert isinstance(create_stage_strategy("pretrain"), PretrainStrategy)
    assert isinstance(create_stage_strategy("sft"), SFTStrategy)
    dpo = create_stage_strategy("dpo", beta=0.25)
    assert isinstance(dpo, DPOStrategy)
    assert dpo.beta == 0.25


def test_runner_rejects_unknown_stage():
    from llm_lab.training.runner import create_stage_strategy

    try:
        create_stage_strategy("unknown")
    except ValueError as exc:
        assert "unknown" in str(exc)
    else:
        raise AssertionError("未知阶段未被拒绝")


def main():
    tests = [test_runner_creates_each_stage_strategy, test_runner_rejects_unknown_stage]
    for test in tests:
        test()
        print(f"[PASS] {test.__name__}")
    print(f"[PASS] {len(tests)} training pipeline tests")


if __name__ == "__main__":
    main()
