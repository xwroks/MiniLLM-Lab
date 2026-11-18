"""P0 第三批：其余图的事实/口径错误（文本层精确替换）。"""

from __future__ import annotations

import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]

EDITS: list[tuple[str, str, str]] = [
    # design-runnable：子命令与正文（ch36）对齐
    ("docs/diagrams/design-runnable.svg", "doctor / prepare / train", "train / check（Lab 演示）"),
    (
        "docs/diagrams/design-runnable.svg",
        "0 成功；1 门禁未过；2 参数/配置/文件错误",
        "0 成功；1 只在 ready / doctor 的门禁结论；2 参数/配置/文件错误",
    ),
    # design-recovery：五件套补齐
    ("docs/diagrams/design-recovery.svg", ">训练状态<", ">模型参数<"),
    (
        "docs/diagrams/design-recovery.svg",
        ">优化器 / RNG / 数据<",
        ">优化器 · 调度器 · RNG · 数据位置<",
    ),
    (
        "docs/diagrams/design-recovery.svg",
        "temp → replace 是原子的；换机器可续，换实验拒绝",
        "temp → replace 是原子的；语义指纹不符=拒绝加载，运行时指纹不符=允许续训（换机器）",
    ),
    # design-evaluation：三指标
    (
        "docs/diagrams/design-evaluation.svg",
        "perplexity = exp(loss)，上限 20；非有限 loss 直接失败",
        "三个指标：loss、perplexity = exp(loss)（上限 20）、偏好准确率（chosen 严格大于 rejected 才计分）",
    ),
    # design-serving：429 与 /health
    (
        "docs/diagrams/design-serving.svg",
        "默认排队；--reject-on-full / --queue-timeout 可返回 42",
        "默认排队；--reject-on-full / --queue-timeout 满槽或超时返回 429",
    ),
    ("docs/diagrams/design-serving.svg", ">429 服务繁忙<", ">429 服务繁忙（排队超时 / 满槽拒绝）<"),
    (
        "docs/diagrams/design-serving.svg",
        "422 改参数；400 生成拒绝（如上下文超长）；429 我忙；500 真坏了",
        "422 改参数；400 生成拒绝（如上下文超长）；429 我忙；500 真坏了；/health 只做轻量检查，不加载模型",
    ),
    # design-control：非法边是 queued→pausing
    ("docs/diagrams/design-control.svg", "非法转移 ×", "非法转移：queued → pausing ×"),
    (
        "docs/diagrams/design-control.svg",
        "排队中不能暂停；超限停在队列；对账宁可标记，不要猜",
        "排队中不能暂停；超限停在队列；幂等键相同只创建一个任务；对账宁可标记，不要猜",
    ),
    # design-layers：三类违规
    (
        "docs/diagrams/design-layers.svg",
        "反向 import ×",
        "反向 import ×（三类：底层→上层 / 入口层写业务 / 应用层互相 import）",
    ),
    # moe-routing：专家数与正文
    (
        "docs/diagrams/moe-routing.svg",
        "总参数 = 所有专家之和；计算量 ≈ 2 个专家（top-2 / n_experts）",
        "图中画 4 个专家便于观察，实际 n_experts=8；总参数 = 所有专家之和，计算量 ≈ 2 个专家（top-2 / n_experts）",
    ),
    # training-memory：口径与结论
    (
        "docs/diagrams/training-memory.svg",
        "训练显存构成（每参数字节数）",
        "训练显存构成（按 7B 混合精度估算，激活值随 batch×seq×层 变化）",
    ),
    (
        "docs/diagrams/training-memory.svg",
        "fp32 · 4 B/参数",
        "fp16 梯度 2 B/参数（fp32 master 另算）",
    ),
    (
        "docs/diagrams/training-memory.svg",
        "混合精度：计算与激活减半",
        "混合精度：计算用 fp16，梯度累加与敏感算子用 fp32",
    ),
    # capstone：路由与分层评估
    ("docs/v1/assets/capstone-loop.svg", "注入 / PII", "注入 / 越权"),
    ("docs/v1/assets/capstone-loop.svg", "检索 / 工具", "路由：需要计算？工具优先，否则检索"),
    (
        "docs/v1/assets/capstone-loop.svg",
        "检索命中率 · 事实一致性 · 工具 trace · 安全事件",
        "分层评估：检索命中率 / Top-K 召回 / 引用覆盖率 / 事实一致率 / 工具成功率 / 参数错误率 / 拦截率 / 误报率 / 脱敏率",
    ),
    # rag-flow：索引与重排
    ("docs/v1/assets/rag-flow.svg", ">向量检索<", ">离线建索引\uff0b在线召回 Top-K（约 50）<"),
    ("docs/v1/assets/rag-flow.svg", ">上下文组装<", ">重排 rerank → 上下文组装（留 5 条）<"),
    # safety-layers：执行层与末盒
    ("docs/v1/assets/safety-layers.svg", ">模型 / 工具<", ">执行层<"),
    ("docs/v1/assets/safety-layers.svg", ">用户<", ">输出<"),
]


def main() -> int:
    failures = []
    applied = 0
    for path, old, new in EDITS:
        target = ROOT / path
        if not target.is_file() and path.startswith("docs/v1/assets/"):
            target = ROOT / ("docs/diagrams/" + path.rsplit("/", 1)[-1])
        if not target.is_file():
            failures.append(f"[缺失文件] {path}")
            continue
        raw = target.read_bytes()
        text = raw.decode("utf-8")
        count = text.count(old)
        if count != 1:
            failures.append(f"[命中 {count}] {path} :: {old[:60]!r}")
            continue
        newline = "\r\n" if b"\r\n" in raw else "\n"
        body = text.replace(old, new, 1).replace("\r\n", "\n")
        target.write_bytes(body.replace("\n", newline).encode("utf-8"))
        applied += 1
        print(f"OK  {path} :: {old[:48]!r}")

    print(f"\napplied {applied}/{len(EDITS)}")
    for item in failures:
        print("  FAIL " + item)
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
