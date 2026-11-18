/* 图 2-2　从词表编号到 one-hot 再到稠密向量（3D）。
   数据来自 labs/01_vector.py 的 chart_data()。
   教学点：one-hot 把词钉在坐标轴上、彼此等距；稠密向量才带语义方向。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("vector-evolution", {
    dim: "3d",
    data: "vector-evolution",
    title: "从编号到 one-hot 再到稠密向量",
    axes: {
      x: { label: "维度 1", min: -0.1, max: 1.05 },
      y: { label: "维度 2", min: -0.1, max: 1.05 },
      z: { label: "维度 3", min: -0.1, max: 1.05 },
    },
    teaching:
      "one-hot 的三个向量两两正交、距离相等——它只表示「是谁」；稠密向量才让猫和老虎靠近",
    annotations: [
      {
        id: "onehot",
        at: { series: "one-hot", index: 0 },
        label: "one-hot：每个词占一根轴，彼此毫无关系",
        tone: "warn",
      },
      {
        id: "dense",
        at: { series: "dense", index: 2 },
        label: "稠密向量：金鱼在「水生」方向，和猫拉开距离",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "同一个词在两种表示下的坐标",
      items: function (data) {
        return [
          {
            label: "猫 · one-hot",
            display: data.one_hot[0].vector.join(", "),
            value: 1.0,
            tone: "warn",
          },
          {
            label: "猫 · 稠密（前 3 维）",
            display: data.dense[0].vector.join(", "),
            value: 0.25,
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["one-hot"] },
      { at: 900, do: "mark", id: "onehot" },
      { at: 1300, do: "callout", id: "onehot" },
      { at: 1900, do: "draw", series: ["dense"] },
      { at: 2700, do: "mark", id: "dense" },
      { at: 3100, do: "callout", id: "dense" },
      { at: 3700, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "point3",
            id: "one-hot",
            label: "one-hot 向量",
            color: "#8A93A6",
            size: 0.07,
            /* one-hot 点的标签会和轴标题撞在一起，只留坐标、不留文字。 */
            points: data.one_hot.map(function (item) {
              return [
                item.vector[0],
                item.vector[1],
                item.vector[2],
              ];
            }),
          },
          {
            type: "point3",
            id: "dense",
            label: "稠密向量（前 3 维）",
            color: "#4F46E5",
            size: 0.07,
            points: data.dense.map(function (item, index) {
              return [
                item.vector[0],
                item.vector[1],
                item.vector[2],
                item.word,
              ];
            }),
          },
        ],
      };
    },
  });
})();
