# 开源项目鸣谢

> 🌐 语言 / Language: **简体中文** · [English](ACKNOWLEDGEMENTS.en.md)

MiniLLM-Lab 的实现离不开众多开源项目。本文按“代码中直接使用”的口径整理，分为运行时依赖、前端依赖、开发/测试/构建工具与嵌入式组件，并为每个项目附上简要说明和项目地址。

> 统计基准：当前 `pyproject.toml`、`uv.lock`、`console/package.json`、`console/package-lock.json`。  
> 说明：仅作为传递依赖出现的项目（如 Starlette、Tokenizers、Safetensors、Hugging Face Hub 等）不逐一列出，完整版本见锁文件。

## 一、深度学习与数据处理

| 项目 | 版本 | 说明 | 许可证 | 项目地址 |
|---|---:|---|---|---|
| **PyTorch** | 2.11.0+cu128 | 深度学习框架；训练内核、推理、SDPA/AMP 与 CUDA 加速。 | BSD-3-Clause | https://github.com/pytorch/pytorch |
| **Transformers** | 5.17.0 | Hugging Face 模型与分词器工具库；本项目用于 `AutoTokenizer` 加载本地 tokenizer。 | Apache-2.0 | https://github.com/huggingface/transformers |
| **NumPy** | 2.5.3 | 多维数组与数值计算；memmap 数据管线、实验与测试。 | BSD-3-Clause | https://github.com/numpy/numpy |

## 二、Web 服务与控制面

| 项目 | 版本 | 说明 | 许可证 | 项目地址 |
|---|---:|---|---|---|
| **FastAPI** | 0.141.1 | Python Web/API 框架；推理服务与控制面路由。 | MIT | https://github.com/fastapi/fastapi |
| **Pydantic** | 2.13.5 | 数据校验与设置管理；请求/响应模型和配置校验。 | MIT | https://github.com/pydantic/pydantic |
| **Uvicorn** | 0.53.0 | ASGI 服务器；运行 FastAPI 服务与控制台。 | BSD-3-Clause | https://github.com/encode/uvicorn |
| **WebSockets** | 17.1 | WebSocket 协议实现；Uvicorn 承载控制台事件流时使用。 | BSD-3-Clause | https://github.com/python-websockets/websockets |

## 三、配置、数据与文档构建

| 项目 | 版本 | 说明 | 许可证 | 项目地址 |
|---|---:|---|---|---|
| **PyYAML** | 6.0.3 | YAML 解析；用户配置、教程 front matter 与历史记录。 | MIT | https://github.com/yaml/pyyaml |
| **ModelScope** | 1.40.1 | 模型/数据集平台 SDK；按需下载训练数据。 | Apache-2.0 | https://github.com/modelscope/modelscope |
| **tqdm** | 4.70.1 | 终端进度条；数据准备过程展示。 | MPL-2.0 / MIT | https://github.com/tqdm/tqdm |
| **markdown-it-py** | 4.2.0 | Markdown 解析器；把教程源文件渲染为 HTML。 | MIT | https://github.com/executablebooks/markdown-it-py |
| **Pygments** | 2.21.0 | 语法高亮引擎；代码块按语言着色。 | BSD-2-Clause | https://github.com/pygments/pygments |

## 四、可选/按需依赖

| 项目 | 版本 | 说明 | 许可证 | 项目地址 |
|---|---:|---|---|---|
| **PyArrow** | 25.0.1 | Apache Arrow 的 Python 绑定；Parquet 数据转换的可选路径。 | Apache-2.0 | https://arrow.apache.org/ |
| **nvidia-ml-py** | 13.610.43 | NVIDIA NVML 的 Python 绑定；控制台 GPU 遥测（安装 `monitoring` 可选依赖后启用）。 | BSD-3-Clause | https://github.com/NVIDIA/nvidia-ml-py |

## 五、控制台前端

