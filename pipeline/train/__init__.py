"""训练入口脚本：pretrain / SFT / DPO。

这三个模块只做"参数解析 + 调用工程实现"，训练内核在
``llm_lab/training/engine.py``，阶段编排在 ``llm_lab/training/runner.py``。
"""
