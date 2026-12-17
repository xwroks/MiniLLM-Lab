/* Figure 31-1 Loosening the threshold: precision falls, recall rises (2D).
   Data comes from chart_data() in labs/23_evaluation.py: the same 100 samples scanned at 9 thresholds.
   Teaching point: the threshold is not a knob you tune once and fix — it decides whether you fear
   false positives or missed positives more. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("eval-threshold", {
    dim: "2d",
    data: "eval-threshold",
    title: "Move the threshold and the two curves cross",
    axes: {
      x: { label: "Decision threshold", min: 0, max: 1, ticks: 6 },
      y: { label: "Metric", min: 0, max: 1.05, ticks: 6 },
    },
    teaching:
      "At threshold 0.9, precision=1 and recall=0.2; lowering it to 0.1 raises recall to 1 while precision falls to 0.05 — one rises as the other falls",
    annotations: [
      {
        id: "cross",
        at: { series: "precision", index: 4 },
        label: "Around threshold 0.55, precision and recall cross (at 0.5, P=0.667 and R=0.8)",
        tone: "default",
      },
      {
        id: "loose",
        at: { series: "recall", index: 0 },
        label: "Threshold 0.1: almost everything is predicted positive, so recall maxes out but precision collapses",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "F1 at each threshold",
      items: function (data) {
        var best = Math.max.apply(null, data.curve.map(function (row) { return row.f1; }));
        return data.curve.map(function (row) {
          return {
            label: "Threshold " + row.threshold,
            value: row.f1,
            display: row.f1.toFixed(3),
            /* Highlight the threshold with the highest F1 (0.7 on this data); 0.3 is not the peak. */
            tone: row.f1 === best ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["precision"] },
      { at: 700, do: "draw", series: ["recall"] },
      { at: 1400, do: "mark", id: "cross" },
      { at: 1800, do: "callout", id: "cross" },
      { at: 2400, do: "mark", id: "loose" },
      { at: 2800, do: "callout", id: "loose" },
      { at: 3400, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "line",
            id: "precision",
            label: "precision",
            color: "#4F46E5",
            points: data.curve.map(function (row) {
              return [row.threshold, row.precision];
            }),
          },
          {
            type: "line",
            id: "recall",
            label: "recall",
            color: "#D97706",
            points: data.curve.map(function (row) {
              return [row.threshold, row.recall];
            }),
          },
        ],
      };
    },
  });
})();
