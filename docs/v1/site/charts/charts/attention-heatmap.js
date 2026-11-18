/* 图 14-2　注意力权重矩阵（2D 热力图）。
   数据来自 labs/13_attention.py 的 chart_data()：7×7 真实权重。
   教学点：每一行是一个 query 分给所有 key 的权重，行和为 1。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("attention-heatmap", {
    dim: "2d",
    data: "attention-heatmap",
    title: "注意力权重矩阵：行是 query，列是 key",
    axes: {
      x: { label: "key（被关注的词）", min: 0, max: 7, ticks: 7 },
      y: { label: "query（当前处理的词）", min: 0, max: 7, ticks: 7 },
    },
    teaching:
      "每一行权重之和都是 1；这是随机初始化的权重，训练后「它」才会更关注「猫」",
    annotations: [
      {
        id: "row",
        at: { series: "marks", index: 0 },
        label: "左上角是「猫」看「猫」自己",
        tone: "default",
      },
      {
        id: "its",
        at: { series: "marks", index: 1 },
        label: "「它」那一行（第 5 行）摊给了所有词——还没训练",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "「它」对每个词的关注度",
      items: function (data) {
        return data.words.map(function (word, index) {
          return {
            label: "对「" + word + "」",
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
            label: "注意力权重",
            color: "#4F46E5",
            rows: data.words,
            cols: data.words,
            values: data.matrix,
          },
          {
            /* 注解的锚点：cell 的中心坐标（行 r 的中心 = rows - r - 0.5）。 */
            type: "point",
            id: "marks",
            hideLegend: true,
            color: "#DC2626",
            size: 3,
            points: [[0.5, 6.5], [0.5, 2.5]],
          },
        ],
      };
    },
  });
})();
