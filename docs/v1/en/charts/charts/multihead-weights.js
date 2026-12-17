/* Figure 17-6 The real attention distributions of two heads (2D heatmap).
   Data comes from chart_data() in labs/19_multihead_attention.py: weights for 2 heads × 4 positions.
   Teaching point: for the same sentence and the same position, different heads can give their weight
   to different keys; the preference in this experiment is injected by hand. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("multihead-weights", {
    dim: "2d",
    hideOrigin: true,
    data: "multihead-weights",
    title: "Two heads: same sentence, different attention distributions",
    axes: {
      x: { label: "key (word being attended to)", min: 0, max: 4, ticks: 4,
        marks: [{ at: 0.5, text: "it" }, { at: 1.5, text: "is" }, { at: 2.5, text: "so" }, { at: 3.5, text: "tired" }] },
      y: { label: "query (head × sequence position)", min: 0, max: 8, ticks: 8,
        marks: [
          { at: 7.5, text: "Head 0 · it" }, { at: 6.5, text: "Head 0 · is" },
          { at: 5.5, text: "Head 0 · so" }, { at: 4.5, text: "Head 0 · tired" },
          { at: 3.5, text: "Head 1 · it" }, { at: 2.5, text: "Head 1 · is" },
          { at: 1.5, text: "Head 1 · so" }, { at: 0.5, text: "Head 1 · tired" },
        ] },
    },
    teaching:
      "Each row holds the weights one query gives to the 4 keys, and each row sums to 1. Head 0 mostly attends to the previous word, but its 'so' row gives 0.686 to 'is' and 0.314 to 'tired'; Head 1 sends about 0.969 to the first word 'it' in every row.",
    annotations: [
      {
        id: "head0",
        at: { series: "anchors", index: 0 },
        label: "Head 0's 'so' row: 0.686 to 'is', 0.314 to 'tired' — it does not always look only at the previous word",
        tone: "warn",
      },
      {
        id: "head1",
        at: { series: "anchors", index: 1 },
        label: "Every Head 1 position sends about 0.969 to 'it'; this is an injected preference, not trained",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "The 'so' row: where each head sends its weight",
      items: function (data) {
        var items = [];
        data.heads.forEach(function (head) {
          head.matrix[2].forEach(function (value, index) {
            items.push({
              label: head.name + " → " + data.tokens[index],
              value: value,
              display: value.toFixed(3),
            });
          });
        });
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["pattern"] },
      { at: 1000, do: "mark", id: "head0" },
      { at: 1400, do: "callout", id: "head0" },
      { at: 2200, do: "mark", id: "head1" },
      { at: 2600, do: "callout", id: "head1" },
      { at: 3400, do: "inset" },
    ],
    prepare: function (data) {
      var rowLabels = [];
      var values = [];
      var labels = [];
      data.heads.forEach(function (head) {
        head.matrix.forEach(function (row, index) {
          rowLabels.push(head.name + " · " + data.tokens[index]);
          values.push(row);
          labels.push(row.map(function (value) {
            if (value >= 0.995) { return "1.00"; }
            if (value < 0.005) { return "≈0"; }
            return value.toFixed(2);
          }));
        });
      });
      /* Single-hue blue gradient: light = small, dark = large; zero values get a separate gray cell.
         Do not let an automatic hue ramp run from blue to red — that would make "magnitude" read
         as two categories. */
      var cellColors = values.map(function (row) {
        return row.map(function (value) {
          if (value < 0.001) { return "#EDF0F5"; }
          if (value < 0.05) { return "#E0E7FF"; }
          if (value < 0.2) { return "#C7D2FE"; }
          if (value < 0.5) { return "#A5B4FC"; }
          if (value < 0.8) { return "#6366F1"; }
          if (value < 0.95) { return "#4F46E5"; }
          return "#4338CA";
        });
      });
      return {
        marks: [
          {
            type: "cells",
            id: "pattern",
            label: "Attention weights",
            color: "#4F46E5",
            rows: rowLabels,
            cols: data.tokens,
            values: values,
            labels: labels,
            cellColors: cellColors,
          },
          {
            /* Annotation anchor = cell center; row r has y = 8 - r - 0.5. */
            type: "point",
            id: "anchors",
            hideLegend: true,
            color: "#DC2626",
            size: 3,
            points: [[1.15, 5.5], [0.15, 2.5]],
          },
        ],
      };
    },
  });
})();
