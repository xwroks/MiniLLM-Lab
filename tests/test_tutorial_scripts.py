from __future__ import annotations

import os
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]


def _gbk_environment() -> dict[str, str]:
    environment = dict(os.environ)
    environment.update(
        {
            "PYTHONIOENCODING": "gbk",
            "PYTHONUNBUFFERED": "1",
            "CUDA_VISIBLE_DEVICES": "-1",
        }
    )
    return environment


@pytest.mark.parametrize(
    "script",
    [
        "labs/01_vector.py",
        "labs/02_matrix.py",
        "labs/03_gradient.py",
        "labs/04_probability.py",
        "labs/05_neuron.py",
        "labs/06_activation.py",
        "labs/07_loss_function.py",
        "labs/08_backprop.py",
        "labs/09_neural_network.py",
        "labs/10_ngram.py",
        "labs/11_word_embedding.py",
        "labs/12_rnn_lstm.py",
        "labs/13_attention.py",
        "labs/14_transformer.py",
        "labs/15_tokenizer.py",
        "labs/16_encoder_decoder.py",
        "labs/17_ffnn_lm.py",
        "labs/18_softmax.py",
        "labs/19_multihead_attention.py",
        "labs/20_residual_layernorm.py",
        "labs/21_sparse_attention.py",
        "labs/22_optimizers.py",
        "labs/23_evaluation.py",
        "labs/24_lora.py",
        "labs/25_rag.py",
        "labs/26_tool_agent.py",
        "labs/27_guardrails.py",
        "labs/28_quantization.py",
        "labs/29_long_context.py",
        "labs/30_capstone.py",
        "labs/31_requirements.py",
        "labs/32_architecture.py",
        "labs/33_minimal_runnable.py",
        "labs/34_data_pipeline.py",
        "labs/35_training_core.py",
        "labs/36_recovery.py",
        "labs/37_evaluation.py",
        "labs/38_serving.py",
        "labs/39_control_plane.py",
        "labs/40_release.py",
    ],
)
def test_tutorial_lab_runs_on_a_gbk_console(script):
    def run_once():
        return subprocess.run(
            [sys.executable, str(ROOT / script)],
            cwd=ROOT,
            capture_output=True,
            text=True,
            encoding="gbk",
            errors="replace",
            env=_gbk_environment(),
            # 与 tests/lab_runner.py 的 120 秒一致：并行跑 40 个 lab 时，
            # 单个 lab 的启动 + PyTorch 导入在负载下可能明显变慢，
            # 超时太紧会把真实回归掩盖成随机失败。
            timeout=120,
        )

    completed = run_once()
    # Windows + PyTorch 偶发进程级 access violation；真实失败会在重试中复现。
    if completed.returncode != 0:
        completed = run_once()

    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert "UnicodeEncodeError" not in completed.stderr


def test_quickstart_reaches_model_loading_on_a_gbk_console():
    # 超时给宽松一点：这个用例验证的是"在 GBK 控制台能走到模型加载"，
    # 不是"跑得多快"。机器繁忙时 torch 导入 + 建模会超过 8 秒，
    # 硬超时会把环境噪声误判成回归。
    process = subprocess.Popen(
        [sys.executable, str(ROOT / "quickstart.py")],
        cwd=ROOT,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        encoding="gbk",
        errors="replace",
        env=_gbk_environment(),
    )
    try:
        stdout, stderr = process.communicate(timeout=60)
    except subprocess.TimeoutExpired:
        process.terminate()
        stdout, stderr = process.communicate(timeout=5)

    assert "[1/4]" in stdout
    assert "UnicodeEncodeError" not in stderr
