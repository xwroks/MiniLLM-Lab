"""40 个 lab 的数值契约：确保实验结论在数值上真的成立。

`tests/test_lab_reproducibility.py` 只保证"两次运行一致"，
本文件进一步保证"打印出来的数字符合数学预期"（例如 softmax 概率和为 1、
sigmoid 在饱和区梯度趋近 0、LayerNorm 后 std 归一到 1）。

契约用正则匹配实验室输出里的关键行；改动实验导致结论不再成立时会直接失败。
lab 的输出由 `tests/lab_runner.py` 缓存，与可复现性测试共用同一份结果。
"""

from __future__ import annotations

import re

import pytest
from lab_runner import LABS, run_lab

# 每个 lab → [(正则, 这条断言在验证什么)]
CONTRACTS: dict[str, list[tuple[str, str]]] = {
    "01_vector.py": [
        (r"猫和老虎最像\(0\.99", "语义相近的向量余弦相似度接近 1"),
        (r"欧氏距离", "同时演示了欧氏距离"),
    ],
    "02_matrix.py": [
        (r"W \(4×3=12\) \+ b \(3\) = 15", "线性层参数量 = 权重 + 偏置"),
    ],
    "03_gradient.py": [
        (r"dy/dx = 2x = 6\.0", "y=x² 在 x=3 处梯度为 6"),
    ],
    "04_probability.py": [
        (r"= 0\.6110", "交叉熵 = -log(正确类概率)"),
    ],
    "05_neuron.py": [
        (r"z = 0\.5×0\.8 \+ 0\.3×-0\.5 \+ 0\.1 = 0\.350", "加权求和与手算一致"),
        (r"和手算一致", "PyTorch 结果与手算一致"),
    ],
    "06_activation.py": [
        (r"梯度 = 0\.000045", "Sigmoid 饱和区梯度接近 0"),
    ],
    "07_loss_function.py": [
        (r"= 0\.1800", "MSE 手算结果正确"),
    ],
    "08_backprop.py": [
        (r"W1 梯度形状: torch\.Size\(\[3, 4\]\)", "梯度形状与参数形状一致"),
        (r"W2 梯度形状: torch\.Size\(\[4, 1\]\)", "输出层梯度形状正确"),
    ],
    "09_neural_network.py": [
        (r"weight = (?:1\.9\d|2\.0\d)", "训练后 weight 逼近目标 2.0"),
        (r"bias = (?:0\.9\d|1\.0\d)", "训练后 bias 逼近目标 1.0"),
    ],
    "10_ngram.py": [
        (r"喜欢: 3次", "高频词的 bigram 计数正确"),
    ],
    "11_word_embedding.py": [
        (r"向量变化了 \d", "一步训练确实改变了词向量"),
    ],
    "12_rnn_lstm.py": [
        (r"输出形状: torch\.Size\(\[1, 5, 8\]\)", "RNN 每个时间步都有输出"),
        (r"0\.9\^10 = 0\.35", "梯度按 0.9 连乘衰减"),
    ],
    "13_attention.py": [
        (r"注意力权重矩阵 shape: torch\.Size\(\[7, 7\]\)", "注意力矩阵是 序列×序列"),
    ],
    "14_transformer.py": [
        (r"位置编码形状: torch\.Size\(\[6, 32\]\)", "位置编码形状 = 序列长度×维度"),
    ],
    "15_tokenizer.py": [
        (r"词表大小: 6400", "tokenizer 词表与模型配置一致"),
    ],
    "16_encoder_decoder.py": [
        (r"位置5: ●●●●●●", "编码器全可见 / 解码器因果掩码"),
    ],
    "17_ffnn_lm.py": [
        (r"Epoch 100: loss = 0\.00", "FFNN LM 的 loss 能降到很低"),
    ],
    "18_softmax.py": [
        (r"概率总和 = 1\.000000", "softmax 输出概率和为 1"),
    ],
    "19_multihead_attention.py": [
        (r"拆分后的 Q/K/V 形状: \(2, 4, 4\)", "多头拆分后维度正确"),
        (r"拼接后: \(4, 8\)", "多头拼接回 hidden 维度"),
    ],
    "20_residual_layernorm.py": [
        (r"LayerNorm\s*后\s*std=1\.00\d", "LayerNorm 把尺度归一到 1"),
    ],
    "21_sparse_attention.py": [
        (r"99\.2%", "窗口稀疏注意力显著降低计算量"),
    ],
    "22_optimizers.py": [
        (r"Adam \(lr=0\.15\).*loss=0\.0000", "Adam 在病态目标上收敛得更快"),
    ],
    "31_requirements.py": [
        (r"需求卡四个格子齐全且验收可判定", "四格齐全"),
        (r"形容词式验收标准会被判定为不可验收", "形容词被打回"),
    ],
    "32_architecture.py": [
        (r"干净树没有任何反向依赖", "干净树 0 违规"),
        (r"反向 import 被抓到 1 条", "反向依赖被检出"),
    ],
    "33_minimal_runnable.py": [
        (r"正常训练返回 0", "正常路径退出码 0"),
        (r"配置非法返回 1", "业务失败退出码 1"),
        (r"参数错误返回 2", "参数错误退出码 2"),
    ],
    "34_data_pipeline.py": [
        (r"按内容去重去掉 2 条重复", "去重正确"),
        (r"int32 落盘大小 = 4 字节 × token 数", "落盘大小正确"),
        (r"分桶把 padding 浪费至少减半", "分桶生效"),
    ],
    "35_training_core.py": [
        (r"梯度累积与整批等价", "累积等价"),
        (r"第一次更新学习率不为 0", "首步 lr 非零"),
        (r"200 步后 loss 至少减半", "训练收敛"),
    ],
    "36_recovery.py": [
        (r"续训与连续训练逐步一致", "恢复等价"),
        (r"少存优化器/调度器/RNG 会分叉", "反例成立"),
        (r"指纹不一致时拒绝加载", "指纹守卫"),
    ],
    "37_evaluation.py": [
        (r"100/10 token 的加权结果为 1.18", "token 加权正确"),
        (r"超大 loss 被截断而不是溢出", "perplexity 截断"),
    ],
    "38_serving.py": [
        (r"健康检查返回 200", "健康检查"),
        (r"越界参数返回 422", "参数校验"),
        (r"槽位占满时快速失败", "并发准入"),
    ],
    "39_control_plane.py": [
        (r"幂等键去重，重复提交不新建任务", "幂等键"),
        (r"非法状态转移被拒绝", "状态机"),
        (r"心跳过期标记 interrupted", "对账"),
    ],
    "40_release.py": [
        (r"三条测试全部通过，门禁放行", "门禁放行"),
        (r"与约定冲突的测试被门禁拦截", "门禁拦截"),
        (r"补丁位递增正确", "版本递增"),
    ],
}

