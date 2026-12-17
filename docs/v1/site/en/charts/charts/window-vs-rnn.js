/* Figure 15-1 The cost of a fixed-length window (2D).
   Data comes from chart_data() in labs/17_ffnn_lm.py: a longer window makes the fc1 input wider.
   Teaching point: a fixed window trades parameters for a longer context, but no matter how long it
   gets, it still cannot see outside the window. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("window-vs-rnn", {
    dim: "2d",
    data: "window-vs-rnn",
    title: "Longer window, wider first layer",
    axes: {
      x: { label: "Context length (how many previous words)", min: 0.5, max: 5.5, ticks: 5 },
      y: { label: "Parameter count", min: 5000, max: 8000, ticks: 4 },
    },
    teaching:
      "As the window grows from 1 to 5, parameter count rises from 5444 to 7492; but no matter how long the window is, it cannot see words outside it",
    annotations: [
      {
        id: "short",
        at: { series: "params", index: 0 },
        label: "Window 1: looks only at the previous word, fewest parameters",
        tone: "default",
      },
      {
        id: "long",
        at: { series: "params", index: 4 },
        label: "Window 5: the first layer's input is 5× wider, and parameters rise from 5444 to 7492",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Parameter count changes with window length",
      items: function (data) {
        var items = [];
        Object.keys(data.params_by_context).forEach(function (key) {
          items.push({
            label: "Window " + key,
            value: data.params_by_context[key] / 7492,
            display: String(data.params_by_context[key]),
            tone: Number(key) === data.default_context ? "ok" : "default",
          });
        });
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["params"] },
      { at: 800, do: "mark", id: "short" },
      { at: 1200, do: "callout", id: "short" },
      { at: 1800, do: "mark", id: "long" },
      { at: 2200, do: "callout", id: "long" },
      { at: 2800, do: "inset" },
    ],
    prepare: function (data) {
      var points = [];
      Object.keys(data.params_by_context).forEach(function (key) {
        points.push([Number(key), data.params_by_context[key], "", 0.5]);
      });
      return {
        marks: [
          {
            type: "point",
            id: "params",
            label: "Total parameters",
            color: "#4F46E5",
            size: 7,
            points: points,
          },
        ],
      };
    },
  });
})();
