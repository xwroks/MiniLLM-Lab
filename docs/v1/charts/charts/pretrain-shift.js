/* 图 18-2　预训练的自监督信号：输入左移一位（2D）。
   数据来自 llm_lab/data/prepare.py 的标签规则与仓库自带 tokenizer 的真实分词。
   教学点：同一个序列，输入是 x[:-1]、标签是 x[1:]——下一个词预测的全部秘密。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("pretrain-shift", {
    dim: "2d",
    data: "pretrain-shift",
    title: "自监督：把同一句话错开一位",
    axes: {
      x: { label: "位置", min: 0, max: 5, ticks: 5 },
      y: { label: "token id", min: 0, max: 3200, ticks: 5 },
    },
    teaching:
      "输入 2225 → 623 → 2886 → 1950，标签整体左移一位：每个位置都在预测下一个 token",
    annotations: [
      {
        id: "input",
        at: { series: "x", index: 0 },
        label: "输入第 0 位是 2225",
        tone: "default",
      },
      {
        id: "target",
        at: { series: "y", index: 0 },
        label: "同一位置的标签是 623——也就是下一个 token",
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
            value: data.input_ids[index] / 3200,
            display: token + " = " + data.input_ids[index],
            tone: "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["x", "y"] },
      { at: 900, do: "mark", id: "input" },
      { at: 1300, do: "callout", id: "input" },
      { at: 1900, do: "mark", id: "target" },
      { at: 2300, do: "callout", id: "target" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "line",
            id: "x",
            label: "输入 x[:-1]",
            color: "#4F46E5",
            points: data.x.map(function (value, index) {
              return [index, value];
            }),
          },
          {
            type: "line",
            id: "y",
            label: "标签 x[1:]",
            color: "#16A34A",
            points: data.y.map(function (value, index) {
              return [index, value];
            }),
          },
        ],
      };
    },
  });
})();
