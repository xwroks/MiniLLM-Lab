/* 图 14-3　多头各看各的（2D）。
   数据来自 labs/19_multihead_attention.py 的 chart_data()：两个头的逐行熵。
   教学点：头 0 盯前一个词、头 1 盯第一个词，所以同样的位置熵完全不同。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("multihead-weights", {
    dim: "2d",
    data: "multihead-weights",
    title: "两个头，两种关注方式",
    axes: {
      x: { label: "序列位置（它 / 太 / 累 / 了）", min: 0, max: 4, ticks: 5 },
      y: { label: "注意力熵（越大越分散）", min: 0, max: 0.8, ticks: 5 },
    },
    teaching:
      "头 0 的熵大多是 0.0205（只盯前一个词），头 1 恒为 0.1393（永远盯第一个词）——多头允许不同关注模式并存",
    annotations: [
      {
        id: "head0",
        at: { series: "头 0", index: 0 },
        label: "头 0 的熵 0.0205：几乎只盯前一个词",
        tone: "ok",
      },
      {
        id: "head1",
        at: { series: "头 1", index: 0 },
        label: "头 1 恒为 0.1393：永远盯第一个词，但没那么尖锐",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "两个头的注意力分布（第 4 个位置）",
      items: function (data) {
        var items = [];
        data.heads.forEach(function (head) {
          head.matrix[3].forEach(function (value, index) {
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
      { at: 0, do: "draw", series: ["头 0"] },
      { at: 800, do: "draw", series: ["头 1"] },
      { at: 1600, do: "mark", id: "head0" },
      { at: 2000, do: "callout", id: "head0" },
      { at: 2600, do: "mark", id: "head1" },
      { at: 3000, do: "callout", id: "head1" },
      { at: 3600, do: "inset" },
    ],
    prepare: function (data) {
      var colors = { "头 0": "#4F46E5", "头 1": "#D97706" };
      return {
        marks: data.heads.map(function (head) {
          return {
            type: "line",
            id: head.name,
            label: head.name,
            color: colors[head.name],
            points: head.entropy.map(function (value, index) {
              return [index + 0.5, value];
            }),
          };
        }),
      };
    },
  });
})();