| 项目 | 版本 | 说明 | 许可证 | 项目地址 |
|---|---:|---|---|---|
| **React / React DOM** | 19.3.0 | UI 组件库与 DOM 渲染；控制台单页应用。 | MIT | https://github.com/facebook/react |
| **React Router** | 7.18.4 | 前端路由；控制台页面导航。 | MIT | https://github.com/remix-run/react-router |
| **TanStack Query** | 5.103.2 | 服务端状态管理与请求缓存。 | MIT | https://github.com/TanStack/query |
| **Zustand** | 5.0.15 | 轻量客户端状态管理；主题等 UI 状态。 | MIT | https://github.com/pmndrs/zustand |
| **Apache ECharts** | 6.1.0 | 图表库；训练指标与监控曲线可视化。 | Apache-2.0 | https://github.com/apache/echarts |

## 六、开发、测试与构建工具

| 项目 | 版本 | 说明 | 许可证 | 项目地址 |
|---|---:|---|---|---|
| **pytest** | 9.1.1 | Python 测试框架；单元与集成测试。 | MIT | https://github.com/pytest-dev/pytest |
| **Ruff** | 0.17.3 | Python 静态检查与格式化工具。 | MIT | https://github.com/astral-sh/ruff |
| **uv** | 0.12.10 | Python 包与环境管理器；安装、锁定、运行与构建。 | MIT / Apache-2.0 | https://github.com/astral-sh/uv |
| **setuptools** | 81.0.0 | Python 打包后端；构建 wheel。 | MIT | https://github.com/pypa/setuptools |
| **Vite** | 8.3.6 | 前端构建工具与开发服务器。 | MIT | https://github.com/vitejs/vite |
| **@vitejs/plugin-react** | 6.1.1 | Vite 的 React 插件。 | MIT | https://github.com/vitejs/vite-plugin-react |
| **TypeScript** | 7.0.2 | JavaScript 类型系统与编译器。 | Apache-2.0 | https://github.com/microsoft/TypeScript |
| **Vitest** | 5.1.0 | 前端单元测试框架。 | MIT | https://github.com/vitest-dev/vitest |
| **React Testing Library** | 16.3.3 | React 组件测试工具。 | MIT | https://github.com/testing-library/react-testing-library |
| **jest-dom** | 7.0.1 | Testing Library 的 DOM 断言扩展。 | MIT | https://github.com/testing-library/jest-dom |
| **user-event** | 14.6.7 | Testing Library 的用户交互模拟。 | MIT | https://github.com/testing-library/user-event |
| **Playwright** | 1.63.0 | 浏览器端到端测试；控制台 E2E 使用 MS Edge。 | Apache-2.0 | https://github.com/microsoft/playwright |
| **jsdom** | 29.1.1 | Node.js 中的 DOM 实现；Vitest 测试环境。 | MIT | https://github.com/jsdom/jsdom |

## 七、嵌入式组件

| 项目 | 版本 | 说明 | 许可证 | 项目地址 |
|---|---:|---|---|---|
| **SQLite** | 随 Python 内置 | 嵌入式关系数据库；控制台通过标准库 `sqlite3` 保存任务与事件索引。 | Public Domain | https://sqlite.org/ |

## 八、未列入说明

以下项目出现在依赖清单或文档中，但不属于“代码直接使用”的开源项目：

- `accelerate`、`datasets`、`sentencepiece`：在 `pyproject.toml` 中声明，但当前项目代码没有直接 import；它们更多作为 Hugging Face 生态配套或历史预留存在。
- NVIDIA CUDA、cuDNN、NCCL 等：以 `nvidia-*` / `cuda-*` 二进制包形式随 PyTorch 安装，属于 NVIDIA 专有再分发组件，不是开源项目，因此不列入上表。
- `llama.cpp`、`Ollama`、`bitsandbytes`、GPTQ、AWQ、DeepSpeed、Ray、Hydra 等：仅在教程或设计文档中作为概念/工具被提及，未进入本项目代码或依赖。
- 项目自身代码采用 **MIT + NO CLAUDE License 1.0（MITNC-1.0，SPDX: `LicenseRef-MITNC-1.0`，源码可用）** 许可，详见仓库根目录的 `LICENSE`；协议主页：[github.com/the-shop/mitnc](https://github.com/the-shop/mitnc)。
