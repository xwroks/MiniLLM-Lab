"""
Lab 31: 需求与边界

实验目标：
- 把需求写成可校验的数据：用户、场景、非目标、验收标准
- 发现"形容词式需求"为什么无法验收
- 用非目标挡住范围蔓延

用法：
    uv run python labs/31_requirements.py
"""

import re

from _common import banner, check, configure_console_output, expect, key_points, next_step

SPEC = {
    "users": [
        "有 Python 基础、懂一点 PyTorch、没搭过训练平台的开发者",
        "想把实验跑通、需要可复现记录的学生",
    ],
    "scenarios": [
        "单机、一张 8GB 级显卡，或没有 GPU 时 CPU 兜底",
        "几小时内完成预训练 → SFT → DPO",
        "训练产物能一条命令加载成推理服务",
    ],
    "non_goals": [
        "多机分布式训练（不做参数服务器与跨节点通信）",
        "多租户与权限系统（只服务本机单用户）",
        "云原生部署与自动扩缩容",
        "自动超参搜索",
    ],
    "acceptance": [
        "一条命令准备数据，缺文件时退出码非零",
        "中断后恢复，loss 与不中断运行逐步一致（差值 < 1e-6）",
        "OOM 时 micro batch 减半且逻辑 batch 不变，最多重试 3 次",
        "训练结束后能一条命令起服务并返回 200",
    ],
}

MEASURABLE = re.compile(r"\d|[<>≥≤=]|退出码|非零")


def check_sections(spec: dict) -> list[str]:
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
    return [
        f"验收标准不可判定：{item}" for item in spec["acceptance"] if not MEASURABLE.search(item)
    ]


def check_non_goals(spec: dict) -> list[str]:
    return [f"非目标过于笼统：{item}" for item in spec["non_goals"] if len(item.strip()) < 4]


def main():
    configure_console_output()
    banner("Lab 31: 需求与边界")
    print("写第一行代码之前，先回答：这个平台为谁解决什么问题？")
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

    errors = check_sections(SPEC) + check_acceptance(SPEC) + check_non_goals(SPEC)
    check(not errors, "需求卡四个格子齐全且验收可判定")
    check(len(SPEC["non_goals"]) >= 3, "至少写了三条非目标")
    check(len(SPEC["acceptance"]) >= 3, "至少写了三条验收标准")

    bad = dict(SPEC, acceptance=["训练要稳定", "性能要好"])
    check(bool(check_acceptance(bad)), "形容词式验收标准会被判定为不可验收")

    expect(
        [
            "需求卡包含用户/场景/非目标/验收四格",
            "每条验收标准都带数字、比较或退出码",
            "非目标至少三条，能挡住范围蔓延",
            "「训练要稳定」这类写法会被打回",
        ]
    )
    key_points(
        [
            "非目标不是客套话，它替你省掉一整类复杂度",
            "验收标准必须别人能复现，否则只是愿望",
            "需求卡要显式地变：改之前先问它挤掉了什么",
            "用户写得越具体，功能越不容易做成四不像",
        ]
    )
    print()
    next_step("跑 labs/32_architecture.py，把这些需求落到分层结构上")


if __name__ == "__main__":
    main()


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把 `non_goals` 清空"""
EXPECT = """需求卡检查失败，提示缺少非目标"""
