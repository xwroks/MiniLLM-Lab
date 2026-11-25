/* 图 2-4　从词表编号到 one-hot 再到稠密向量（3D）。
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
      "one-hot 的三个向量两两正交、距离相等——它只表示「是谁」；稠密向量才带语义方向，猫和老虎的方向变得接近",
    annotations: [
      {
        id: "onehot",
        at: { series: "one-hot", index: 0 },
        label: "one-hot：每个词占一根轴，彼此毫无关系",
        tone: "warn",
      },
      {
        /* 锚在老虎：稠密向量里它离原点最远、位置最醒目。
           注意这里只画前 3 维（大小/凶猛/会飞），「水生」是没画出来的第 4 维，
           不能写成「金鱼在水生方向」。 */
        id: "dense",
        at: { series: "dense", index: 1 },
        label: "稠密向量：老虎的位置由语义特征决定，不再钉在坐标轴上",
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
            /* 每个点都要能读出是谁、属于哪种表示；重复词靠「· one-hot」区分。 */
            points: data.one_hot.map(function (item) {
              return [
                item.vector[0],
                item.vector[1],
                item.vector[2],
                item.word + " · one-hot",
              ];
            }),
          },
          {
            type: "point3",
            id: "dense",
            label: "稠密向量（前 3 维）",
            color: "#4F46E5",
            size: 0.07,
            points: data.dense.map(function (item) {
              return [
                item.vector[0],
                item.vector[1],
                item.vector[2],
                item.word + " · 稠密",
              ];
            }),
          },
        ],
      };
    },
  });
})();
