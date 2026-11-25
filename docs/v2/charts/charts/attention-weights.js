/* 图 16-2　「它」这一行的注意力权重（2D 点图）。
   数据来自 labs/13_attention.py 的 chart_data()：同一行真实权重。
   教学点：softmax 把一行分数压成和为 1 的权重；随机初始化时 0.973 集中在「垫」，
   其余 6 个词都很小。用横向点图而不是竖柱，是为了避免 0.973 把其余值压成看不见的贴地线。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("attention-weights", {
    dim: "2d",
    data: "attention-weights",
    title: "「它」这一行的注意力权重（随机初始化）",
    axes: {
      x: { label: "权重（0–1）", min: 0, max: 1.05, ticks: 6 },
      y: { label: "句子里的词", min: 0, max: 7, ticks: 7,
        marks: [{ at: 6.5, text: "猫" }, { at: 5.5, text: "坐" }, { at: 4.5, text: "在" }, { at: 3.5, text: "垫" }, { at: 2.5, text: "它" }, { at: 1.5, text: "很" }, { at: 0.5, text: "软" }] },
    },
    teaching:
      "横轴是权重：0.973 落在「垫」，其余 6 个词合计约 0.027。每个点旁边直接写数值，避免线性坐标把小数压成贴地线；随机初始化，不是语义。",
    annotations: [
      {
        id: "max",
        at: { series: "weights", index: 3 },
        label: "随机初始化时 0.973 压在「垫」上，「猫」几乎为 0",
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
            display: data.its_weights[index].toFixed(4),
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
      var marks = [];
      /* 每一行一条从 0 到该权重的水平茎线；数值点用统一蓝色。
         点图不依赖柱高，所以 0.000007 与 0.973 都能被同一个线性轴容纳。 */
      data.words.forEach(function (word, index) {
        marks.push({
          type: "line",
          id: "stem-" + index,
          hideLegend: true,
          color: "#94A3B8",
          points: [[0, 6.5 - index], [data.its_weights[index], 6.5 - index]],
        });
      });
      marks.push({
        type: "point",
        id: "weights",
        label: "「它」的注意力权重",
        color: "#4F46E5",
        size: 5,
        points: data.words.map(function (word, index) {
          return [data.its_weights[index], 6.5 - index, data.its_weights[index].toFixed(3)];
        }),
      });
      return { marks: marks };
    },
  });
})();
