"""Lab 23: 评估与基准——准确率之外，还要看什么？

实验目标：
- 从混淆矩阵计算 precision / recall / F1
- 观察类别不均衡时 accuracy 的误导性
- 比较不同分类阈值下的 precision 与 recall

用法：
    uv run python labs/23_evaluation.py
"""

import sys
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT_DIR))

from core.output import configure_console_output


def confusion(y_true: list[int], y_pred: list[int]) -> tuple[int, int, int, int]:
    tp = sum(1 for y, p in zip(y_true, y_pred) if y == 1 and p == 1)
    fp = sum(1 for y, p in zip(y_true, y_pred) if y == 0 and p == 1)
    tn = sum(1 for y, p in zip(y_true, y_pred) if y == 0 and p == 0)
    fn = sum(1 for y, p in zip(y_true, y_pred) if y == 1 and p == 0)
    return tp, fp, tn, fn


def metrics(y_true: list[int], y_pred: list[int]) -> dict[str, float]:
    tp, fp, tn, fn = confusion(y_true, y_pred)
    precision = tp / (tp + fp) if tp + fp else 0.0
    recall = tp / (tp + fn) if tp + fn else 0.0
    f1 = 2 * precision * recall / (precision + recall) if precision + recall else 0.0
    accuracy = (tp + tn) / max(len(y_true), 1)
    return {"accuracy": accuracy, "precision": precision, "recall": recall, "f1": f1}


def main():
    configure_console_output()
    print("=" * 62)
    print("  Lab 23: 评估与基准")
    print("=" * 62)
    print()

    # 100 个样本，其中只有 5 个正例
    y_true = [1] * 5 + [0] * 95
    baseline = [0] * 100
    model = [1, 0, 1, 0, 0] + [0] * 95

    print("[1] 类别不均衡时，accuracy 会骗人")
    print(f"  全预测为负类: accuracy={metrics(y_true, baseline)['accuracy']:.2%}，但 recall=0")
    print()
    print("[2] 同一个模型，看多个指标")
    for name, value in metrics(y_true, model).items():
        print(f"  {name:<10}: {value:.4f}")
    print()
    print("[3] 阈值改变，precision / recall 会互换")
    scores = [0.95, 0.80, 0.65, 0.55, 0.45] + [0.30] * 95
    for threshold in (0.9, 0.7, 0.5, 0.4):
        pred = [1 if score >= threshold else 0 for score in scores]
        result = metrics(y_true, pred)
        print(f"  threshold={threshold:.1f}  precision={result['precision']:.2f}  "
              f"recall={result['recall']:.2f}  f1={result['f1']:.2f}")
    print()
    print("结论：先明确业务更怕误报还是漏报，再选指标和阈值。")
    print("      benchmark 分数不能脱离数据分布和任务目标单独解读。")


if __name__ == "__main__":
    main()
