/* Figure 31-2 Confusion matrix and its two denominators (2D heatmap).
   Data comes from chart_data() in labs/23_evaluation.py: real counts at threshold 0.5.
   Teaching point: precision's denominator is "predicted positive" and recall's is
   "actually positive" — the two are not the same thing. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("confusion-matrix", {
    dim: "2d",
    data: "confusion-matrix",
    title: "One confusion matrix, two different denominators",
    axes: {
      x: { label: "Predicted", min: 0, max: 2, ticks: 2,
        marks: [{ at: 0.5, text: "Positive" }, { at: 1.5, text: "Negative" }] },
      y: { label: "Actual", min: 0, max: 2, ticks: 2,
        /* Row 0 "actual positive" sits at y=1.5; row 1 "actual negative" sits at y=0.5. */
        marks: [{ at: 1.5, text: "Positive" }, { at: 0.5, text: "Negative" }] },
    },
    teaching:
      "At threshold 0.5, TP=4, FP=2, FN=1, TN=93: precision has denominator 6 (TP+FP), recall has denominator 5 (TP+FN)",
    annotations: [
      {
        id: "tp",
        at: { series: "marks", index: 0 },
        label: "TP=4: actually positive and also predicted positive",
        tone: "ok",
      },
      {
        id: "fn",
        at: { series: "marks", index: 1 },
        label: "FN=1: actually positive but predicted negative — these are what recall misses",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Numerators and denominators for the two metrics",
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
            label: "Always-negative accuracy",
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
            label: "Counts",
            color: "#4F46E5",
            rows: ["Actual positive", "Actual negative"],
            cols: ["Predicted positive", "Predicted negative"],
            values: [[c.tp, c.fn], [c.fp, c.tn]],
            /* Semantic colors: TP green, FN red, FP orange, TN blue; do not use a generic
               "larger value = redder" scale, or the 93 TNs would read as errors. */
            cellColors: [["#DCFCE7", "#FEE2E2"], ["#FEF3C7", "#E0F2FE"]],
            labels: [["TP=" + c.tp, "FN=" + c.fn], ["FP=" + c.fp, "TN=" + c.tn]],
          },
          {
            type: "point",
            id: "marks",
            hideLegend: true,
            color: "#DC2626",
            size: 3,
            /* Place the ring in the top-left corner of a cell so it does not cover the count text. */
            points: [[0.15, 1.85], [1.15, 1.85]],
          },
        ],
      };
    },
  });
})();
