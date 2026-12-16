/* Figure 13-2 The zero-probability problem and add-one smoothing (2D).
   Data comes from chart_data() in labs/10_ngram.py: the same counts and the same smoothing formula.
   Teaching point: smoothing gives unseen combinations a nonzero probability, at the cost of lowering
   the probability of combinations it has seen. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("ngram-smoothing", {
    dim: "2d",
    data: "ngram-smoothing",
    title: "Add-one smoothing: give unseen combinations a nonzero probability",
    axes: {
      x: { label: "Candidate word (after 'like')", min: -0.5, max: 3.5, ticks: 5,
        marks: [{ at: 0, text: "eating" }, { at: 1, text: "apples" }, { at: 2, text: "bananas" }, { at: 3, text: "pears" }] },
      y: { label: "Probability", min: 0, max: 0.75, ticks: 5 },
    },
    teaching:
      "'eating' is pushed from 0.6667 down to 0.3333, and 'pears' rises from 0 to 0.1111 — smoothing trades probability on seen combinations for full coverage",
    annotations: [
      {
        id: "pressed",
        at: { series: "raw", index: 0 },
        label: "Raw: 2/3 = 0.6667",
        tone: "ok",
      },
      {
        id: "zero",
        at: { series: "add-one", index: 3 },
        label: "After add-one smoothing: 0 → 1/9 = 0.1111, no longer zero probability",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Four candidate words: before and after smoothing (denominator 3 + 6 = 9)",
      items: function (data) {
        var items = [];
        data.smoothing.candidates.forEach(function (word, index) {
          items.push({
            label: word + " · raw",
            value: data.smoothing.raw[index],
            display: String(data.smoothing.raw[index]),
          });
          items.push({
            label: word + " · add-one",
            value: data.smoothing.add_one[index],
            display: String(data.smoothing.add_one[index]),
            tone: "ok",
          });
        });
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["raw"] },
      { at: 800, do: "mark", id: "pressed" },
      { at: 1200, do: "callout", id: "pressed" },
      { at: 1800, do: "draw", series: ["add-one"] },
      { at: 2600, do: "mark", id: "zero" },
      { at: 3000, do: "callout", id: "zero" },
      { at: 3600, do: "inset" },
    ],
    prepare: function (data) {
      var words = data.smoothing.candidates;
      return {
        marks: [
          {
            type: "bar",
            id: "raw",
            label: "Raw probability",
            color: "#8A93A6",
            points: words.map(function (word, index) {
              return [index - 0.16, data.smoothing.raw[index], "", 0.28];
            }),
          },
          {
            type: "bar",
            id: "add-one",
            label: "Add-one smoothed",
            color: "#4F46E5",
            points: words.map(function (word, index) {
              return [index + 0.16, data.smoothing.add_one[index], "", 0.28];
            }),
          },
        ],
      };
    },
  });
})();
