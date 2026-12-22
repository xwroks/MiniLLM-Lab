---
id: "02"
order: 2
title: 架构与分层：先定依赖方向再定目录
subtitle: 先定依赖方向，再定目录
duration: 40
level: 基础
objectives:
- 能为一个训练平台画出三层结构（底层能力 / 应用逻辑 / 入口），并说明依赖只能单向
- 能解释为什么"入口层薄、底层稳定"能显著降低改动成本
- 能用一条测试守住分层，而不是靠代码评审时口头约定
example: examples/step02_layers.py
commands:
- uv run python docs/build/examples/step02_layers.py
---

## 这一步要解决什么

需求定了，接下来是**结构**。新手最容易犯的错是"按文件类型分目录"（`models/`、`utils/`、`config/`），
结果每个功能都要横跨五个目录；或者"按开发顺序分"，最后依赖关系变成一张网。

正确的第一步是定**依赖方向**：谁可以 import 谁，反过来就不行。

## 设计：三层，单向依赖

```text
入口（scripts / CLI）        只解析参数、调用下层，不含业务
        ↓
应用（data / training / inference / console）   业务逻辑
        ↓
底层（config / hardware / output / hashing）    被所有层依赖，不依赖任何上层
```

规则只有一条：**箭头只能往下**。底层不知道"训练"是什么，入口层不实现"训练"。

为什么这条规则重要：

| 如果违反 | 后果 |
|---|---|
| 底层 import 上层（如 `core/config.py` 引用 `training.trainer`） | 循环依赖，任何一方改动都可能拖垮另一方；单测无法独立跑 |
| 入口层写业务（如 CLI 里直接实现训练循环） | 换一个入口（HTTP、脚本）就要复制一遍逻辑 |
| 应用层互相 import（如 `data` 依赖 `console`） | 想单独用数据管线时必须连 console 一起装 |

本仓库就是这么分的，并且用 `tests/test_package_layers.py` 守住：任何人加了一条反向 import，测试立刻失败。

## 目录是结果，不是起点

先画依赖，再落目录，最自然的结果是：

```text
core/            配置、硬件、输出、指纹      （底层）
llm_lab/data/    数据管线                    （应用）
llm_lab/training/训练内核                    （应用）
llm_lab/inference/推理                       （应用）
llm_lab/console/ 控制台                      （应用）
pipeline/train/  三个脚本入口                （入口）
```

每个目录只回答一个问题：**这一层允许知道什么**。`core/hardware.py` 不需要知道
checkpoint 怎么存，也不需要知道控制台有没有暂停按钮。

## 接口（Interface）放在哪

一个常见争论：类型定义放哪？答案取决于依赖方向——

- 被多层共享的类型（配置、状态）放在**底层**，其它层只 import 不重新定义；
- 只在一层内部使用的类型，就放在那一层，不要为了"复用"提前上提。

"提前上提"看起来像复用，实际是把未来的Coupling提前引进来了。等真的出现第二个使用者再上提，成本更低。

## 实现

```text
uv run python docs/build/examples/step02_layers.py
```

这个脚本用一个小型的虚拟目录树演示分层检查：它扫描每个文件的 import，
判断是否出现"低层 import 高层"，并打印违规清单。真实项目里这条检查就是一个 pytest 用例。

## 验收标准

- [ ] 能画出三层结构，并给每层举一个真实文件；
- [ ] 能指出一条"反向 import"会导致的具体问题（循环依赖 / 单测无法独立 / 打包变重）；
- [ ] 跑通 `step02_layers.py`，并解释它如何识别违规。


<figure class="figure">
  <img src="../../diagrams/platform-layers.svg" alt="平台分层与单向依赖：入口层、应用层、底层，箭头只能往下">
  <figcaption>平台分层：入口层只解析参数，应用层按能力分，底层谁都不 import 上层；反向 import 会被测试拦住。</figcaption>
</figure>

## 常见错误

- **按文件类型分目录**。`utils/` 会长成垃圾场，任何东西都往里塞。
- **底层 import 上层**。一开始只是"图省事拿个类型"，最后变成循环依赖。
- **入口层写业务**。CLI 里直接训练，导致 HTTP 入口要复制一遍。
- **过早抽象**。为一个使用者造Interface，等第二个使用者出现时发现Interface完全不合适。

## 自检

- [ ] 我能说出这个项目里哪两个目录绝对不能互相 import；
- [ ] 我能在不运行代码的情况下判断一条 import 是否违规；
- [ ] 我知道分层检查应该放在测试里，而不是写在文档里。

## 练习

1. 如果让 `core/config.py` 直接 import `llm_lab/training/trainer.py` 里的类型，会发生什么？请从依赖方向解释。
2. 为什么"把 CLI 里的业务逻辑抽到应用层"能让新增一个 HTTP 入口变便宜？
3. 运行 `uv run python docs/build/examples/step02_layers.py`，把 `VIOLATIONS` 里的一条改成反向 import，观察脚本给出的违规路径与建议。

<details>
<summary>参考答案</summary>

1. 会形成"底层 → 应用层"的反向依赖：`training` 本来就依赖 `core`，现在 `core` 又依赖 `training`，构成循环。后果是 `core` 无法单独导入（导入即触发训练模块），单测被迫加载 torch 与整个训练栈，打包时也无法只装底层。
2. 因为业务逻辑只写一次，入口只负责"把外部输入翻译成应用层调用"。新增 HTTP 入口时只需要一个薄适配层（路由 + 参数校验），不需要复制训练、数据、评估逻辑，也不会出现两套行为不一致。
3. 脚本会报出类似 `core/config.py -> llm_lab/training/trainer.py` 的违规边，并提示"底层不应依赖应用层，请把共享类型下沉到 core"。这正是一条反向 import 在评审前就能被机器发现的意义。

</details>
