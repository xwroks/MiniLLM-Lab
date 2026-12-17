/* 图 36-1　量化格点与离群值（2D）。
   数据来自 labs/28_quantization.py 的 chart_data()：真实权重量化后的还原值与误差。
   教学点：4bit 只有 16 个可表示值（15 段间隔），离群值把 scale 撑大，普通权重全被压到同一个格点。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("quantize-grid", {
    dim: "2d",
    data: "quantize-grid",
    title: "离群值把 scale 撑大",
    axes: {
      x: { label: "权重序号（离群通道的前 8 个）", min: 0, max: 8, ticks: 8 },
      y: { label: "数值", min: -15, max: 15, ticks: 7 },
    },
    teaching:
      "8bit 有 255 段间隔、4bit 只有 15 段：−12.69 的离群值把 scale 撑到 ±12.7，普通权重被量化到少数几个粗格点上，细节丢失",
    annotations: [
      {
        id: "outlier",
        at: { series: "weight", index: 7 },
        label: "离群值 −12.69：把整行的 scale 撑到最大",
        tone: "warn",
      },
      {
        id: "flat",
        at: { series: "restored", index: 3 },
        label: "4bit 下相邻的普通权重被压到同一格点（如 −5.85 / −2.92），细节就这么丢了",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "各粒度的量化误差",
      items: function (data) {
        return data.rows.map(function (row) {
          return {
            label: row.label,
            value: row.max_error,
            display: "max " + row.max_error.toFixed(3),
            tone: row.bits === 4 ? "warn" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["weight"] },
      { at: 700, do: "mark", id: "outlier" },
      { at: 1100, do: "callout", id: "outlier" },
      { at: 1700, do: "draw", series: ["restored"] },
      { at: 2400, do: "mark", id: "flat" },
      { at: 2800, do: "callout", id: "flat" },
      { at: 3500, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "point",
            id: "weight",
            label: "原始权重",
            color: "#DC2626",
            size: 6,
            points: data.outlier_row.map(function (value, index) {
              return [index + 0.5, value];
            }),
          },
          {
            type: "point",
            id: "restored",
            label: "4bit 量化还原",
            color: "#4F46E5",
            size: 6,
            points: data.restored_row_4bit.map(function (value, index) {
              return [index + 0.5, value];
            }),
          },
        ],
      };
    },
  });
})();
