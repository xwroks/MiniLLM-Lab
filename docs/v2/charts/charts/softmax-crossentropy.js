/* 图 6-1　分数 → 概率 → 交叉熵（2D）。
   数据来自 labs/18_softmax.py 的 chart_data()：同一组 logits 的 softmax 输出。
   教学点：softmax 把 logits 压成和为 1 的概率；交叉熵只看正确那一类的概率。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("softmax-crossentropy", {
    dim: "2d",
    data: "softmax-crossentropy",
    title: "分数 → 概率 → 交叉熵",
    axes: {
      x: { label: "词表序号（0=苹果）", min: -0.5, max: 3.5, ticks: 5,
        marks: [{ at: 0, text: "苹果" }, { at: 1, text: "香蕉" }, { at: 2, text: "西瓜" }, { at: 3, text: "石头" }] },
      y: { label: "softmax 概率", min: 0, max: 0.7, ticks: 5 },
    },
    teaching:
      "0.6381 的概率给正确答案时，交叉熵只有 0.4493；概率越低，损失涨得越快",
    annotations: [
      {
        id: "correct",
        at: { series: "prob", index: 0 },
        label: "正确类拿到最高概率 0.6381",
        tone: "ok",
      },
      {
        id: "lowest",
        at: { series: "prob", index: 3 },
        label: "最不可能的「石头」只分到 0.0318",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "同一组 logits 的三种算法",
      items: function (data) {
        var results = [
          { label: "logit（原始分数）", display: data.logits.join(" / "), value: 1.0 },
          {
            label: "softmax 概率",
            display: data.probs.map(function (p) { return p.toFixed(3); }).join(" / "),
            value: 0.7,
          },
          {
            label: "交叉熵 −log p(正确)",
            display: (-Math.log(data.probs[data.target])).toFixed(4),
            value: 0.25,
            tone: "ok",
          },
        ];
        return results;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["prob"] },
      { at: 800, do: "mark", id: "correct" },
      { at: 1200, do: "callout", id: "correct" },
      { at: 1800, do: "mark", id: "lowest" },
      { at: 2200, do: "callout", id: "lowest" },
      { at: 2800, do: "inset" },
    ],
    prepare: function (data) {
      /* [x, y, 标签, 宽度]：标签给覆盖层，宽度给条形几何体。 */
      var points = data.probs.map(function (value, index) {
        return [index, value, data.words[index], 0.6];
      });
      return {
        marks: [
          {
            type: "bar",
            id: "prob",
            label: "softmax 概率",
            color: "#4F46E5",
            points: points,
          },
        ],
      };
    },
  });
})();
