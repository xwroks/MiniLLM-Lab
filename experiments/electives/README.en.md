# Elective Simulation Labs (CPU toys)

> 🌐 Language / 语言: [简体中文](README.md) · **English**

> **Training corpus downloads**: ModelScope [https://www.modelscope.cn/datasets/pengtao188/minillm-lab](https://www.modelscope.cn/datasets/pengtao188/minillm-lab) · Hugging Face [https://huggingface.co/datasets/pengtao188/minillm-lab](https://huggingface.co/datasets/pengtao188/minillm-lab)

These three scripts are for teaching demonstrations only; they are not production
features of MiniLLM-Lab:

- `06_distributed_toy.py`: simulates gradient averaging across two workers and
  demonstrates parameter-sharding arithmetic; it does not start `torch.distributed`.
- `07_multimodal_toy.py`: trains a projection layer on synthetic "image features"
  and text vectors to demonstrate cross-modal alignment; it loads no real images
  or vision encoders.
- `08_reasoning_toy.py`: demonstrates test-time compute / pass@k with synthetic
  arithmetic problems and a verifier; it loads no LLM.

All run on CPU by default with fixed random seeds, zero external data and zero external
dependencies (only `torch` or the standard library).
Outputs and docs are labeled `synthetic / simulation` and must not be read as real
distributed, multimodal or reasoning-model capability.
