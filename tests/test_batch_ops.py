"""训练/评估共用的 batch 搬运与裁剪逻辑。"""

from __future__ import annotations

import sys
from pathlib import Path

import torch

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))


def test_crop_to_content_trims_trailing_padding_only():
    from llm_lab.data.batching import crop_to_content

    labels = torch.tensor(
        [
            [-100, 2, 3, -100, -100],  # 有效内容到第 1 列
            [4, 5, 6, 7, -100],  # 有效内容到第 3 列
        ]
    )
    inputs = torch.arange(10).reshape(2, 5) % 37
    index = torch.tensor([0, 1])  # DPO 的样本索引(dim-1)不能被切

    cropped = crop_to_content((inputs, labels, labels, labels, index))

    assert cropped[0].shape == (2, 4)
    assert torch.equal(cropped[1], labels[:, :4])
    assert torch.equal(cropped[4], index)


def test_crop_to_content_keeps_packed_batch_unchanged():
    from llm_lab.data.batching import crop_to_content

    batch = (
        torch.arange(10).reshape(2, 5),
        torch.arange(1, 11).reshape(2, 5),  # 没有 -100：整段都是有效内容
    )

    assert crop_to_content(batch) is batch


def test_move_batch_to_device_preserves_structure():
    from llm_lab.data.batching import move_batch_to_device

    batch = (
        torch.zeros(2, 3),
        [torch.ones(2)],
        {"index": torch.tensor([1])},
        "meta",
    )

    # 用 meta 设备验证"真的搬了"，不依赖本机是否有 CUDA
    moved = move_batch_to_device(batch, torch.device("meta"))

    assert moved[0].device.type == "meta"
    assert isinstance(moved[1], list) and moved[1][0].device.type == "meta"
    assert moved[2]["index"].device.type == "meta"
    assert moved[3] == "meta"
