/* 图 13-1　embedding 是一张查找表（3D）。
   数据来自 labs/11_word_embedding.py 的 chart_data()：随机初始化后的真实向量。
   教学点：训练前向量是随机的、没有语义；训练才让方向有意义。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("embedding-space", {
    dim: "3d",
    data: "embedding-space",
    title: "训练前的 embedding：只是随机查找表",
    axes: {
      x: { label: "维度 1", min: -2.5, max: 2.5 },
      y: { label: "维度 2", min: -2.5, max: 2.5 },
      z: { label: "维度 3", min: -2.5, max: 2.5 },
    },
    teaching:
      "1000 × 64 的查找表共 64000 个参数；初始化时每个 token 落在随机方向，还没有语义",
    annotations: [
      {
        id: "table",
        at: { series: "tokens", index: 1 },
        label: "每个 token id 查一行：这张表就是 embedding 层",
        tone: "default",
      },
      {
        id: "random",
        at: { series: "tokens", index: 2 },
        label: "随机方向：token 100 与 token 500 之间没有语义上的远近——训练前只是随机初始化",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "同一张表的两组数字",
      items: function (data) {
        return [
          {
            label: "词表 × 维度",
            display: data.vocab_size + " × " + data.hidden_size,
            value: 1.0,
          },
          {
            label: "参数总量",
            display: String(data.params),
            value: 1.0,
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["tokens"] },
      { at: 900, do: "mark", id: "table" },
      { at: 1300, do: "callout", id: "table" },
      { at: 1900, do: "mark", id: "random" },
      { at: 2300, do: "callout", id: "random" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "point3",
            id: "tokens",
            label: "几个 token 的向量（前 3 维）",
            color: "#4F46E5",
            size: 0.09,
            /* 点标签在三维投影里容易贴边被裁，这里只用坐标与 inset 说明。 */
            points: data.tokens.map(function (item) {
              return [item.first3[0], item.first3[1], item.first3[2], "token " + item.id];
            }),
          },
        ],
      };
    },
  });
})();
