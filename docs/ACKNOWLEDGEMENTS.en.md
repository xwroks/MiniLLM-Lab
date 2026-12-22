# Open-Source Acknowledgements

> 🌐 Language / 语言: [简体中文](ACKNOWLEDGEMENTS.md) · **English**

MiniLLM-Lab's implementation would not be possible without the many open-source projects it builds on. This document is organized on a "directly used in the code" basis and covers runtime dependencies, front-end dependencies, development/testing/build tools, and embedded components, with a short description and project URL for each project.

> Baseline: current `pyproject.toml`, `uv.lock`, `console/package.json`, `console/package-lock.json`.  
> Note: projects that appear only as transitive dependencies (such as Starlette, Tokenizers, Safetensors, and Hugging Face Hub) are not listed individually; see the lock files for complete versions.

## 1. Deep learning and data processing

| Project | Version | Description | License | Project URL |
|---|---:|---|---|---|
| **PyTorch** | 2.11.0+cu128 | Deep learning framework; training kernel, inference, SDPA/AMP, and CUDA acceleration. | BSD-3-Clause | https://github.com/pytorch/pytorch |
| **Transformers** | 5.17.0 | Hugging Face model and tokenizer utility library; used here to load the local tokenizer via `AutoTokenizer`. | Apache-2.0 | https://github.com/huggingface/transformers |
| **NumPy** | 2.5.3 | Multidimensional arrays and numerical computing; memmap data pipeline, experiments, and tests. | BSD-3-Clause | https://github.com/numpy/numpy |

## 2. Web serving and control plane

| Project | Version | Description | License | Project URL |
|---|---:|---|---|---|
| **FastAPI** | 0.141.1 | Python web/API framework; inference service and control-plane routes. | MIT | https://github.com/fastapi/fastapi |
| **Pydantic** | 2.13.5 | Data validation and settings management; request/response models and config validation. | MIT | https://github.com/pydantic/pydantic |
| **Uvicorn** | 0.53.0 | ASGI server; runs the FastAPI service and console. | BSD-3-Clause | https://github.com/encode/uvicorn |
| **WebSockets** | 17.1 | WebSocket protocol implementation; used when Uvicorn carries the console event stream. | BSD-3-Clause | https://github.com/python-websockets/websockets |

## 3. Configuration, data, and documentation build

| Project | Version | Description | License | Project URL |
|---|---:|---|---|---|
| **PyYAML** | 6.0.3 | YAML parsing; user config, tutorial front matter, and history records. | MIT | https://github.com/yaml/pyyaml |
| **ModelScope** | 1.40.1 | Model/dataset platform SDK; downloads training data on demand. | Apache-2.0 | https://github.com/modelscope/modelscope |
| **tqdm** | 4.70.1 | Terminal progress bars; displays data-preparation progress. | MPL-2.0 / MIT | https://github.com/tqdm/tqdm |
| **markdown-it-py** | 4.2.0 | Markdown parser; renders tutorial source files to HTML. | MIT | https://github.com/executablebooks/markdown-it-py |
| **Pygments** | 2.21.0 | Syntax-highlighting engine; colors code blocks by language. | BSD-2-Clause | https://github.com/pygments/pygments |

## 4. Optional / on-demand dependencies

| Project | Version | Description | License | Project URL |
|---|---:|---|---|---|
| **PyArrow** | 25.0.1 | Python bindings for Apache Arrow; optional path for Parquet data conversion. | Apache-2.0 | https://arrow.apache.org/ |
| **nvidia-ml-py** | 13.610.43 | Python bindings for NVIDIA NVML; console GPU telemetry (enabled after installing the `monitoring` optional dependency). | BSD-3-Clause | https://github.com/NVIDIA/nvidia-ml-py |

## 5. Console front end

