/* Figure 6-2 How temperature affects the softmax distribution (2D).
   Data comes from chart_data() in labs/18_softmax.py: real probabilities at four temperature settings.
   Teaching point: smaller T makes the distribution sharper (more decisive), larger T makes it flatter
   (more diffuse), and entropy changes with it. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("softmax-temperature", {
    dim: "2d",
    data: "softmax-temperature",
    title: "Temperature: from confident to diffuse",
    axes: {
      x: { label: "Temperature T", min: 0, max: 2.1, ticks: 5 },
      y: { label: "Probability", min: 0, max: 1.05, ticks: 6 },
    },
    teaching:
      "At T=0.1, apple takes almost all the probability (entropy 0.0005); at T=2.0, the distribution flattens (entropy 1.2495, upper bound 1.3863)",
    annotations: [
      {
        id: "cold",
        at: { series: "apple", index: 0 },
        label: "T=0.1: almost all the weight goes to apple (entropy 0.0005)",
        tone: "default",
      },
      {
        id: "hot",
        at: { series: "apple", index: 3 },
        label: "T=2.0: apple is down to about 0.45 and the distribution flattens",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Entropy at the four temperatures (upper bound log4 = 1.3863)",
      items: function (data) {
        return data.by_temperature.map(function (row) {
          return {
            label: "T=" + row.t,
            value: row.entropy / data.max_entropy,
            display: row.entropy.toFixed(4),
            tone: row.t >= 2.0 ? "default" : "ok",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["apple", "banana"] },
      { at: 900, do: "draw", series: ["watermelon", "rock"] },
      { at: 1600, do: "mark", id: "cold" },
      { at: 2000, do: "callout", id: "cold" },
      { at: 2600, do: "mark", id: "hot" },
      { at: 3000, do: "callout", id: "hot" },
      { at: 3600, do: "inset" },
    ],
    prepare: function (data) {
      var colors = { apple: "#4F46E5", banana: "#16A34A", watermelon: "#D97706", rock: "#DC2626" };
      var names = Object.keys(colors);
      return {
        marks: names.map(function (word) {
          return {
            type: "line",
            id: word,
            label: word,
            color: colors[word],
            points: data.curves[word],
          };
        }),
      };
    },
  });
})();
