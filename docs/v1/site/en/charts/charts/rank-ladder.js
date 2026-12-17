/* Figure 32-1 LoRA's rank ladder (2D).
   Data comes from chart_data() in labs/24_lora.py: real parameter counts for the same base
   nn.Linear(4096, 4096).
   Teaching point: double the rank, double the LoRA parameters — while not a single base parameter moves. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("rank-ladder", {
    dim: "2d",
    data: "rank-ladder",
    title: "Double the rank, double the LoRA parameters",
    axes: {
      x: { label: "LoRA rank", min: 0, max: 70, ticks: 6,
        marks: [
          { at: 2, text: "r=2" }, { at: 4, text: "r=4" }, { at: 8, text: "r=8" },
          { at: 16, text: "r=16" }, { at: 32, text: "r=32" }, { at: 64, text: "r=64" },
        ] },
      y: { label: "LoRA parameter count", min: 0, max: 560000, ticks: 5 },
    },
    teaching:
      "The base's 16,781,312 parameters stay untouched; at rank=4, LoRA needs only 32,768 (0.1953%), and at rank=64 it needs 524,288 (3.1242%)",
    annotations: [
      {
        id: "small",
        at: { series: "params", index: 1 },
        label: "rank=4: 32,768 parameters, 0.1953% of the base",
        tone: "ok",
      },
      {
        id: "large",
        at: { series: "params", index: 5 },
        label: "rank=64: 524,288 parameters, already 3.1242%",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Parameter count and share at each rank",
      items: function (data) {
        return data.ladder.map(function (row) {
          return {
            label: "r=" + row.rank,
            value: row.ratio * 20,
            display: row.lora_params + " params · " + row.percent + "%",
            tone: row.rank === 4 ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["params"] },
      { at: 900, do: "mark", id: "small" },
      { at: 1300, do: "callout", id: "small" },
      { at: 1900, do: "mark", id: "large" },
      { at: 2300, do: "callout", id: "large" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "point",
            id: "params",
            label: "LoRA parameters",
            color: "#4F46E5",
            size: 7,
            points: data.ladder.map(function (row) {
              return [row.rank, row.lora_params];
            }),
          },
        ],
      };
    },
  });
})();
