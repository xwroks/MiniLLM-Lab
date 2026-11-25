from _common import configure_console_output

"""Lab 23: 评估与基准——准确率之外，还要看什么？

实验目标：
- 从混淆矩阵计算 precision / recall / F1
- 观察类别不均衡时 accuracy 的误导性
- 按误报/漏报成本选择分类阈值，而不是默认 0.5
- 看多分类下 accuracy 很高、macro-F1 很低的落差

用法：
    uv run python labs/23_evaluation.py
"""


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


def cost(y_true: list[int], y_pred: list[int], fp_cost: float, fn_cost: float) -> float:
    _, fp, _, fn = confusion(y_true, y_pred)
    return fp * fp_cost + fn * fn_cost


def class_metrics(y_true: list[int], y_pred: list[int], label: int) -> dict[str, float]:
    tp = sum(1 for y, p in zip(y_true, y_pred) if y == label and p == label)
    fp = sum(1 for y, p in zip(y_true, y_pred) if y != label and p == label)
    fn = sum(1 for y, p in zip(y_true, y_pred) if y == label and p != label)
    precision = tp / (tp + fp) if tp + fp else 0.0
    recall = tp / (tp + fn) if tp + fn else 0.0
    f1 = 2 * precision * recall / (precision + recall) if precision + recall else 0.0
    return {"precision": precision, "recall": recall, "f1": f1}


def main():
    configure_console_output()
    print("=" * 66)
    print("  Lab 23: 评估与基准")
    print("=" * 66)
    print()

    # 100 条样本，只有 5 条正例；分数有重叠，所以阈值才有意义
    y_true = [1] * 5 + [0] * 95
    scores = [0.95, 0.85, 0.70, 0.55, 0.35] + [0.60, 0.50, 0.45, 0.40, 0.30] + [0.10] * 90

    print("[1] 先看混淆矩阵，再看指标")
    y_pred = [1 if score >= 0.5 else 0 for score in scores]
    tp, fp, tn, fn = confusion(y_true, y_pred)
    print("                 预测正   预测负")
    print(f"  真实正 (5)      TP={tp:<4}   FN={fn}")
    print(f"  真实负 (95)     FP={fp:<4}   TN={tn}")
    result = metrics(y_true, y_pred)
    print(
        f"  accuracy={result['accuracy']:.4f}  precision={result['precision']:.4f}  "
        f"recall={result['recall']:.4f}  f1={result['f1']:.4f}"
    )
    print()

    print("[2] 类别不均衡时，accuracy 会骗人")
    baseline = [0] * 100
    print(f"  全预测为负类: accuracy={metrics(y_true, baseline)['accuracy']:.2%}，recall=0")
    print("  95% 的准确率来自“什么都不做”，不是来自模型能力。")
    print()

    print("[3] 同一个模型，换阈值，precision / recall 互换")
    for threshold in (0.9, 0.7, 0.5, 0.4, 0.3):
        pred = [1 if score >= threshold else 0 for score in scores]
        item = metrics(y_true, pred)
        print(
            f"  threshold={threshold:.1f}  precision={item['precision']:.2f}  "
            f"recall={item['recall']:.2f}  f1={item['f1']:.2f}"
        )
    print()

    print("[4] F1 假设误报和漏报一样贵；真实业务通常不是")
    for fp_cost, fn_cost, scene in ((1, 10, "漏报更贵（风控）"), (10, 1, "误报更贵（骚扰拦截）")):
        best = min(
            (
                (t, cost(y_true, [1 if s >= t else 0 for s in scores], fp_cost, fn_cost))
                for t in (0.9, 0.7, 0.5, 0.4, 0.3)
            ),
            key=lambda pair: pair[1],
        )
        print(
            f"  {scene}: fp_cost={fp_cost}, fn_cost={fn_cost} -> best threshold={best[0]:.1f}, "
            f"cost={best[1]:.0f}"
        )
    print("  同一批预测，成本假设一变，最优阈值就变了。")
    print()

    print("[5] 多分类：accuracy 90%，macro-F1 只有 0.32")
    labels = [0] * 90 + [1] * 5 + [2] * 5
    preds = [0] * 100
    correct = sum(1 for y, p in zip(labels, preds) if y == p)
    macro = sum(class_metrics(labels, preds, label)["f1"] for label in (0, 1, 2)) / 3
    print(f"  全预测为类别 0: accuracy={correct / len(labels):.2f}, macro_f1={macro:.2f}")
    for label in (0, 1, 2):
        item = class_metrics(labels, preds, label)
        print(
            f"  class={label}  precision={item['precision']:.2f}  "
            f"recall={item['recall']:.2f}  f1={item['f1']:.2f}"
        )
    print("  accuracy 被多数类撑起来了；macro-F1 把每个类别当同等重要，问题立刻暴露。")
    print()
    print("结论：先明确业务更怕误报还是漏报，再选指标和阈值。")
    print("      benchmark 分数不能脱离数据分布和任务目标单独解读。")


if __name__ == "__main__":
    main()


def chart_data(chart_id: str = "") -> dict:
    """给教程图表用的数据：阈值扫描下的 precision / recall、混淆矩阵与成本曲线。

    与正文 [1][3][4] 同口径：同一份 100 条样本、同一个 metrics / cost 函数。
    两条成本曲线都保留两种错误的非零成本：``fn_cost`` 用 fp=1/fn=10，
    ``fp_cost`` 用 fp=10/fn=1，不能把它们算成“只罚一种错误”的单边成本。
    """
    y_true = [1] * 5 + [0] * 95
    scores = [0.95, 0.85, 0.70, 0.55, 0.35] + [0.60, 0.50, 0.45, 0.40, 0.30] + [0.10] * 90
    thresholds = [0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9]
    curve = []
    for threshold in thresholds:
        pred = [1 if score >= threshold else 0 for score in scores]
        item = metrics(y_true, pred)
        curve.append(
            {
                "threshold": threshold,
                "precision": round(item["precision"], 6),
                "recall": round(item["recall"], 6),
                "f1": round(item["f1"], 6),
            }
        )
    pred = [1 if score >= 0.5 else 0 for score in scores]
    tp, fp, tn, fn = confusion(y_true, pred)
    cost_curve = []
    for threshold in thresholds:
        p = [1 if score >= threshold else 0 for score in scores]
        cost_curve.append(
            {
                "threshold": threshold,
                "fn_cost": cost(y_true, p, 1, 10),
                "fp_cost": cost(y_true, p, 10, 1),
            }
        )
    return {
        "id": chart_id or "eval-threshold",
        "thresholds": thresholds,
        "curve": curve,
        "confusion": {"tp": tp, "fp": fp, "tn": tn, "fn": fn},
        "metrics": {key: round(value, 6) for key, value in metrics(y_true, pred).items()},
        "baseline_accuracy": round(metrics(y_true, [0] * 100)["accuracy"], 6),
        "cost_curve": cost_curve,
    }


# 「改一改」任务：docs/exercises.md 的表格由这里生成
TASK = """把默认阈值 `0.5` 改成 `0.8`"""
EXPECT = """precision 上升，recall 下降"""
