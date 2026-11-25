/* 图 8-1　三种损失随正确类概率 p 的变化（2D）。
   数据来自 labs/07_loss_function.py 的 chart_data()。
   教学点：自信且错误会被重罚——交叉熵在 p→0 时爆炸，平方误差几乎无感。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("loss-curves", {
    dim: "2d",
    data: "loss-curves",
    title: "自信且错误，为什么会被重罚？",
    axes: {
      x: { label: "正确类概率 p", min: 0, max: 1, ticks: 6 },
      y: { label: "损失", min: 0, max: 5, ticks: 6 },
    },
    teaching:
      "自信且错误会被重罚：p=0.01 时交叉熵 4.61，MAE 只有 0.99，MSE 只有 0.98",
    annotations: [
      {
        id: "wrong-confident",
        at: { series: "ce", index: 0 },
        label: "p=0.01 却把答案排最后：交叉熵 4.61，平方误差只有 0.98",
        tone: "warn",
      },
      {
        id: "right-confident",
        at: { series: "ce", index: 89 },
        label: "p=0.9 且答对：交叉熵降到 0.11",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "p 从哪来：正文那组 logits 的 softmax 输出",
      items: function (data) {
        var example = data.softmax_example;
        return example.probs.map(function (value, index) {
          return {
            label: "类别 " + index + (index === example.target ? "（正确）" : ""),
            value: value,
            tone: index === example.target ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["ce"] },
      { at: 600, do: "draw", series: ["mae", "mse"] },
      { at: 1400, do: "mark", id: "wrong-confident" },
      { at: 1800, do: "callout", id: "wrong-confident" },
      { at: 2400, do: "mark", id: "right-confident" },
      { at: 2800, do: "callout", id: "right-confident" },
      { at: 3400, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          { type: "line", id: "ce", label: "交叉熵 −log p", color: "#DC2626", points: data.ce },
          { type: "line", id: "mae", label: "MAE |1−p|", color: "#D97706", points: data.mae },
          { type: "line", id: "mse", label: "MSE (1−p)²", color: "#3B82F6", points: data.mse },
        ],
      };
    },
  });
})();
