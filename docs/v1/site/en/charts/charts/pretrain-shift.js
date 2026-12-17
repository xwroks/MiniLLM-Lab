/* Figure 22-2 Pretraining's self-supervised signal: shift the input left by one position (2D sequence table).
   Data comes from the label rule in llm_lab/data/prepare.py and the repository tokenizer's real
   tokenization of "I love artificial intelligence.".
   Teaching point: the input is x[:-1] and the labels are x[1:] — each input token predicts the token
   in the next column. Do not connect token ids with a line: ids are discrete indices, and a line
   would suggest a trend that does not exist. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("pretrain-shift", {
    dim: "2d",
    hideOrigin: true,
    data: "pretrain-shift",
    title: "Self-supervised: shift the same sentence left by one position",
    axes: {
      x: { label: "Position", min: 0, max: 4, ticks: 4,
        marks: [
          { at: 0.5, text: "0" }, { at: 1.5, text: "1" },
          { at: 2.5, text: "2" }, { at: 3.5, text: "3" },
        ] },
      y: { label: "Sequence", min: 0, max: 2, ticks: 2,
        marks: [
          { at: 1.5, text: "Input x[:-1]" },
          { at: 0.5, text: "Labels x[1:]" },
        ] },
    },
    teaching:
      "In the same column, the input token and the label token form an adjacent pair: input 76 pairs with label 4937, input 4937 pairs with label 5194, and so on — the labels are the whole sequence shifted left by one position",
    annotations: [
      {
        id: "input",
        at: { series: "anchors", index: 0 },
        label: "Input position 0 is 76 ('I')",
        tone: "default",
      },
      {
        id: "target",
        at: { series: "anchors", index: 1 },
        label: "The label at the same position is 4937 ('love') — the next token",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Real tokenization of the original sentence 'I love artificial intelligence.'",
      items: function (data) {
        return data.tokens.map(function (token, index) {
          return {
            label: "Position " + index,
            value: (index + 1) / data.tokens.length,
            display: token + " = " + data.input_ids[index],
            tone: "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["table"] },
      { at: 900, do: "mark", id: "input" },
      { at: 1300, do: "callout", id: "input" },
      { at: 1900, do: "mark", id: "target" },
      { at: 2300, do: "callout", id: "target" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      var inputLabels = data.x.map(function (value) { return String(value); });
      var targetLabels = data.y.map(function (value) { return String(value); });
      return {
        marks: [
          {
            type: "cells",
            id: "table",
            label: "Token IDs",
            color: "#4F46E5",
            rows: ["Input x[:-1]", "Labels x[1:]"],
            cols: ["0", "1", "2", "3"],
            values: [data.x, data.y],
            labels: [inputLabels, targetLabels],
            /* The two rows are categories (input vs. label), not magnitudes; use two neutral
               background shades. */
            cellColors: [
              ["#EEF2FF", "#EEF2FF", "#EEF2FF", "#EEF2FF"],
              ["#F0FDF4", "#F0FDF4", "#F0FDF4", "#F0FDF4"],
            ],
          },
          {
            type: "point",
            id: "anchors",
            hideLegend: true,
            color: "#DC2626",
            size: 3,
            points: [[0.15, 1.5], [0.15, 0.5]],
          },
        ],
      };
    },
  });
})();
