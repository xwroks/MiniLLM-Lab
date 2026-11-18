/* 图 7-1　激活函数的导数（2D）。
   数据来自 labs/06_activation.py 的 chart_data()：PyTorch 自动微分算出的真实导数。
   教学点：sigmoid/tanh 在饱和区导数趋近 0，多层连乘就会梯度消失。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("activation-gradients", {
    dim: "2d",
    data: "activation-gradients",
    title: "激活函数的导数：哪里会「消失」",
    axes: {
      x: { label: "输入 x", min: -6, max: 6, ticks: 7 },
      y: { label: "导数", min: 0, max: 1.2, ticks: 5 },
    },
    teaching:
      "x=10 时 sigmoid 的导数只有 0.000045；ReLU 正区间恒为 1——这就是梯度消失的根源",
    annotations: [
      {
        id: "sigmoid-zero",
        at: { series: "sigmoid", index: 0 },
        label: "x=-6：sigmoid 导数 ≈ 0.0025，信号几乎传不回去",
        tone: "warn",
      },
      {
        id: "relu-flat",
        at: { series: "relu", index: 24 },
        label: "ReLU 正区间导数恒为 1，不会消失",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "x = ±10 处的 sigmoid 导数（正文 [4] 的实测值）",
      items: function (data) {
        return [
          { label: "x=10 的导数", value: data.saturated_grad * 100, display: String(data.saturated_grad) },
          {
            label: "多层连乘 10 次的量级",
            value: 1,
            display: "≈ " + Math.pow(data.saturated_grad, 10).toExponential(2),
            tone: "warn",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["sigmoid", "tanh"] },
      { at: 900, do: "draw", series: ["relu", "gelu"] },
      { at: 1600, do: "mark", id: "sigmoid-zero" },
      { at: 2000, do: "callout", id: "sigmoid-zero" },
      { at: 2600, do: "mark", id: "relu-flat" },
      { at: 3000, do: "callout", id: "relu-flat" },
      { at: 3600, do: "inset" },
    ],
    prepare: function (data) {
      var colors = {
        sigmoid: "#DC2626",
        tanh: "#D97706",
        relu: "#16A34A",
        gelu: "#4F46E5",
      };
      return {
        marks: Object.keys(colors).map(function (name) {
          return {
            type: "line",
            id: name,
            label: name + " 的导数",
            color: colors[name],
            points: data.grads[name],
          };
        }),
      };
    },
  });
})();
