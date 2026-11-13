"""
core：MiniLLM-Lab 的基础层（被所有其它层依赖）

这里放**最底层、唯一**的实现，任何其它层都不该在这里反向依赖：

- ``config_schema.py``  类型化配置与约束（``ModelConfig`` 等的唯一定义处）
- ``config_loader.py``  配置文件加载
- ``config.py``        配置读取 + 显存预算估算（教学向，注释详尽）
- ``hardware.py``      硬件探测、精度选择、OOM 自适应（训练内核依赖它）
- ``output.py``        控制台输出兼容工具

包内依赖方向是单向的::

    core  <-  llm_lab  <-  pipeline

``llm_lab`` 是工程实现（统一 CLI + 训练控制台 + 可恢复训练），
``pipeline`` 只剩数据准备、训练入口与推理服务这类脚本层。
"""
