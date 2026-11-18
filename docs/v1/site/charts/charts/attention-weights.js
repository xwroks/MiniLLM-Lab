/* 图 14-1　「它」把注意力分给谁（2D）。
   数据来自 labs/13_attention.py 的 chart_data()：同一行真实权重。
   教学点：softmax 把一行分数压成和为 1 的权重；训练前是随机分配的。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("attention-weights", {
    dim: "2d",
    data: "attention-weights",
    title: "「它」把注意力分给了哪些词",
    axes: {
      x: { label: "句子里的词", min: 0, max: 7, ticks: 7,
        marks: [{ at: 0.5, text: "猫" }, { at: 1.5, text: "坐" }, { at: 2.5, text: "在" }, { at: 3.5, text: "垫" }, { at: 4.5, text: "它" }, { at: 5.5, text: "很" }, { at: 6.5, text: "软" }] },
      y: { label: "权重", min: 0, max: 1.05, ticks: 5 },
    },
    teaching:
      "「它」这一行的权重之和为 1；随机初始化碰巧把 0.973 压在「垫」上——训练后才会稳定偏向「猫」",
    annotations: [
      {
        id: "max",
        at: { series: "weights", index: 3 },
        label: "随机初始化时 0.973 压在「垫」上，「猫」反而几乎为 0",
        tone: "warn",
      },
      {
        id: "self",
        at: { series: "weights", index: 4 },
        label: "「它」也可以关注自己；权重总和恒为 1",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "这一行的权重分布（和为 1）",
      items: function (data) {
        return data.words.map(function (word, index) {
          return {
            label: word,
            value: data.its_weights[index],
            display: data.its_weights[index].toFixed(3),
            tone: index === data.its_index ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["weights"] },
      { at: 800, do: "mark", id: "max" },
      { at: 1200, do: "callout", id: "max" },
      { at: 1800, do: "mark", id: "self" },
      { at: 2200, do: "callout", id: "self" },
      { at: 2800, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "weights",
            label: "「它」的注意力权重",
            color: "#4F46E5",
            points: data.its_weights.map(function (value, index) {
              return [index + 0.5, value, "", 0.62];
            }),
          },
        ],
      };
    },
  });
})();
