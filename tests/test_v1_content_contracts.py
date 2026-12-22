"""Regression contracts for V1 prose and teaching-lab alignment."""

from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CONTENT = ROOT / "docs" / "v1" / "content"


def source(name: str) -> str:
    return (CONTENT / name).read_text(encoding="utf-8")


def prose_before(source_text: str, marker: str) -> str:
    return source_text.split(marker, 1)[0]


def test_intro_defines_gradient_as_uphill_and_negative_gradient_as_descent():
    text = source("ch0.md")
    assert "Gradient 指向最陡上坡方向" in text
    assert "负 Gradient 才是下坡" in text


def test_softmax_chapter_teaches_stability_and_temperature_before_review_sections():
    text = prose_before(source("ch5.md"), "## 常见错误")
    assert "减去最大值" in text
    assert "softmax(z/T)" in text
    assert "T < 1" in text
    assert "T > 1" in text


def test_ch10_describes_the_shipped_regression_lab_not_a_classifier():
    text = source("ch10.md")
    assert "单层线性回归" in text
    assert "留出测试点" in text
    assert "准确率提升" not in text
    assert "两层神经网络" not in text
    assert "train/val 曲线判断欠拟合、过拟合和正常收敛" not in text


def test_transformer_chapter_uses_correct_preln_order_and_teaching_figure_label():
    text = source("ch15.md")
    assert "LayerNorm → Attention → 残差 → LayerNorm → FFN → 残差" in text
    assert "原始论文采用 Encoder-Decoder；BERT 是仅 Encoder，T5 是 Encoder-Decoder" in text
    assert "下面第一张图画的是生产版前向流程" not in text
    assert "教学版前向流程" in text


def test_pretraining_underflow_advice_uses_loss_scaling_not_gradient_clipping():
    text = source("ch18.md")
    match = re.search(r"\*\*最后看数值精度\*\*：(.*)", text)
    assert match
    sentence = match.group(1)
    assert "loss scaling" in sentence or "GradScaler" in sentence
    assert "下溢" in sentence
    assert "梯度裁剪" not in sentence


def test_inference_api_example_accepts_messages_and_returns_usage_metadata():
    text = source("ch21.md")
    api_example = text.split("### 代码精读：推理 API 怎么写", 1)[1].split(
        "### 代码精读：命令行生成", 1
    )[0]
    assert 'request["messages"]' in api_example
    assert "apply_chat_template" in api_example or "chat_template" in api_example
    assert '"finish_reason"' in api_example
    assert '"usage"' in api_example
    assert 'request["prompt"]' not in api_example


def test_basic_matrix_example_matches_the_embedded_matrix_transform_chart():
    text = source("basics.md")
    basic3 = text.split('id="basic3"', 1)[1].split('id="basic4"', 1)[0]
    assert "[[2,0],[0,3]]" in basic3
    assert "(0,0)(2,0)(2,3)(0,3)" in basic3
    assert "2×3 的矩形" in basic3


def test_basic_entropy_uses_nats_consistently_with_exp_perplexity():
    text = source("basics.md")
    basic5 = text.split('id="basic5"', 1)[1].split('id="basic6"', 1)[0]
    assert "nats" in basic5
    assert "0.802" in basic5
    assert "1.099" in basic5
    assert "1.157 bit" not in basic5
    assert "Perplexity = exp(Cross-Entropy)" in basic5


def test_ch7_has_three_objectives_and_covers_activation_families():
    text = source("ch7.md")
    frontmatter = text.split("---", 2)[1]
    objectives_block = frontmatter.split("objectives:", 1)[1]
    for marker in ("objective_exercises:", "labs:", "commands:"):
        objectives_block = objectives_block.split(marker, 1)[0]
    objectives = re.findall(r"(?m)^- ", objectives_block)
    assert len(objectives) == 3
    assert "SwiGLU" in frontmatter
    assert "GELU" in frontmatter and "SiLU" in frontmatter


def test_mae_definition_distinguishes_single_absolute_error_from_batch_mean():
    text = source("ch8.md")
    assert "单个样本的绝对误差" in text
    assert "对多个样本取平均才是 MAE" in text
    assert "Subgradient" in text


def test_ch9_has_one_explanation_of_reverse_propagation_and_correct_w1_gradient():
    text = source("ch9.md")
    assert text.count("### 为什么叫") == 1
    assert text.count("### PyTorch") == 1
    assert "∂L/∂h ⊙ σ'(z1)" in text
    assert "optimizer.step() 才更新" in text
    assert "显存" in text


def test_ch1_avoids_stale_line_numbers_and_nonexistent_second_run_cache_claim():
    text = source("ch1.md")
    assert "第 58-64 行" not in text
    assert "整个脚本只有 170 行" not in text
    assert "第二次运行快在哪里（缓存、已有数据或跳过准备）" not in text
    assert "quickstart 固定使用 tiny" in text


def test_chapter_navigation_points_to_the_actual_next_topics():
    ch3 = source("ch3.md")
    ch4 = source("ch4.md")
    ch8 = source("ch8.md")
    assert "第 8 章" in ch3
    assert "第 10 章" in ch4
    assert "第 6 章" in ch8


def test_ch0_documents_linux_setup_entry():
    text = source("ch0.md")
    assert "./setup-linux.sh --with-data" in text
    assert "./setup-macos.sh --with-data" in text
    assert "chmod +x setup-linux.sh setup-macos.sh" in text


def test_ch3_uses_nn_linear_weight_shape_convention():
    text = source("ch3.md")
    assert "(out, in)" in text
    assert "x @ W.T + b" in text
    assert "仿射变换" in text


def test_ch1_quickstart_fixed_tiny_and_formal_config_entry():
    text = source("ch1.md")
    assert "quickstart 固定使用 tiny" in text
    assert "model.size_preset" in text
    assert "MiniLLM-Lab train pretrain" in text