| Project | Version | Description | License | Project URL |
|---|---:|---|---|---|
| **React / React DOM** | 19.3.0 | UI component library and DOM renderer; console single-page app. | MIT | https://github.com/facebook/react |
| **React Router** | 7.18.4 | Front-end routing; console page navigation. | MIT | https://github.com/remix-run/react-router |
| **TanStack Query** | 5.103.2 | Server-state management and request caching. | MIT | https://github.com/TanStack/query |
| **Zustand** | 5.0.15 | Lightweight client-state management; theme and other UI state. | MIT | https://github.com/pmndrs/zustand |
| **Apache ECharts** | 6.1.0 | Charting library; training-metric and monitoring-curve visualizations. | Apache-2.0 | https://github.com/apache/echarts |

## 6. Development, testing, and build tools

| Project | Version | Description | License | Project URL |
|---|---:|---|---|---|
| **pytest** | 9.1.1 | Python test framework; unit and integration tests. | MIT | https://github.com/pytest-dev/pytest |
| **Ruff** | 0.17.3 | Python static checks and formatting. | MIT | https://github.com/astral-sh/ruff |
| **uv** | 0.12.10 | Python package and environment manager; install, lock, run, and build. | MIT / Apache-2.0 | https://github.com/astral-sh/uv |
| **setuptools** | 81.0.0 | Python packaging backend; builds wheels. | MIT | https://github.com/pypa/setuptools |
| **Vite** | 8.3.6 | Frontend build tool and dev server. | MIT | https://github.com/vitejs/vite |
| **@vitejs/plugin-react** | 6.1.1 | React plugin for Vite. | MIT | https://github.com/vitejs/vite-plugin-react |
| **TypeScript** | 7.0.2 | JavaScript type system and compiler. | Apache-2.0 | https://github.com/microsoft/TypeScript |
| **Vitest** | 5.1.0 | Front-end unit test framework. | MIT | https://github.com/vitest-dev/vitest |
| **React Testing Library** | 16.3.3 | React component testing utilities. | MIT | https://github.com/testing-library/react-testing-library |
| **jest-dom** | 7.0.1 | DOM assertion extensions for Testing Library. | MIT | https://github.com/testing-library/jest-dom |
| **user-event** | 14.6.7 | User-interaction simulation for Testing Library. | MIT | https://github.com/testing-library/user-event |
| **Playwright** | 1.63.0 | Browser end-to-end tests; the console E2E suite uses MS Edge. | Apache-2.0 | https://github.com/microsoft/playwright |
| **jsdom** | 29.1.1 | DOM implementation in Node.js; Vitest test environment. | MIT | https://github.com/jsdom/jsdom |

## 7. Embedded components

| Project | Version | Description | License | Project URL |
|---|---:|---|---|---|
| **SQLite** | Bundled with Python | Embedded relational database; the console uses the standard-library `sqlite3` to store task and event indexes. | Public Domain | https://sqlite.org/ |

## 8. Not listed

The following projects appear in dependency manifests or documentation but are not open-source projects used directly by the code:

- `accelerate`, `datasets`, `sentencepiece`: declared in `pyproject.toml`, but the current project code does not import them directly; they exist mainly as part of the Hugging Face ecosystem or for historical reservations.
- NVIDIA CUDA, cuDNN, NCCL, etc.: installed with PyTorch as `nvidia-*` / `cuda-*` binary packages; these are NVIDIA proprietary redistributable components rather than open-source projects, so they are not listed above.
- `llama.cpp`, `Ollama`, `bitsandbytes`, GPTQ, AWQ, DeepSpeed, Ray, Hydra, etc.: mentioned only as concepts or tools in tutorials or design docs; they are not part of this project's code or dependencies.
- The project's own code is licensed under the **MIT + NO CLAUDE License 1.0 (MITNC-1.0, SPDX: `LicenseRef-MITNC-1.0`, source-available)**; see `LICENSE` at the repository root; license homepage: [github.com/the-shop/mitnc](https://github.com/the-shop/mitnc).
