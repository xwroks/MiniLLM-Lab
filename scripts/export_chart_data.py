"""把教程图表的数据从 lab 里真实复算出来，写成 JSON 快照。

为什么要有这一步：图上的数如果靠人手抄进 SVG 或 JS，实验脚本改了图不会跟着变，
读者看到的数就会和图对不上。这里让「图上的数 = lab 跑出来的数」成为构造上的事实，
而不是一条约定。

用法::

    uv run python scripts/export_chart_data.py          # 生成
    uv run python scripts/export_chart_data.py --check   # 只校验（CI 用，非 0 即失败）
"""

from __future__ import annotations

import argparse
import importlib.util
import inspect
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
LABS = ROOT / "labs"
DATA_DIR = ROOT / "docs" / "v1" / "charts" / "data"

# 图表 id → 提供数据的实验脚本（相对仓库根）。
# 新增图表时在这里登记，导出脚本会检查 lab 是否提供了 chart_data() 钩子。
CHART_SOURCES = {
    "attention-mask": "labs/16_encoder_decoder.py",
    "loss-curves": "labs/07_loss_function.py",
    "moe-routing": "experiments/03_moe_distillation.py",
    "optimizer-comparison": "labs/22_optimizers.py",
    "vector-similarity": "labs/01_vector.py",
    # A 组（ch2–ch9）
    "vector-evolution": "labs/01_vector.py",
    "matrix-transform": "labs/02_matrix.py",
    "linear-transform-zoo": "labs/02_matrix.py",
    "two-linear-layers": "labs/02_matrix.py",
    "gradient-descent": "labs/03_gradient.py",
    "softmax-crossentropy": "labs/18_softmax.py",
    "softmax-temperature": "labs/18_softmax.py",
    "xor-hidden-layer": "labs/05_neuron.py",
    "activation-gradients": "labs/06_activation.py",
    "loss-logits-vs-prob": "labs/07_loss_function.py",
}


def load_lab(relative: str):
    """按路径导入一个 lab 或 experiment 模块。

    lab 之间用同目录导入（``from _common import ...``），所以先把 labs/ 放进 sys.path；
    experiment 会 import 仓库里的 ``core``，所以仓库根也要在 sys.path 上。
    """
    path = ROOT / relative
    for extra in (LABS, ROOT):
        if str(extra) not in sys.path:
            sys.path.insert(0, str(extra))
    spec = importlib.util.spec_from_file_location(path.stem, path)
    if spec is None or spec.loader is None:
        raise SystemExit(f"无法加载 {relative}")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def collect() -> dict[str, dict]:
    """跑一遍所有 lab 的 chart_data()，收集图表数据。

    一个 lab 可以提供多张图的数据：``chart_data()`` 接受图表 id，
    按 id 返回对应的 payload；只有一张图的 lab 可以忽略这个参数。
    """
    payload: dict[str, dict] = {}
    for chart_id, relative in sorted(CHART_SOURCES.items()):
        module = load_lab(relative)
        hook = getattr(module, "chart_data", None)
        if hook is None:
            raise SystemExit(f"{relative} 缺少 chart_data() 钩子")
        # 用签名判断，而不是 try/except TypeError——后者会把钩子内部的
        # 真实 TypeError 也吞掉，变成"看起来能跑"的错误数据。
        takes_id = bool(inspect.signature(hook).parameters)
        payload[chart_id] = hook(chart_id) if takes_id else hook()
    return payload


def dumps(payload: dict) -> str:
    """统一的序列化格式：键排序 + 2 空格缩进 + 结尾换行，便于逐字节比对。"""
    return json.dumps(payload, ensure_ascii=False, indent=2, sort_keys=True) + "\n"


def write_all(payload: dict) -> list[Path]:
    DATA_DIR.mkdir(parents=True, exist_ok=True)
    written = []
    for chart_id, data in sorted(payload.items()):
        path = DATA_DIR / f"{chart_id}.json"
        path.write_text(dumps(data), encoding="utf-8")
        written.append(path)
    return written


def check_all(payload: dict) -> list[str]:
    """比对快照与 lab 当前输出，返回问题列表（空列表 = 一致）。"""
    problems: list[str] = []
    for chart_id, data in sorted(payload.items()):
        path = DATA_DIR / f"{chart_id}.json"
        if not path.is_file():
            problems.append(f"缺少数据快照：{path.relative_to(ROOT).as_posix()}")
            continue
        if path.read_text(encoding="utf-8") != dumps(data):
            problems.append(
                f"数据快照与 lab 不一致：{path.relative_to(ROOT).as_posix()}"
                "（跑 uv run python scripts/export_chart_data.py 重新生成）"
            )
    for path in sorted(DATA_DIR.glob("*.json")):
        if path.stem not in CHART_SOURCES:
            problems.append(f"数据快照没有登记对应的 lab：{path.relative_to(ROOT).as_posix()}")
    return problems


def main() -> int:
    parser = argparse.ArgumentParser(description="导出教程图表的数据快照")
    parser.add_argument("--check", action="store_true", help="只校验快照是否与 lab 一致")
    args = parser.parse_args()

    payload = collect()
    if args.check:
        problems = check_all(payload)
        for problem in problems:
            print(problem)
        if problems:
            print(f"FAILED: {len(problems)} 个数据快照问题")
            return 1
        print(f"OK: {len(payload)} 份数据快照与 lab 一致")
        return 0

    for path in write_all(payload):
        print(f"wrote {path.relative_to(ROOT).as_posix()}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
