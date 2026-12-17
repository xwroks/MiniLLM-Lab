/* Figure 43-1 Warmup and cosine schedule (2D).
   Data comes from chart_data() in labs/35_training_core.py: the curve computed by the same get_lr.
   Teaching point: the first update has lr 0.001, not 0 — warmup starts at update step 1
   to avoid early instability. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("design-lr-warmup", {
    dim: "2d",
    data: "design-lr-warmup",
    title: "Slow first, then fast, then slow again",
    axes: {
      x: { label: "Training step", min: 0, max: 40, ticks: 6 },
      y: { label: "Learning rate", min: 0, max: 0.011, ticks: 6 },
    },
    teaching:
      "The first 10 update steps rise linearly from 0.001 to 0.01 (warmup), then cosine decay lowers the rate slowly — the first update is not 0",
    annotations: [
      {
        id: "first",
        at: { series: "lr", index: 0 },
        label: "Update 1 has lr=0.001: warmup starts at the first step, not 0",
        tone: "warn",
      },
      {
        id: "peak",
        at: { series: "lr", index: 9 },
        label: "Step 10 reaches the peak of 0.01",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "The numbers behind this chart",
      items: function (data) {
        return [
          { label: "Base lr", value: data.base_lr / 0.011, display: String(data.base_lr) },
          { label: "Warmup steps", value: data.warmup / 40, display: String(data.warmup), tone: "warn" },
          { label: "Total steps", value: 1, display: String(data.total), tone: "ok" },
          {
            label: "Gradient accum. steps",
            value: data.accum / data.total,
            display: String(data.accum),
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["lr"] },
      { at: 900, do: "mark", id: "first" },
      { at: 1300, do: "callout", id: "first" },
      { at: 1900, do: "mark", id: "peak" },
      { at: 2300, do: "callout", id: "peak" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "line",
            id: "lr",
            label: "Learning rate",
            color: "#4F46E5",
            points: data.lr_curve,
          },
        ],
      };
    },
  });
})();
