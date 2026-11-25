"""多模态 toy：合成图像特征 + 文本向量，训练投影层做跨模态对齐（CPU）。

不加载真实图片，也不训练 ViT/CLIP；它只演示投影层 + 对比损失如何把同类拉近。
"""

from __future__ import annotations

import torch
import torch.nn.functional as F
from torch import nn

torch.manual_seed(7)
torch.set_num_threads(1)

N_CLASSES = 8
DIM = 16
PER_CLASS = 8
STEPS = 400


def make_data() -> tuple[torch.Tensor, torch.Tensor, torch.Tensor]:
    prototypes = F.normalize(torch.randn(N_CLASSES, DIM), dim=1)
    labels = torch.arange(N_CLASSES).repeat_interleave(PER_CLASS)
    image = F.normalize(prototypes[labels] + 0.12 * torch.randn(len(labels), DIM), dim=1)
    text = F.normalize(prototypes[labels] + 0.06 * torch.randn(len(labels), DIM), dim=1)
    return image, text, labels


def retrieval_accuracy(
    projection: nn.Module, image: torch.Tensor, text: torch.Tensor, labels: torch.Tensor
) -> float:
    with torch.no_grad():
        logits = projection(image) @ text.T
    predicted = logits.argmax(dim=1) // PER_CLASS
    return (predicted == labels).float().mean().item()


def main() -> None:
    print("多模态 toy：合成图像特征 + 文本向量（CPU simulation）")
    print("=" * 56)
    image, text, labels = make_data()
    projection = nn.Linear(DIM, DIM, bias=False)
    before = retrieval_accuracy(projection, image, text, labels)
    optimizer = torch.optim.Adam(projection.parameters(), lr=0.15)
    for _ in range(STEPS):
        optimizer.zero_grad()
        image_z = F.normalize(projection(image), dim=1)
        logits = image_z @ text.T * 5.0
        loss = F.cross_entropy(logits, torch.arange(len(image)))
        loss.backward()
        optimizer.step()
    after = retrieval_accuracy(projection, image, text, labels)
    print(f"样本数: {len(image)}，类别: {N_CLASSES}，特征维度: {DIM}")
    print(f"训练前检索准确率: {before:.1%}")
    print(f"训练后检索准确率: {after:.1%}")
    print(f"最后 loss: {loss.item():.4f}")
    print()
    print("结论：投影层把图像特征映射到文本空间，对比损失让同类配对相似度上升。")
    print("边界：这是合成特征，不是真实图像；真实多模态还需要视觉编码器、图文数据和许可。")


if __name__ == "__main__":
    main()
