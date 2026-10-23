"""
pipeline 训练流程模块（教学参考实现）

本模块提供数据预处理、模型架构、三阶段训练（pretrain/SFT/DPO）
与推理服务的教学参考实现，每个文件都有详细中文注释。

工程级实现位于 llm_lab/ 包：
- llm_lab/training/   可恢复训练状态机 + 版本化 checkpoint
- llm_lab/inference/  统一生成引擎（含 KV cache 流式生成）
- llm_lab/evaluation/ 评估器与可重复基准
- llm_lab/console/    本地训练控制台（Web UI）

两者共享 pipeline.model.architecture 中的模型定义与生成函数。
"""
