/* Figure 9-1 Three losses as a function of the correct-class probability p (2D).
   Data comes from chart_data() in labs/07_loss_function.py.
   Teaching point: confident and wrong is punished hard — cross-entropy explodes as p→0,
   while squared error barely reacts. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("loss-curves", {
    dim: "2d",
    data: "loss-curves",
    title: "Why does being confident and wrong get punished so hard?",
    axes: {
      x: { label: "Probability of the correct class p", min: 0, max: 1, ticks: 6 },
      y: { label: "Loss", min: 0, max: 5, ticks: 6 },
    },
    teaching:
      "Confident and wrong is punished hard: at p=0.01, cross-entropy is 4.61 while MAE is only 0.99 and MSE only 0.98",
    annotations: [
      {
        id: "wrong-confident",
        at: { series: "ce", index: 0 },
        label: "p=0.01 with the answer ranked last: cross-entropy 4.61, squared error only 0.98",
        tone: "warn",
      },
      {
        id: "right-confident",
        at: { series: "ce", index: 89 },
        label: "p=0.9 and correct: cross-entropy drops to 0.11",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Where p comes from: softmax over the logits in the text",
      items: function (data) {
        var example = data.softmax_example;
        return example.probs.map(function (value, index) {
          return {
            label: "Class " + index + (index === example.target ? " (correct)" : ""),
            value: value,
            tone: index === example.target ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["ce"] },
      { at: 600, do: "draw", series: ["mae", "mse"] },
      { at: 1400, do: "mark", id: "wrong-confident" },
      { at: 1800, do: "callout", id: "wrong-confident" },
      { at: 2400, do: "mark", id: "right-confident" },
      { at: 2800, do: "callout", id: "right-confident" },
      { at: 3400, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          { type: "line", id: "ce", label: "Cross-entropy −log p", color: "#DC2626", points: data.ce },
          { type: "line", id: "mae", label: "MAE |1−p|", color: "#D97706", points: data.mae },
          { type: "line", id: "mse", label: "MSE (1−p)²", color: "#3B82F6", points: data.mse },
        ],
      };
    },
  });
})();