# 已有输出断言的 8 个实战 lab（23–30）由 test_lab_outputs.py 覆盖
COVERED_ELSEWHERE = [
    "23_evaluation.py",
    "24_lora.py",
    "25_rag.py",
    "26_tool_agent.py",
    "27_guardrails.py",
    "28_quantization.py",
    "29_long_context.py",
    "30_capstone.py",
]


def test_every_lab_has_a_numeric_contract():
    """所有 40 个 lab 都必须被某种数值断言覆盖，不能有"只跑不验"的实验。"""
    covered = set(CONTRACTS) | set(COVERED_ELSEWHERE)
    actual = {
        path.name for path in LABS.glob("*.py") if path.name not in {"__init__.py", "_common.py"}
    }
    assert actual == covered, (
        f"以下 lab 缺少数值断言: {sorted(actual - covered)}；"
        f"断言指向了不存在的 lab: {sorted(covered - actual)}"
    )


def test_self_check_helper_is_actually_used():
    """`labs/_common.check` 不能是死代码：必须有足够多的 lab 做自校验。

    check() 会在断言不成立时以非零码退出——这是把「你应该看到」从人工目测
    变成机器可验证的唯一手段。门槛设为当前实际覆盖数，只允许增加不允许减少。
    """
    users = []
    for path in sorted(LABS.glob("*.py")):
        if path.name in {"__init__.py", "_common.py"}:
            continue
        text = path.read_text(encoding="utf-8")
        if re.search(r"(?<![\w.])check\(", text):
            users.append(path.name)
    assert users, "没有 lab 使用 check()，它成了死代码"
    assert len(users) >= 25, f"只有 {len(users)} 个 lab 做了自校验，不得少于 25 个: {users}"


@pytest.mark.parametrize("name", sorted(CONTRACTS), ids=lambda name: name)
def test_lab_numeric_contract(name: str):
    (output,) = run_lab(LABS / name)
    for pattern, description in CONTRACTS[name]:
        assert re.search(pattern, output), (
            f"{name} 不满足数值契约「{description}」（模式 {pattern} 未匹配）"
        )
