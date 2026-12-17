/* Figure 5-2 (Chapter 5; Basics volume: Figure 5-1) Gradient descent: the learning rate sets
   "how big a step to take" (2D).
   Data comes from chart_data() in labs/03_gradient.py: real trajectories from the same start
   with three learning rates.
   Teaching point: too small barely moves, too large bounces back and forth, and 0.2 converges. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("gradient-descent", {
    dim: "2d",
    data: "gradient-descent",
    title: "Same starting point, three learning rates",
    axes: {
      x: { label: "Parameter x", min: -3.2, max: 3.2, ticks: 7 },
      y: { label: "Loss y = x²", min: 0, max: 10, ticks: 6 },
    },
    teaching:
      "Starting at x=3: with lr=0.05, x≈1.05 after ten steps and descent is slow; lr=0.2 converges steadily; lr=0.9 bounces back and forth across the bottom",
    annotations: [
      {
        id: "slow",
        at: { series: "lr0.05", index: 10 },
        label: "lr=0.05: x≈1.05 after ten steps — slow descent",
        tone: "warn",
      },
      {
        id: "stable",
        at: { series: "lr0.2", index: 10 },
        label: "lr=0.2: settles smoothly at x≈0",
        tone: "ok",
      },
      {
        id: "bounce",
        at: { series: "lr0.9", index: 3 },
        label: "lr=0.9: overshoots to the other side each step, oscillating back and forth",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Position after ten steps (closer to the bottom at x=0 is better)",
      items: function (data) {
        var order = ["lr0.05", "lr0.2", "lr0.9"];
        var worst = Math.max.apply(null, order.map(function (key) {
          return Math.abs(data.runs[key][data.runs[key].length - 1][0]);
        }));
        return order.map(function (key) {
          var last = data.runs[key][data.runs[key].length - 1];
          return {
            label: key.replace("lr", "lr="),
            value: worst ? Math.abs(last[0]) / worst : 0,
            display: "x=" + last[0],
            tone: key === "lr0.2" ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["curve"] },
      { at: 600, do: "draw", series: ["lr0.05"] },
      { at: 1400, do: "draw", series: ["lr0.2"] },
      { at: 2200, do: "draw", series: ["lr0.9"] },
      { at: 3000, do: "mark", id: "stable" },
      { at: 3400, do: "callout", id: "stable" },
      { at: 4000, do: "mark", id: "slow" },
      { at: 4400, do: "callout", id: "slow" },
      { at: 5000, do: "mark", id: "bounce" },
      { at: 5400, do: "callout", id: "bounce" },
      { at: 6000, do: "inset" },
    ],
    prepare: function (data) {
      var colors = { "lr0.05": "#8A93A6", "lr0.2": "#16A34A", "lr0.9": "#DC2626" };
      var marks = [
        {
          type: "line",
          id: "curve",
          label: "y = x²",
          color: "#4F46E5",
          points: data.curve,
        },
      ];
      Object.keys(colors).forEach(function (key) {
        marks.push({
          type: "point",
          id: key,
          label: key.replace("lr", "lr="),
          color: colors[key],
          size: 4.5,
          points: data.runs[key],
        });
      });
      return { marks: marks };
    },
  });
})();
