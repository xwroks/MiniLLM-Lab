"""
第 1 步示例：把需求卡写成可校验的数据。

运行：
    uv run python docs/build/examples/step01_spec.py

它检查三件事：
1. 四个格子（用户 / 场景 / 非目标 / 验收）都不为空；
2. 每条验收标准都包含可判定的成分（数字或比较运算符）；
3. 非目标不是空话（每条至少 4 个字）。
"""

from __future__ import annotations

import re
import sys

SPEC = {
    "users": [
        "有 Python 基础、懂一点 PyTorch，但没搭过训练平台的开发者",
        "想把教程跑通、需要一份可复现实验记录的学生",
    ],
    "scenarios": [
        "单机、一张消费级显卡（8GB 级），或没有 GPU 时 CPU 兜底",
        "几小时内完成一次预训练 → SFT → DPO 的三阶段训练",
        "训练产物能被一条命令加载成推理服务",
    ],
    "non_goals": [
        "多机分布式训练（不做参数服务器与跨节点通信）",
        "多租户与权限系统（只服务本机单用户）",
        "云原生部署与自动扩缩容（不做 K8s 编排）",
        "自动超参搜索（超参由人显式给出）",
    ],
    "acceptance": [
        "一条命令准备数据，缺文件时退出码非零",
        "中断后恢复，loss 与不中断运行逐步一致（差值 < 1e-6）",
        "OOM 时 micro batch 减半且逻辑 batch 不变，最多重试 3 次",
        "训练结束后能一条命令起服务，并返回 200",
    ],
}

MEASURABLE = re.compile(r"\d|[<>≥≤=]|退出码|非零")


def check_required_sections(spec: dict) -> list[str]:
    errors = []
    for key, label in (
        ("users", "用户"),
        ("scenarios", "场景"),
        ("non_goals", "非目标"),
        ("acceptance", "验收标准"),
    ):
        if not spec.get(key):
            errors.append(f"缺少「{label}」")
    return errors


def check_acceptance(spec: dict) -> list[str]:
    errors = []
    for index, item in enumerate(spec["acceptance"], 1):
        if not MEASURABLE.search(item):
            errors.append(f"验收标准 {index} 不可判定（没有数字/比较/退出码）：{item}")
    return errors


def check_non_goals(spec: dict) -> list[str]:
    return [f"非目标过于笼统：{item}" for item in spec["non_goals"] if len(item.strip()) < 4]


def main() -> int:
    print("=" * 62)
    print("  第 1 步：需求卡")
    print("=" * 62)
    print()

    for label, key in (
        ("用户", "users"),
        ("场景", "scenarios"),
        ("非目标", "non_goals"),
        ("验收标准", "acceptance"),
    ):
        print(f"[{label}]")
        for item in SPEC[key]:
            print(f"  - {item}")
        print()

    errors = check_required_sections(SPEC) + check_acceptance(SPEC) + check_non_goals(SPEC)
    if errors:
        print("需求卡不合格：")
        for error in errors:
            print(f"  ✗ {error}")
        return 1

    print("✅ 需求卡通过：四个格子齐全，验收标准可判定")
    return 0


if __name__ == "__main__":
    sys.exit(main())
