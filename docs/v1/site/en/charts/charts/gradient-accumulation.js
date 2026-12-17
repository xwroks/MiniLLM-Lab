/* Figure 11-1 Gradient accumulation: 4 micro-batches make one big update (2D).
   Data comes from chart_data() in labs/09_neural_network.py: a real gradient comparison.
   Teaching point: the accumulated gradient matches one large batch exactly,
   but GPU memory scales only with the micro-batch. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("gradient-accumulation", {
    dim: "2d",
    data: "gradient-accumulation",
    title: "Four small steps equal one big step",
    axes: {
      x: { label: "Accumulation step", min: 0, max: 4, ticks: 5,
        marks: [
          { at: 0.5, text: "Step 1" }, { at: 1.5, text: "Step 2" },
          { at: 2.5, text: "Step 3" }, { at: 3.5, text: "Step 4" },
        ] },
      y: { label: "Share of the final gradient", min: 0, max: 1.05, ticks: 5 },
    },
    teaching:
      "By step 4, the accumulated gradient equals the gradient of one large batch exactly (max diff 0.000000)",
    annotations: [
      {
        id: "sum",
        at: { series: "grad", index: 3 },
        label: "Accumulation through step 4 = 100% of one large batch",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "How the two approaches compare",
      items: function (data) {
        /* All three rows share one denominator (the effective batch), so you can read off
           micro_size × accumulation steps = effective batch. */
        var effective = data.effective_batch;
        return [
          {
            label: "Micro-batch size",
            value: data.micro_size / effective,
            display: String(data.micro_size),
          },
          {
            label: "Accumulation steps",
            value: data.micro_batches / effective,
            display: String(data.micro_batches),
            tone: "ok",
          },
          {
            label: "Effective batch",
            value: 1,
            display: String(data.effective_batch),
            tone: "warn",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["grad"] },
      { at: 800, do: "mark", id: "sum" },
      { at: 1200, do: "callout", id: "sum" },
      { at: 1900, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "grad",
            label: "Gradient",
            color: "#4F46E5",
            points: data.steps.map(function (row, index) {
              return [index + 0.5, row[1], "", 0.6];
            }),
          },
        ],
      };
    },
  });
})();
