/* Figure 17-3 Attention weight matrix (2D heatmap).
   Data comes from chart_data() in labs/13_attention.py: real 7×7 weights.
   Teaching point: each row is one query's weights over all keys and sums to 1;
   this is random initialization, not meaning. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("attention-heatmap", {
    dim: "2d",
    hideOrigin: true,
    data: "attention-heatmap",
    title: "Attention weight matrix: rows are queries, columns are keys",
    axes: {
      x: { label: "key (word being attended to)", min: 0, max: 7, ticks: 7,
        marks: [
          { at: 0.5, text: "cat" }, { at: 1.5, text: "sat" }, { at: 2.5, text: "on" },
          { at: 3.5, text: "mat" }, { at: 4.5, text: "it" }, { at: 5.5, text: "was" },
          { at: 6.5, text: "soft" },
        ] },
      y: { label: "query (word being processed)", min: 0, max: 7, ticks: 7,
        marks: [
          { at: 6.5, text: "cat" }, { at: 5.5, text: "sat" }, { at: 4.5, text: "on" },
          { at: 3.5, text: "mat" }, { at: 2.5, text: "it" }, { at: 1.5, text: "was" },
          { at: 0.5, text: "soft" },
        ] },
    },
    teaching:
      "Each row's weights sum to 1; these are random initial weights. Training may learn more useful allocations, but there is no guarantee the model will prefer 'cat'",
    annotations: [
      {
        id: "row",
        at: { series: "marks", index: 0 },
        label: "Top-left corner: 'cat' looking at 'cat' itself",
        tone: "default",
      },
      {
        id: "its",
        at: { series: "marks", index: 1 },
        label: "The 'it' row (row 5): random weight 0.973 lands on 'mat' — untrained, so it does not imply meaning",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "How much 'it' attends to each word",
      items: function (data) {
        return data.words.map(function (word, index) {
          return {
            label: "weight on '" + word + "'",
            value: data.its_weights[index],
            display: data.its_weights[index].toFixed(3),
            tone: index === data.its_index ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["matrix"] },
      { at: 900, do: "mark", id: "row" },
      { at: 1300, do: "callout", id: "row" },
      { at: 1900, do: "mark", id: "its" },
      { at: 2300, do: "callout", id: "its" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "cells",
            id: "matrix",
            label: "Attention weights",
            color: "#4F46E5",
            rows: data.words,
            cols: data.words,
            values: data.matrix,
          },
          {
            /* Annotation anchors: cell centers (row r center = rows - r - 0.5). */
            type: "point",
            id: "marks",
            hideLegend: true,
            color: "#DC2626",
            size: 3,
            points: [[0.5, 6.5], [3.5, 2.5]],
          },
        ],
      };
    },
  });
})();
