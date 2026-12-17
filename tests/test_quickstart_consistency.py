"""quickstart 与教程第 1 章必须讲同一套流程。

`quickstart.py` 是读者的第一入口，教程 ch1 逐步讲解的正是它的四步。
两边一旦漂移（步骤名改了、模型定义换了），读者照着教程跑就对不上。
"""

from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
QUICKSTART = ROOT / "quickstart.py"
CHAPTER = ROOT / "docs" / "v1" / "content" / "ch1.md"

# 步骤号 → (脚本里出现的关键词, 教程里出现的关键词)
STEPS: dict[int, tuple[str, str]] = {
    1: ("检测硬件", "检测硬件"),
    2: ("创建模型", "创建模型"),
    3: ("训练", "训练"),
    4: ("生成", "生成"),
}

STEP_MARKER_RE = re.compile(r"\[(\d)/4\]")


def quickstart_source() -> str:
    return QUICKSTART.read_text(encoding="utf-8")


def test_quickstart_uses_production_model_and_engine():
    """模型与生成引擎必须来自 llm_lab，不在脚本里重写一遍。"""
    source = quickstart_source()
    assert "from llm_lab.model.architecture import" in source, (
        "quickstart 必须复用 llm_lab.model.architecture 的模型定义"
    )
    assert "from llm_lab.inference import" in source, (
        "quickstart 必须复用 llm_lab.inference 的生成引擎"
    )
    assert "class LLMForCausalLM" not in source, "quickstart 里不应重新实现模型"


def test_quickstart_step_markers_match_the_tutorial():
    """脚本的 4 个步骤标记与教程讲的 4 步必须一一对应。"""
    source = quickstart_source()
    markers = sorted({int(m.group(1)) for m in STEP_MARKER_RE.finditer(source)})
    assert markers == [1, 2, 3, 4], f"quickstart 的步骤标记不完整: {markers}"

    chapter = CHAPTER.read_text(encoding="utf-8")
    for step, (script_keyword, chapter_keyword) in STEPS.items():
        assert script_keyword in source, f"quickstart 缺少第 {step} 步的关键词「{script_keyword}」"
        assert chapter_keyword in chapter, (
            f"教程 ch1 没有讲到第 {step} 步（关键词「{chapter_keyword}」）"
        )


def test_quickstart_documents_its_own_training_loop():
    """脚本里那几行训练循环是刻意的教学演示，必须写明与生产引擎的关系。"""
    source = quickstart_source()
    assert "llm_lab/training/engine.py" in source, (
        "quickstart 应说明生产训练引擎的位置，避免读者以为这是唯一的训练入口"
    )


def test_quickstart_fixes_the_random_seed():
    """quickstart 必须固定随机源。

    教程 ch1 直接引用了它跑出来的 loss 数字（"200 步实测约 0.2"），
    不固定种子的话每次数字都不同，读者会怀疑自己装错了环境。
    """
    source = quickstart_source()
    assert "SEED = 42" in source, "quickstart 应定义固定的 SEED"
    assert "torch.manual_seed(SEED)" in source, "建模型前必须播种，否则权重初始化不可复现"
    assert "seed=SEED" in source, "生成采样也要用同一个种子"
    assert "seed=42" in CHAPTER.read_text(encoding="utf-8"), (
        "教程 ch1 引用的 quickstart 数字应写明依赖固定种子"
    )
