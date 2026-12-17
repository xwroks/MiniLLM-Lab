/* 图 9-2　交叉熵与 MSE 的梯度对比（2D）。
   数据来自 labs/07_loss_function.py 的 chart_data()。
   教学点：交叉熵对 logit 的梯度是 p−y，MSE 的梯度被 sigmoid 导数压扁，
   越接近正确答案梯度越小——训练就慢。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("loss-logits-vs-prob", {
    dim: "2d",
    data: "loss-logits-vs-prob",
    title: "同样的错，谁的梯度更大？",
    axes: {
      x: { label: "正确类的预测概率 p", min: 0, max: 1, ticks: 6 },
      y: { label: "梯度大小", min: 0, max: 1.05, ticks: 6 },
    },
    teaching:
      "p 接近 1 时交叉熵梯度仍有 0.01，而 MSE 梯度峰值只有 0.296，且在 p→1 时趋近 0",
    annotations: [
      {
        id: "ce-grad",
        at: { series: "ce", index: 0 },
        label: "交叉熵：p 越小梯度越大，惩罚越狠",
        tone: "warn",
      },
      {
        id: "mse-squash",
        at: { series: "mse", index: 60 },
        label: "MSE：p 接近 1 时梯度趋近 0，训练几乎停住",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "两种损失的最大梯度",
      items: function (data) {
        return [
          {
            label: "交叉熵 |p−y| 最大",
            value: 1.0,
            display: data.peaks.ce.toFixed(3),
          },
          {
            label: "MSE 2(p−1)p(1−p) 最大",
            value: data.peaks.mse / data.peaks.ce,
            display: data.peaks.mse.toFixed(3),
            tone: "warn",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["ce"] },
      { at: 800, do: "mark", id: "ce-grad" },
      { at: 1200, do: "callout", id: "ce-grad" },
      { at: 1800, do: "draw", series: ["mse"] },
      { at: 2400, do: "mark", id: "mse-squash" },
      { at: 2800, do: "callout", id: "mse-squash" },
      { at: 3400, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "line",
            id: "ce",
            label: "交叉熵梯度",
            color: "#DC2626",
            points: data.curves.ce,
          },
          {
            type: "line",
            id: "mse",
            label: "MSE 梯度（被 sigmoid 压扁）",
            color: "#3B82F6",
            points: data.curves.mse,
          },
        ],
      };
    },
  });
})();
