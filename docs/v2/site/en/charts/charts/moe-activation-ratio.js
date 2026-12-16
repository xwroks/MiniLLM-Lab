/* Figure 28-3 MoE's two budgets: total parameters and active parameters (2D).
   Data comes from chart_data() in experiments/03_moe_distillation.py: the real parameter ledger.
   Teaching point: GPU memory is sized by total parameters and compute by active parameters —
   all 8 experts are stored, but each token uses only 2. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("moe-activation-ratio", {
    dim: "2d",
    data: "moe-activation-ratio",
    title: "8× total parameters, only 1/4 activated per token",
    axes: {
      x: { label: "Accounting basis", min: 0, max: 3, ticks: 3,
        marks: [{ at: 0.5, text: "Dense params" }, { at: 1.5, text: "MoE total params" }, { at: 2.5, text: "Active per token" }] },
      y: { label: "Parameters (millions)", min: 0, max: 5.5, ticks: 6 },
    },
    teaching:
      "Dense 525568 → MoE total 4206600 (about 8×, exactly 8.0039×); each token activates only 1051136, which is 25% of the total and 2× the dense model — compute does not grow 8×",
    annotations: [
      {
        id: "total",
        at: { series: "budget", index: 1 },
        label: "Total parameters grow to 8.0039× — GPU memory is sized by this",
        tone: "warn",
      },
      {
        id: "active",
        at: { series: "budget", index: 2 },
        label: "Each token activates 1051136 parameters: 25% of the total, still 2× the dense model",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "The ledger",
      items: function (data) {
        return [
          {
            label: "Total / dense params",
            value: 1 / data.dense_ratio,
            display: (1 / data.dense_ratio).toFixed(4) + "×",
            tone: "warn",
          },
          {
            label: "Active / total params",
            value: data.active_ratio,
            display: (data.active_ratio * 100).toFixed(1) + "%",
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["budget"] },
      { at: 900, do: "mark", id: "total" },
      { at: 1300, do: "callout", id: "total" },
      { at: 1900, do: "mark", id: "active" },
      { at: 2300, do: "callout", id: "active" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "budget",
            label: "Parameter count",
            color: "#4F46E5",
            points: [
              [0.5, data.dense_params / 1e6, "", 0.6],
              [1.5, data.moe_params / 1e6, "", 0.6],
              [2.5, data.active_params / 1e6, "", 0.6],
            ],
          },
        ],
      };
    },
  });
})();
