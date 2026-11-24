/* 图 14-6　两个头的真实注意力分布（2D 热力图）。
   数据来自 labs/19_multihead_attention.py 的 chart_data()：2 个头 × 4 个位置的权重。
   教学点：同一句话、同一个位置，不同头可以把权重分给不同 key；实验偏好是人为注入的。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("multihead-weights", {
    dim: "2d",
    hideOrigin: true,
    data: "multihead-weights",
    title: "两个头：同一句话，不同的注意力分布",
    axes: {
      x: { label: "key（被关注的词）", min: 0, max: 4, ticks: 4,
        marks: [{ at: 0.5, text: "它" }, { at: 1.5, text: "太" }, { at: 2.5, text: "累" }, { at: 3.5, text: "了" }] },
      y: { label: "query（头 × 序列位置）", min: 0, max: 8, ticks: 8,
        marks: [
          { at: 7.5, text: "头0·它" }, { at: 6.5, text: "头0·太" },
          { at: 5.5, text: "头0·累" }, { at: 4.5, text: "头0·了" },
          { at: 3.5, text: "头1·它" }, { at: 2.5, text: "头1·太" },
          { at: 1.5, text: "头1·累" }, { at: 0.5, text: "头1·了" },
        ] },
    },
    teaching:
      "每一行都是一个 query 分给 4 个 key 的权重，行和为 1。头 0 多数位置看前一个词，但「累」这一行分了 0.686 给「太」、0.314 给「了」；头 1 每行都约 0.969 看句首「它」。",
    annotations: [
      {
        id: "head0",
        at: { series: "anchors", index: 0 },
        label: "头 0 的「累」：0.686 给「太」、0.314 给「了」——并不总是只看前一个词",
        tone: "warn",
      },
      {
        id: "head1",
        at: { series: "anchors", index: 1 },
        label: "头 1 的每个位置都约 0.969 看「它」；这是实验注入的偏好，未训练",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "「累」这一行：两个头各分给谁",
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
          rowLabels.push(head.name + "·" + data.tokens[index]);
          values.push(row);
          labels.push(row.map(function (value) {
            if (value >= 0.995) { return "1.00"; }
            if (value < 0.005) { return "≈0"; }
            return value.toFixed(2);
          }));
        });
      });
      /* 单色相蓝色梯度：浅 = 小，深 = 大；零值单独灰底。
         不让自动色相从蓝扫到红——那会把「大小」误读成两种类别。 */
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
            label: "注意力权重",
            color: "#4F46E5",
            rows: rowLabels,
            cols: data.tokens,
            values: values,
            labels: labels,
            cellColors: cellColors,
          },
          {
            /* 注解锚点 = 格子中心；行 r 的 y = 8 - r - 0.5。 */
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
