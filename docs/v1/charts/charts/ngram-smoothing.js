/* 图 13-2　零概率问题与加一平滑（2D）。
   数据来自 labs/10_ngram.py 的 chart_data()：同一份计数、同一个平滑公式。
   教学点：平滑让没见过的组合也有非零概率，代价是压低了见过的组合。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("ngram-smoothing", {
    dim: "2d",
    data: "ngram-smoothing",
    title: "加一平滑：给没见过的组合一个非零概率",
    axes: {
      x: { label: "候选词（喜欢 之后）", min: -0.5, max: 3.5, ticks: 5,
        marks: [{ at: 0, text: "吃" }, { at: 1, text: "苹果" }, { at: 2, text: "香蕉" }, { at: 3, text: "梨" }] },
      y: { label: "概率", min: 0, max: 0.75, ticks: 5 },
    },
    teaching:
      "「吃」从 0.6667 被压到 0.3333，「梨」从 0 涨到 0.1111——平滑用见过组合的概率换来了全覆盖",
    annotations: [
      {
        id: "pressed",
        at: { series: "raw", index: 0 },
        label: "原始：2/3 = 0.6667",
        tone: "ok",
      },
      {
        id: "zero",
        at: { series: "add-one", index: 3 },
        label: "加一平滑后：0 → 1/9 = 0.1111，不再是零概率",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "候选 4 个词：平滑前后（分母 3 + 6 = 9）",
      items: function (data) {
        var items = [];
        data.smoothing.candidates.forEach(function (word, index) {
          items.push({
            label: word + " · 原始",
            value: data.smoothing.raw[index],
            display: String(data.smoothing.raw[index]),
          });
          items.push({
            label: word + " · 加一",
            value: data.smoothing.add_one[index],
            display: String(data.smoothing.add_one[index]),
            tone: "ok",
          });
        });
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["raw"] },
      { at: 800, do: "mark", id: "pressed" },
      { at: 1200, do: "callout", id: "pressed" },
      { at: 1800, do: "draw", series: ["add-one"] },
      { at: 2600, do: "mark", id: "zero" },
      { at: 3000, do: "callout", id: "zero" },
      { at: 3600, do: "inset" },
    ],
    prepare: function (data) {
      var words = data.smoothing.candidates;
      return {
        marks: [
          {
            type: "bar",
            id: "raw",
            label: "原始概率",
            color: "#8A93A6",
            points: words.map(function (word, index) {
              return [index - 0.16, data.smoothing.raw[index], "", 0.28];
            }),
          },
          {
            type: "bar",
            id: "add-one",
            label: "加一平滑",
            color: "#4F46E5",
            points: words.map(function (word, index) {
              return [index + 0.16, data.smoothing.add_one[index], "", 0.28];
            }),
          },
        ],
      };
    },
  });
})();
