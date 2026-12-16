/* Figure 9-2 Comparing the gradients of cross-entropy and MSE (2D).
   Data comes from chart_data() in labs/07_loss_function.py.
   Teaching point: the cross-entropy gradient with respect to the logit is p−y; MSE's gradient is
   flattened by the sigmoid derivative and gets smaller closer to the right answer — so training is slow. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("loss-logits-vs-prob", {
    dim: "2d",
    data: "loss-logits-vs-prob",
    title: "Same mistake, whose gradient is larger?",
    axes: {
      x: { label: "Predicted probability of the correct class p", min: 0, max: 1, ticks: 6 },
      y: { label: "Gradient magnitude", min: 0, max: 1.05, ticks: 6 },
    },
    teaching:
      "As p approaches 1, the cross-entropy gradient is still 0.01, while the MSE gradient peaks at only 0.296 and tends to 0 as p→1",
    annotations: [
      {
        id: "ce-grad",
        at: { series: "ce", index: 0 },
        label: "Cross-entropy: smaller p gives a larger gradient and a harsher penalty",
        tone: "warn",
      },
      {
        id: "mse-squash",
        at: { series: "mse", index: 60 },
        label: "MSE: as p approaches 1 the gradient tends to 0 and training nearly stalls",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Peak gradient of each loss",
      items: function (data) {
        return [
          {
            label: "Cross-entropy max |p−y|",
            value: 1.0,
            display: data.peaks.ce.toFixed(3),
          },
          {
            label: "MSE max 2(p−1)p(1−p)",
            value: data.peaks.mse / data.peaks.ce,
            display: data.peaks.mse.toFixed(3),
            tone: "warn",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["ce"] },
      { at: 800, do: "mark", id: "ce-grad" },
      { at: 1200, do: "callout", id: "ce-grad" },
      { at: 1800, do: "draw", series: ["mse"] },
      { at: 2400, do: "mark", id: "mse-squash" },
      { at: 2800, do: "callout", id: "mse-squash" },
      { at: 3400, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "line",
            id: "ce",
            label: "Cross-entropy grad",
            color: "#DC2626",
            points: data.curves.ce,
          },
          {
            type: "line",
            id: "mse",
            label: "MSE grad (squashed by sigmoid)",
            color: "#3B82F6",
            points: data.curves.mse,
          },
        ],
      };
    },
  });
})();
