"""core 与 llm_lab 的边界必须清晰且可验证。

两者都是公开入口，容易让人以为有两套实现：

- ``core.config.load_config``      —— 教学向入口（带默认值与显存预算打印）
- ``llm_lab.config.load_experiment_config`` —— 工程向入口（类型化配置）

它们最终必须解析出**同一份配置**，否则两套入口会悄悄漂移。
"""

from __future__ import annotations

from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CORE_INIT = ROOT / "core" / "__init__.py"
LLM_INIT = ROOT / "llm_lab" / "__init__.py"


def test_core_and_llm_lab_documents_the_layering():
    core_text = CORE_INIT.read_text(encoding="utf-8")
    llm_text = LLM_INIT.read_text(encoding="utf-8")
    assert "core" in core_text and "llm_lab" in core_text, "core/__init__.py 应说明分层关系"
    assert "core" in llm_text and "llm_lab" in llm_text, "llm_lab/__init__.py 应说明分层关系"
    for text in (core_text, llm_text):
        assert "←" in text or "<-" in text, "分层说明里应画出依赖方向"


def test_two_config_entrypoints_agree():
    """两个入口解析出的配置必须一致。"""
    from core.config import load_config
    from llm_lab.config import load_experiment_config

    teaching = load_config(ROOT / "user_config.yaml")
    engineering = load_experiment_config(ROOT / "user_config.yaml")
    assert teaching == engineering, "core.config 与 llm_lab.config 解析结果不一致"


def test_config_types_have_single_definition():
    """配置类型只能在 core/config_schema.py 定义一次，其它地方只能再导出。"""
    from core import config_schema

    # (模块, 导出名, 规范名)
    exports = [
        ("core.config", "ModelConfig", "ModelConfig"),
        ("core.config", "FullConfig", "ExperimentConfig"),
        ("llm_lab.config", "ModelConfig", "ModelConfig"),
        ("llm_lab.config", "ExperimentConfig", "ExperimentConfig"),
        ("llm_lab.config", "StageConfig", "StageConfig"),
        ("llm_lab.config", "HardwareConfig", "HardwareConfig"),
        ("llm_lab.config", "DataConfig", "DataConfig"),
    ]
    for module_name, exported, canonical in exports:
        assert hasattr(config_schema, canonical), f"core.config_schema 缺少 {canonical}"
        module = __import__(module_name, fromlist=[exported])
        imported = getattr(module, exported, None)
        assert imported is getattr(config_schema, canonical), (
            f"{module_name}.{exported} 与 core.config_schema.{canonical} 不是同一个类"
        )
