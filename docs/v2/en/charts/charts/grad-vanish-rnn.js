/* Figure 16-2 Vanishing gradients in an RNN (2D).
   Data comes from chart_data() in labs/12_rnn_lstm.py: the real exponential decay of w^steps.
   Teaching point: multiply by 0.9 each step and only 0.005 remains after 50 steps;
   smaller weights decay even faster. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("grad-vanish-rnn", {
    dim: "2d",
    data: "grad-vanish-rnn",
    title: "Each backward step multiplies the gradient by the weight",
    axes: {
      x: { label: "Backprop steps", min: 0, max: 200, ticks: 6 },
      y: { label: "Gradient magnitude", min: 0, max: 1.05, ticks: 5 },
    },
    teaching:
      "With w=0.9, the gradient is only 0.00515 after 50 steps and 0.0000266 after 100; with w=0.5 it is already near 0 after 10 steps",
    annotations: [
      {
        id: "fifty",
        at: { series: "w0.9", index: 49 },
        label: "0.9^50 ≈ 0.00515: gradients from 50 tokens back barely make it",
        tone: "warn",
      },
      {
        id: "hundred",
        at: { series: "w0.9", index: 99 },
        label: "0.9^100 ≈ 0.0000266 — essentially a dead signal",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Gradient at a few key step counts",
      items: function (data) {
        var items = [];
        ["10", "50", "100"].forEach(function (key) {
          items.push({
            label: key + " steps · w=0.9",
            value: data.milestones[key]["w0.9"],
            display: data.milestones[key]["w0.9"].toExponential(2),
          });
          items.push({
            label: key + " steps · w=0.99",
            value: data.milestones[key]["w0.99"],
            display: data.milestones[key]["w0.99"].toExponential(2),
            tone: "ok",
          });
        });
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["w0.5"] },
      { at: 700, do: "draw", series: ["w0.9"] },
      { at: 1400, do: "draw", series: ["w0.99"] },
      { at: 2200, do: "mark", id: "fifty" },
      { at: 2600, do: "callout", id: "fifty" },
      { at: 3200, do: "mark", id: "hundred" },
      { at: 3600, do: "callout", id: "hundred" },
      { at: 4200, do: "inset" },
    ],
    prepare: function (data) {
      var colors = { "w0.5": "#8A93A6", "w0.9": "#DC2626", "w0.99": "#16A34A" };
      return {
        marks: Object.keys(colors).map(function (key) {
          return {
            type: "line",
            id: key,
            label: "Each step ×" + key.replace("w", ""),
            color: colors[key],
            points: data.decays[key],
          };
        }),
      };
    },
  });
})();
