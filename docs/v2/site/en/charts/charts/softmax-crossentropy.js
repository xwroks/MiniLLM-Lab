/* Figure 6-1 Logits → probabilities → cross-entropy (2D).
   Data comes from chart_data() in labs/18_softmax.py: softmax outputs for the same set of logits.
   Teaching point: softmax compresses logits into probabilities summing to 1; cross-entropy looks only
   at the probability of the correct class. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("softmax-crossentropy", {
    dim: "2d",
    data: "softmax-crossentropy",
    title: "Logits → probabilities → cross-entropy",
    axes: {
      x: { label: "Vocabulary index (0 = apple)", min: -0.5, max: 3.5, ticks: 5,
        marks: [{ at: 0, text: "apple" }, { at: 1, text: "banana" }, { at: 2, text: "watermelon" }, { at: 3, text: "rock" }] },
      y: { label: "Softmax probability", min: 0, max: 0.7, ticks: 5 },
    },
    teaching:
      "When the correct answer gets probability 0.6381, cross-entropy is only 0.4493; the lower the probability, the faster the loss grows",
    annotations: [
      {
        id: "correct",
        at: { series: "prob", index: 0 },
        label: "The correct class gets the highest probability, 0.6381",
        tone: "ok",
      },
      {
        id: "lowest",
        at: { series: "prob", index: 3 },
        label: "The least likely class, 'rock', gets only 0.0318",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Three computations for the same logits",
      items: function (data) {
        var results = [
          { label: "logits (raw scores)", display: data.logits.join(" / "), value: 1.0 },
          {
            label: "softmax probabilities",
            display: data.probs.map(function (p) { return p.toFixed(3); }).join(" / "),
            value: 0.7,
          },
          {
            label: "cross-entropy −log p",
            display: (-Math.log(data.probs[data.target])).toFixed(4),
            value: 0.25,
            tone: "ok",
          },
        ];
        return results;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["prob"] },
      { at: 800, do: "mark", id: "correct" },
      { at: 1200, do: "callout", id: "correct" },
      { at: 1800, do: "mark", id: "lowest" },
      { at: 2200, do: "callout", id: "lowest" },
      { at: 2800, do: "inset" },
    ],
    prepare: function (data) {
      /* [x, y, label, width]: the label goes to the overlay, and the width sets the bar geometry. */
      var points = data.probs.map(function (value, index) {
        return [index, value, data.words[index], 0.6];
      });
      return {
        marks: [
          {
            type: "bar",
            id: "prob",
            label: "Softmax probabilities",
            color: "#4F46E5",
            points: points,
          },
        ],
      };
    },
  });
})();
