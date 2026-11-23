/* 图 2-1（基础卷）/ 图 2-3（第 2 章）　三维词向量与余弦相似度（3D）。
   数据来自 labs/01_vector.py 的 chart_data()，取「大小 / 凶猛 / 水生」三维。
   教学点：余弦只看方向——猫与老虎几乎同向，猫与金鱼近乎垂直。 */
(function () {
  "use strict";

  var DIMENSIONS = [0, 1, 3];   // 大小、凶猛、水生

  window.LLMLabChart.registerChart("vector-similarity", {
    dim: "3d",
    data: "vector-similarity",
    title: "余弦相似度：夹角越小，语义越近",
    axes: {
      x: { label: "大小", min: 0, max: 1 },
      y: { label: "凶猛", min: 0, max: 1 },
      z: { label: "水生", min: 0, max: 1 },
    },
    teaching:
      "余弦只看方向：猫与老虎 0.997，猫与金鱼只有 0.0515",
    annotations: [
      {
        id: "cat",
        at: { series: "animals", index: 0 },
        label: "猫：陆地哺乳动物，大小与凶猛都偏小",
        tone: "default",
      },
      {
        id: "tiger",
        at: { series: "animals", index: 2 },
        label: "老虎与猫几乎同向，余弦 0.997",
        tone: "ok",
      },
      {
        id: "fish",
        at: { series: "animals", index: 6 },
        label: "金鱼在「水生」维上，与猫近乎垂直，余弦 0.0515",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "余弦相似度（只与方向有关，与长度无关）",
      items: function (data) {
        var wanted = [["猫", "老虎"], ["猫", "狗"], ["猫", "兔子"], ["猫", "金鱼"]];
        return wanted.map(function (pair) {
          var found = data.pairs.filter(function (row) {
            return (row[0] === pair[0] && row[1] === pair[1]) ||
              (row[0] === pair[1] && row[1] === pair[0]);
          })[0];
          return {
            label: pair[0] + " · " + pair[1],
            value: found ? found[2] : 0,
            tone: found && found[2] > 0.9 ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["animals"] },
      { at: 900, do: "mark", id: "cat" },
      { at: 1300, do: "callout", id: "cat" },
      { at: 1900, do: "mark", id: "tiger" },
      { at: 2300, do: "callout", id: "tiger" },
      { at: 2900, do: "mark", id: "fish" },
      { at: 3300, do: "callout", id: "fish" },
      { at: 3900, do: "inset" },
    ],
    prepare: function (data) {
      /* 7 个动物全部标名字：每个球点都要能读出是谁。
         点几乎重合时（兔子与鸟只差 0.05），标签由布局算法错开并画引线。
         数据快照按 key 排序（兔子、狗、猫、老虎……），字典顺序不能依赖；
         这里按固定顺序取点，注解里的 index 才有稳定含义。 */
      var order = ["猫", "狗", "老虎", "鲨鱼", "兔子", "鸟", "金鱼"];
      var points = order.map(function (name) {
        var vector = data.vectors[name];
        return [
          vector[DIMENSIONS[0]],
          vector[DIMENSIONS[1]],
          vector[DIMENSIONS[2]],
          name,
        ];
      });
      return {
        marks: [
          {
            type: "point3",
            id: "animals",
            label: "7 种动物的词向量",
            color: "#4F46E5",
            /* 兔子与鸟在投影里只差约 0.07 个世界单位，圆点太大就会糊成一团；
               缩小一档，让两个点仍能分开，名称由引线指过去。 */
            size: 0.045,
            points: points,
          },
        ],
      };
    },
  });
})();
