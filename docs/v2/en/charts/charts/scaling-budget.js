/* Figure 23-3 The compute budget of scaling laws (2D bar chart).
   Data comes from experiments/04_scaling_laws.py: C ≈ 6ND and D ≈ 20N; compute levels 1e18 / 1e20 / 1e22
   correspond to parameters and tokens each ×1 / ×10 / ×100.
   Teaching point: when compute grows ×100, parameters and tokens each grow ×10, not parameters alone ×100;
   tokens/param stays at 20. That is the compute-optimal allocation conclusion, not "more parameters is
   always better". */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("scaling-budget", {
    dim: "2d",
    data: "scaling-budget",
    autoCallouts: true,
    title: "Every 100× compute: 10× parameters and 10× tokens",
    axes: {
      x: {
        label: "Training compute (FLOPs)",
        min: 0,
        max: 3,
        ticks: 3,
        marks: [
          { at: 0.5, text: "1e18" },
          { at: 1.5, text: "1e20" },
          { at: 2.5, text: "1e22" },
        ],
      },
      y: { label: "Multiple relative to 1e18", min: 0, max: 110, ticks: 6 },
    },
    teaching:
      "Under C ≈ 6ND and D ≈ 20N: each 100× step in compute multiplies parameters and tokens by 10, keeping tokens/param at 20. From 1e18 to 1e22 is 10,000× compute, and parameters and tokens each grow 100×; more parameters is not automatically better — compute constrains both parameter count and training tokens.",
    annotations: [
      {
        id: "small",
        at: { series: "budget", index: 0 },
        label: "1e18: about 91.3M parameters, about 1.83B tokens",
        tone: "default",
      },
      {
        id: "mid",
        at: { series: "budget", index: 1 },
        label: "1e20: parameters and tokens both ×10 — not just a 10× bigger model",
        tone: "ok",
      },
      {
        id: "large",
        at: { series: "budget", index: 2 },
        label: "1e22: another ×10 to about 9.13B parameters / 183B tokens",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Absolute scale of the three budgets",
      items: function (data) {
        return data.budgets.map(function (row) {
          var params =
            row.params >= 1e9
              ? (row.params / 1e9).toFixed(2) + "B"
              : (row.params / 1e6).toFixed(1) + "M";
          var tokens = (row.tokens / 1e9).toFixed(1) + "B";
          return {
            label: "Compute " + row.compute_flops.toExponential(0),
            value: row.param_multiple / 100,
            display: params + " params · " + tokens + " tokens",
            tone: row.param_multiple >= 100 ? "warn" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["budget"], duration: 700 },
      { at: 700, do: "mark", id: "small", duration: 200 },
      { at: 900, do: "callout", id: "small", duration: 200 },
      { at: 1600, do: "mark", id: "mid", duration: 200 },
      { at: 1800, do: "callout", id: "mid", duration: 200 },
      { at: 2500, do: "mark", id: "large", duration: 200 },
      { at: 2700, do: "callout", id: "large", duration: 200 },
      { at: 3500, do: "inset", duration: 500 },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "budget",
            label: "Parameter budget",
            color: "#4F46E5",
            points: data.budgets.map(function (row, index) {
              return [index + 0.5, row.param_multiple, "", 0.5];
            }),
          },
        ],
      };
    },
  });
})();
