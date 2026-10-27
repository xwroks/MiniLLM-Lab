"""
pipeline：训练入口脚本层

这一层只负责"把命令行接到工程实现上"，不再放模型定义或训练内核：

- ``train/pretrain.py`` / ``sft.py`` / ``dpo.py``  三阶段训练入口

包内依赖方向是单向的::

    core  <-  llm_lab  <-  pipeline

模型定义在 ``llm_lab/model/architecture.py``，训练内核在
``llm_lab/training/engine.py``，配置类型在 ``core/config_schema.py``，
数据准备与推理服务在 ``llm_lab/data/prepare.py`` 与 ``llm_lab/api/server.py``。
"""
