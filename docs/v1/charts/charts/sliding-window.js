/* 图 32-1　滑动窗口注意力（2D 热力图）。
   数据来自 labs/21_sparse_attention.py 的 chart_data()：同一个滑动窗口掩码。
   教学点：每个位置只看前面 w 个位置，注意力矩阵变成一条带。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("sliding-window", {
    dim: "2d",
    hideOrigin: true,
    data: "sliding-window",
    title: "滑动窗口：只看最近 w 个位置",
    axes: {
      x: { label: "key 位置", min: 0, max: 8, ticks: 8 },
      y: { label: "query 位置", min: 0, max: 8, ticks: 8 },
    },
    teaching:
      "窗口 w=3 时，每个位置只和前面 3 个位置算注意力，矩阵里只剩一条斜带",
    annotations: [
      {
        id: "band",
        at: { series: "marks", index: 0 },
        label: "斜带以内才算注意力，带外是 0——计算量从 n² 降到 n×w",
        tone: "ok",
      },
      {
        id: "current",
        at: { series: "marks", index: 1 },
        label: "每个位置都能看自己（对角线）",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "完整注意力 vs 窗口的显存（fp16，单头）",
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
            label: "窗口内的注意力权重",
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
            /* 行 r 的中心 = rows - r - 0.5；取 (第 5 行, 带内一格) 与 (第 3 行, 对角线)。 */
            points: [[4.5, 2.5], [3.5, 4.5]],
          },
        ],
      };
    },
  });
})();
