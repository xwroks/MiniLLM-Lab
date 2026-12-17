/* Figure 17-2 The 'it' row of attention weights (2D dot plot).
   Data comes from chart_data() in labs/13_attention.py: the real weights for this row.
   Teaching point: softmax compresses a row of scores into weights summing to 1; with random
   initialization 0.973 concentrates on 'mat', and the other 6 words are all small. A horizontal
   dot plot instead of vertical bars keeps 0.973 from flattening the rest into an invisible line
   on the baseline. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("attention-weights", {
    dim: "2d",
    data: "attention-weights",
    title: "Attention weights for the 'it' row (random initialization)",
    axes: {
      x: { label: "Weight (0–1)", min: 0, max: 1.05, ticks: 6 },
      y: { label: "Word in the sentence", min: 0, max: 7, ticks: 7,
        marks: [{ at: 6.5, text: "cat" }, { at: 5.5, text: "sat" }, { at: 4.5, text: "on" }, { at: 3.5, text: "mat" }, { at: 2.5, text: "it" }, { at: 1.5, text: "was" }, { at: 0.5, text: "soft" }] },
    },
    teaching:
      "The x-axis is weight: 0.973 lands on 'mat', and the other 6 words total about 0.027. Each point shows its value directly, so the linear scale does not flatten small values onto the baseline; this is random initialization, not meaning.",
    annotations: [
      {
        id: "max",
        at: { series: "weights", index: 3 },
        label: "Under random initialization, 0.973 sits on 'mat' and 'cat' is nearly 0",
        tone: "warn",
      },
      {
        id: "self",
        at: { series: "weights", index: 4 },
        label: "'it' can also attend to itself; the weights always sum to 1",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Weight distribution for this row (sums to 1)",
      items: function (data) {
        return data.words.map(function (word, index) {
          return {
            label: word,
            value: data.its_weights[index],
            display: data.its_weights[index].toFixed(4),
            tone: index === data.its_index ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["weights"] },
      { at: 800, do: "mark", id: "max" },
      { at: 1200, do: "callout", id: "max" },
      { at: 1800, do: "mark", id: "self" },
      { at: 2200, do: "callout", id: "self" },
      { at: 2800, do: "inset" },
    ],
    prepare: function (data) {
      var marks = [];
      /* One horizontal stem from 0 to each weight; the value dots share one blue.
         The dot plot does not depend on bar height, so 0.000007 and 0.973 both fit
         on the same linear axis. */
      data.words.forEach(function (word, index) {
        marks.push({
          type: "line",
          id: "stem-" + index,
          hideLegend: true,
          color: "#94A3B8",
          points: [[0, 6.5 - index], [data.its_weights[index], 6.5 - index]],
        });
      });
      marks.push({
        type: "point",
        id: "weights",
        label: "Attention weights of 'it'",
        color: "#4F46E5",
        size: 5,
        points: data.words.map(function (word, index) {
          return [data.its_weights[index], 6.5 - index, data.its_weights[index].toFixed(3)];
        }),
      });
      return { marks: marks };
    },
  });
})();
