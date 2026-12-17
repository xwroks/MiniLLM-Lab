/* Figure 37-1 Sliding-window attention (2D heatmap).
   Data comes from chart_data() in labs/21_sparse_attention.py: the same sliding-window mask.
   Teaching point: with window w=3 each query attends only to itself and the 2 previous positions
   (3 allowed cells per row), so the attention matrix becomes a diagonal band.
   The cost inset uses window w=64, the setting labs/21_sparse_attention.py computes for memory. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("sliding-window", {
    dim: "2d",
    hideOrigin: true,
    data: "sliding-window",
    title: "Sliding window: look only at the most recent w positions",
    axes: {
      x: { label: "Key position", min: 0, max: 8, ticks: 8 },
      y: { label: "Query position", min: 0, max: 8, ticks: 8 },
    },
    teaching:
      "With window w=3, each query attends only to itself and the 2 previous positions (3 allowed cells per row, 21 in this 8×8 matrix), leaving just a diagonal band. The cost inset compares full attention with window w=64, the memory setting used by labs/21_sparse_attention.py",
    annotations: [
      {
        id: "band",
        at: { series: "marks", index: 0 },
        label: "Only cells inside the band carry attention (each row: itself + 2 previous); outside the band is 0 — compute drops from n² to n×w",
        tone: "ok",
      },
      {
        id: "current",
        at: { series: "marks", index: 1 },
        label: "Every position can look at itself (the diagonal)",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "Memory for full attention vs. the window (w=64, fp16, single head)",
      items: function (data) {
        return data.costs.map(function (row) {
          return {
            label: "n=" + row.n,
            value: row.window_mb / row.full_mb,
            display: row.full_mb.toPrecision(2) + " → " + row.window_mb.toPrecision(2) + " MB",
            tone: "ok",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["matrix"] },
      { at: 900, do: "mark", id: "band" },
      { at: 1300, do: "callout", id: "band" },
      { at: 1900, do: "mark", id: "current" },
      { at: 2300, do: "callout", id: "current" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      var rows = [];
      var cols = [];
      for (var i = 0; i < data.seq_len; i += 1) {
        rows.push("q" + i);
        cols.push("k" + i);
      }
      return {
        marks: [
          {
            type: "cells",
            id: "matrix",
            label: "Attention weights",
            color: "#4F46E5",
            rows: rows,
            cols: cols,
            values: data.matrix,
          },
          {
            type: "point",
            id: "marks",
            hideLegend: true,
            color: "#DC2626",
            size: 3,
            /* Center of row r = rows - r - 0.5; pick (row 5, a cell inside the band) and
               (row 3, the diagonal). */
            points: [[4.5, 2.5], [3.5, 4.5]],
          },
        ],
      };
    },
  });
})();
