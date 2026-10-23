"""
对比实验 01：有 Attention vs 没 Attention

实验目标：
- 直观看到注意力机制对模型效果的影响
- 理解为什么 Transformer 需要注意力

用法：
    uv run python experiments/01_with_vs_without_attention.py

你应该看到：
    - 没有 attention 的模型 loss 更高，收敛更慢
    - 有 attention 的模型 loss 更低，效果更好
"""

import sys
from pathlib import Path

import torch
import torch.nn as nn
import torch.nn.functional as F

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


class SimpleModelWithoutAttention(nn.Module):
    """
    没有注意力的简单模型
    只有 embedding + FFN，没有 attention
    """
    def __init__(self, vocab_size=1000, hidden_size=128, num_layers=2):
        super().__init__()
        self.embed = nn.Embedding(vocab_size, hidden_size)
        # 只有简单的 FFN，没有 attention
        self.layers = nn.ModuleList([
            nn.Sequential(
                nn.Linear(hidden_size, hidden_size * 2),
                nn.ReLU(),
                nn.Linear(hidden_size * 2, hidden_size),
            )
            for _ in range(num_layers)
        ])
        self.norm = nn.LayerNorm(hidden_size)
        self.head = nn.Linear(hidden_size, vocab_size)

    def forward(self, input_ids, labels=None):
        x = self.embed(input_ids)
        for layer in self.layers:
            x = x + layer(x)  # 残差连接
        x = self.norm(x)
        logits = self.head(x)

        loss = None
        if labels is not None:
            loss = F.cross_entropy(
                logits[:, :-1, :].reshape(-1, logits.size(-1)),
                labels[:, 1:].reshape(-1),
                ignore_index=-100,
            )
        return {"logits": logits, "loss": loss}


class SimpleModelWithAttention(nn.Module):
    """
    有注意力的简单模型
    embedding + Attention + FFN
    """
    def __init__(self, vocab_size=1000, hidden_size=128, num_heads=4, num_layers=2):
        super().__init__()
        self.embed = nn.Embedding(vocab_size, hidden_size)
        self.layers = nn.ModuleList([
            nn.ModuleDict({
                "attn_norm": nn.LayerNorm(hidden_size),
                "attn": nn.MultiheadAttention(hidden_size, num_heads, batch_first=True),
                "ffn_norm": nn.LayerNorm(hidden_size),
                "ffn": nn.Sequential(
                    nn.Linear(hidden_size, hidden_size * 2),
                    nn.ReLU(),
                    nn.Linear(hidden_size * 2, hidden_size),
                ),
            })
            for _ in range(num_layers)
        ])
        self.norm = nn.LayerNorm(hidden_size)
        self.head = nn.Linear(hidden_size, vocab_size)

    def forward(self, input_ids, labels=None):
        x = self.embed(input_ids)

        for layer in self.layers:
            # Attention + 残差
            residual = x
            x_norm = layer["attn_norm"](x)
            attn_out, _ = layer["attn"](x_norm, x_norm, x_norm)
            x = residual + attn_out

            # FFN + 残差
            residual = x
            x_norm = layer["ffn_norm"](x)
            ffn_out = layer["ffn"](x_norm)
            x = residual + ffn_out

        x = self.norm(x)
        logits = self.head(x)

        loss = None
        if labels is not None:
            loss = F.cross_entropy(
                logits[:, :-1, :].reshape(-1, logits.size(-1)),
                labels[:, 1:].reshape(-1),
                ignore_index=-100,
            )
        return {"logits": logits, "loss": loss}


def train_model(model, dataloader, epochs=5, lr=1e-3, device="cpu"):
    """训练模型，返回 loss 历史"""
    model = model.to(device)
    optimizer = torch.optim.AdamW(model.parameters(), lr=lr)
    loss_history = []

    model.train()
    for epoch in range(epochs):
        total_loss = 0
        count = 0
        for input_ids, labels in dataloader:
            input_ids = input_ids.to(device)
            labels = labels.to(device)

            outputs = model(input_ids, labels=labels)
            loss = outputs["loss"]

            optimizer.zero_grad()
            loss.backward()
            optimizer.step()

            total_loss += loss.item()
            count += 1

        avg_loss = total_loss / count
        loss_history.append(avg_loss)
        print(f"  Epoch {epoch+1}/{epochs} | Loss: {avg_loss:.4f}")

    return loss_history


def main():
    print("=" * 60)
    print("  对比实验 01：有 Attention vs 没 Attention")
    print("=" * 60)
    print()
    print("这个实验会训练两个模型：")
    print("  - 模型 A：没有注意力（只有 FFN）")
    print("  - 模型 B：有注意力（Transformer）")
    print()
    print("用同样的数据，看它们的 loss 谁更低")
    print()

    # GPU 优先；GPU 不可用时 CPU 兜底并打印醒目警告（见 core/hardware.py）
    from core.hardware import detect_hardware, resolve_device
    device = resolve_device(detect_hardware(), "auto")
    print(f"设备: {device}")
    print()

    # 生成一点点随机数据（教学演示）
    print("[1] 生成测试数据...")
    torch.manual_seed(42)
    num_samples = 200
    seq_len = 32
    vocab_size = 1000

    input_ids = torch.randint(0, vocab_size, (num_samples, seq_len))
    labels = input_ids.clone()

    # 简单的 DataLoader
    dataset = torch.utils.data.TensorDataset(input_ids, labels)
    dataloader = torch.utils.data.DataLoader(dataset, batch_size=16, shuffle=True)

    print(f"  ✅ 生成了 {num_samples} 条随机数据")
    print()

    # 训练模型 A：没有 attention
    print("[2] 训练模型 A：没有注意力...")
    model_a = SimpleModelWithoutAttention(vocab_size=vocab_size)
    loss_a = train_model(model_a, dataloader, epochs=5, device=device)
    print()

    # 训练模型 B：有 attention
    print("[3] 训练模型 B：有注意力...")
    model_b = SimpleModelWithAttention(vocab_size=vocab_size)
    loss_b = train_model(model_b, dataloader, epochs=5, device=device)
    print()

    # 对比结果
    print("=" * 60)
    print("  📊 对比结果")
    print("=" * 60)
    print()
    print(f"  {'Epoch':<10} {'无 Attention':<15} {'有 Attention':<15}")
    print(f"  {'-'*40}")
    for i in range(5):
        print(f"  {i+1:<10} {loss_a[i]:<15.4f} {loss_b[i]:<15.4f}")
    print()

    # 结论
    final_a = loss_a[-1]
    final_b = loss_b[-1]
    improvement = (final_a - final_b) / final_a * 100

    print("=" * 60)
    print("  ✅ 你应该看到：")
    print("=" * 60)
    print()
    print(f"  有 attention 的模型 loss 更低：{final_b:.4f} vs {final_a:.4f}")
    print(f"  提升了约 {improvement:.1f}%")
    print()
    print("  💡 关键理解：")
    print("     - 注意力机制让模型能'关注'相关的词")
    print("     - 没有注意力，模型只能独立处理每个位置")
    print("     - 有注意力，模型能利用上下文信息")
    print()
    print("  👉 下一步：跑 labs/03_attention.py，深入理解注意力怎么计算")
    print()


if __name__ == "__main__":
    main()
