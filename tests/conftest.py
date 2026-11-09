"""pytest 全局环境设置。

**必须在任何测试模块 import torch 之前生效**，否则 PyTorch 已经按默认线程数
初始化 BLAS，改环境变量就不起作用了。

为什么要固定成单线程：

- lab 的可复现性契约依赖"同样的输入得到同样的输出"。多线程 BLAS 会让浮点
  累加顺序随线程调度变化，同一个 lab 在 24 线程和 1 线程下可能打印出不同的
  末位数字——并行跑测试时（``pytest -n``）worker 抢核会让这种漂移真实发生；
- 实测固定单线程后，全量测试不升反降（280.9s → 269.6s）：这些用例的瓶颈是
  ``import torch`` 的加载开销，不是矩阵计算，多线程纯属徒增开销；
- 固定之后，串行与并行跑出来的数值完全一致，CI 与本地不会出现"同一份代码
  两种结果"。

用 ``setdefault`` 是为了保留显式覆盖的能力（例如想验证多线程下的行为时，
可以 ``OMP_NUM_THREADS=8 pytest``）。
"""

from __future__ import annotations

import os

os.environ.setdefault("OMP_NUM_THREADS", "1")
os.environ.setdefault("MKL_NUM_THREADS", "1")
os.environ.setdefault("OPENBLAS_NUM_THREADS", "1")
os.environ.setdefault("NUMEXPR_NUM_THREADS", "1")
