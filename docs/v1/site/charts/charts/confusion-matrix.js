/* 图 26-2　混淆矩阵与两个分母（2D 热力图）。
   数据来自 labs/23_evaluation.py 的 chart_data()：阈值 0.5 时的真实计数。
   教学点：precision 的分母是"预测为正"，recall 的分母是"真实为正"——两者不是一回事。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("confusion-matrix", {
    dim: "2d",
    data: "confusion-matrix",
    title: "同一张混淆矩阵，两个不同的分母",
    axes: {
      x: { label: "预测", min: 0, max: 2, ticks: 2,
        marks: [{ at: 0.5, text: "正" }, { at: 1.5, text: "负" }] },
      y: { label: "真实", min: 0, max: 2, ticks: 2,
        /* 第 0 行「真实正」在 y=1.5，第 1 行「真实负」在 y=0.5。 */
        marks: [{ at: 1.5, text: "正" }, { at: 0.5, text: "负" }] },
    },
    teaching:
      "阈值 0.5 时 TP=4、FP=2、FN=1、TN=93：precision 的分母 6（TP+FP），recall 的分母 5（TP+FN）",
    annotations: [
      {
        id: "tp",
        at: { series: "marks", index: 0 },
        label: "TP=4：真的正、也判正",
        tone: "ok",
      },
      {
        id: "fn",
        at: { series: "marks", index: 1 },
        label: "FN=1：真的正却判负——这些是 recall 丢掉的",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "两个指标各自的分子分母",
      items: function (data) {
        var tp = data.confusion.tp;
        var fp = data.confusion.fp;
        var fn = data.confusion.fn;
        return [
          {
            label: "precision = TP/(TP+FP)",
            value: tp / (tp + fp),
            display: tp + "/" + (tp + fp) + " = " + data.metrics.precision.toFixed(3),
          },
          {
            label: "recall = TP/(TP+FN)",
            value: tp / (tp + fn),
            display: tp + "/" + (tp + fn) + " = " + data.metrics.recall.toFixed(3),
            tone: "ok",
          },
          {
            label: "全判负的 accuracy",
            value: data.baseline_accuracy,
            display: (data.baseline_accuracy * 100).toFixed(0) + "%",
            tone: "warn",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["matrix"] },
      { at: 800, do: "mark", id: "tp" },
      { at: 1200, do: "callout", id: "tp" },
      { at: 1800, do: "mark", id: "fn" },
      { at: 2200, do: "callout", id: "fn" },
      { at: 2900, do: "inset" },
    ],
    prepare: function (data) {
      var c = data.confusion;
      return {
        marks: [
          {
            type: "cells",
            id: "matrix",
            label: "计数",
            color: "#4F46E5",
            rows: ["真实正", "真实负"],
            cols: ["预测正", "预测负"],
            values: [[c.tp, c.fn], [c.fp, c.tn]],
            /* 语义色：TP 绿、FN 红、FP 橙、TN 蓝；不能用「数值越大越红」
               的通用色阶，否则 93 个 TN 会被误读成错误。 */
            cellColors: [["#DCFCE7", "#FEE2E2"], ["#FEF3C7", "#E0F2FE"]],
            labels: [["TP=" + c.tp, "FN=" + c.fn], ["FP=" + c.fp, "TN=" + c.tn]],
          },
          {
            type: "point",
            id: "marks",
            hideLegend: true,
            color: "#DC2626",
            size: 3,
            /* 环放在格子左上角，避免压住格子中央的计数文字。 */
            points: [[0.15, 1.85], [1.15, 1.85]],
          },
        ],
      };
    },
  });
})();
