# 选修模拟实验（CPU toy）

> 🌐 语言 / Language: **简体中文** · [English](README.en.md)

> **训练语料下载**：ModelScope [https://www.modelscope.cn/datasets/pengtao188/minillm-lab](https://www.modelscope.cn/datasets/pengtao188/minillm-lab) · Hugging Face [https://huggingface.co/datasets/pengtao188/minillm-lab](https://huggingface.co/datasets/pengtao188/minillm-lab)

这三个脚本只用于教学演示，不是 MiniLLM-Lab 的生产功能：

- `06_distributed_toy.py`：模拟两个 worker 的梯度平均，并演示参数分片算术；不启动 `torch.distributed`。
- `07_multimodal_toy.py`：用合成「图像特征」和文本向量训练一个投影层，演示跨模态对齐；不加载真实图片或视觉编码器。
- `08_reasoning_toy.py`：用合成算术题与 verifier 演示 test-time compute / pass@k；不加载 LLM。

全部默认 CPU、固定随机种子、零外部数据、零外部依赖（只用到 `torch` 或标准库）。
输出和文档都标注 `synthetic / simulation`，不能当作真实分布式、多模态或推理模型能力。
