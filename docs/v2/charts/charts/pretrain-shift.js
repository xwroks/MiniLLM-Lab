/* 图 18-2　预训练的自监督信号：输入左移一位（2D 序列表）。
   数据来自 llm_lab/data/prepare.py 的标签规则与仓库自带 tokenizer 的真实分词。
   教学点：输入是 x[:-1]、标签是 x[1:]——同一列输入 token 预测下一列的 token。
   不用折线连接 token id：id 是离散编号，连线会暗示不存在的趋势。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("pretrain-shift", {
    dim: "2d",
    hideOrigin: true,
    data: "pretrain-shift",
    title: "自监督：把同一句话错开一位",
    axes: {
      x: { label: "位置", min: 0, max: 4, ticks: 4,
        marks: [
          { at: 0.5, text: "0" }, { at: 1.5, text: "1" },
          { at: 2.5, text: "2" }, { at: 3.5, text: "3" },
        ] },
      y: { label: "序列", min: 0, max: 2, ticks: 2,
        marks: [
          { at: 1.5, text: "输入 x[:-1]" },
          { at: 0.5, text: "标签 x[1:]" },
        ] },
    },
    teaching:
      "同一列里，输入 token 和标签 token 是相邻的一对：输入 2225 对应标签 623，输入 623 对应标签 2886……标签整体左移一位",
    annotations: [
      {
        id: "input",
        at: { series: "anchors", index: 0 },
        label: "输入第 0 位是 2225（「人工智能」）",
        tone: "default",
      },
      {
        id: "target",
        at: { series: "anchors", index: 1 },
        label: "同一位置的标签是 623（「将」）——也就是下一个 token",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "原句「人工智能将改变世界。」的真实分词",
      items: function (data) {
        return data.tokens.map(function (token, index) {
          return {
            label: "位置 " + index,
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
            label: "token id",
            color: "#4F46E5",
            rows: ["输入 x[:-1]", "标签 x[1:]"],
            cols: ["0", "1", "2", "3"],
            values: [data.x, data.y],
            labels: [inputLabels, targetLabels],
            /* 两行是「输入/标签」的分类，不是大小；用两块中性底色。 */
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
