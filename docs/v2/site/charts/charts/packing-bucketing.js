/* 图 21-3　长度分桶把 padding 浪费压下来（2D）。
   数据来自 labs/34_data_pipeline.py 的 chart_data()：同一份数据、同一个 padding_ratio。
   教学点：随机取样每组都要补到最长，按长度分桶后浪费大幅下降。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("packing-bucketing", {
    dim: "2d",
    data: "packing-bucketing",
    title: "随机取样 vs 长度分桶",
    axes: {
      x: { label: "取样方式", min: 0, max: 2, ticks: 2,
        marks: [{ at: 0.5, text: "随机" }, { at: 1.5, text: "分桶" }] },
      y: { label: "padding 占槽位比例", min: 0, max: 1, ticks: 5 },
    },
    teaching:
      "随机取样 padding 约 40.6%，按长度分桶后降到 5.15%——同样的数据，少补一大截",
    annotations: [
      {
        id: "random",
        at: { series: "ratio", index: 0 },
        label: "随机：每组都补到组内最长，浪费大",
        tone: "warn",
      },
      {
        id: "bucket",
        at: { series: "ratio", index: 1 },
        label: "分桶：长度相近的排在一起，补得少",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "同一条数据，两种取样方式",
      items: function (data) {
        return [
          {
            label: "随机取样 padding",
            value: data.random_ratio,
            display: (data.random_ratio * 100).toFixed(1) + "%",
            tone: "warn",
          },
          {
            label: "分桶后 padding",
            value: data.bucket_ratio,
            display: (data.bucket_ratio * 100).toFixed(1) + "%",
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["ratio"] },
      { at: 800, do: "mark", id: "random" },
      { at: 1200, do: "callout", id: "random" },
      { at: 1800, do: "mark", id: "bucket" },
      { at: 2200, do: "callout", id: "bucket" },
      { at: 2800, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "ratio",
            label: "padding 比例",
            color: "#4F46E5",
            points: [
              [0.5, data.random_ratio, "", 0.6],
              [1.5, data.bucket_ratio, "", 0.6],
            ],
          },
        ],
      };
    },
  });
})();
