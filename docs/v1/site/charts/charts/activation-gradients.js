/* 图 7-2　激活函数的导数（2D）。
   数据来自 labs/06_activation.py 的 chart_data()：PyTorch 自动微分算出的真实导数。
   教学点：sigmoid/tanh 在饱和区导数趋近 0，多层连乘就会梯度消失；
   GELU 的负区导数会短暂穿过 0（最低约 -0.13），这一点和 ReLU 的硬归零不同。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("activation-gradients", {
    dim: "2d",
    data: "activation-gradients",
    title: "激活函数的导数：哪里会「消失」",
    axes: {
      x: { label: "输入 x", min: -6, max: 6, ticks: 7 },
      /* GELU 的导数是唯一会变负的：最低约 -0.1289（x≈±1.41 附近）。
         y 轴必须留出负半轴，否则这一小段会被裁掉，图就不再忠实于数据。 */
      y: { label: "导数", min: -0.2, max: 1.2, ticks: 8 },
    },
    teaching:
      "x=10 时 sigmoid 的导数只有 0.000045；ReLU 正区间恒为 1。GELU 的负区导数会短暂变负——梯度的大小和方向都值得看",
    annotations: [
      {
        id: "sigmoid-zero",
        at: { series: "sigmoid", index: 0 },
        label: "x=-6：sigmoid 导数 ≈ 0.0025，信号几乎传不回去",
        tone: "warn",
      },
      {
        id: "gelu-negative",
        at: { series: "gelu", index: 18 },
        label: "x=-1.5：GELU 导数 ≈ -0.127，梯度方向反转（最低约 -0.129）",
      },
      {
        id: "relu-flat",
        at: { series: "relu", index: 32 },
        label: "x=2 处 ReLU 导数 = 1：正区间不会消失",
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
            /* 用 lab 里的未四舍五入值算 10 次幂；用 6 位近似会差约 9%。 */
            display: "≈ " + (data.saturated_grad_10 != null
              ? data.saturated_grad_10
              : Math.pow(data.saturated_grad, 10)).toExponential(2),
            tone: "warn",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["sigmoid", "tanh"] },
      { at: 900, do: "draw", series: ["relu", "gelu"] },
      { at: 1500, do: "mark", id: "sigmoid-zero" },
      { at: 1900, do: "callout", id: "sigmoid-zero" },
      { at: 2400, do: "mark", id: "gelu-negative" },
      { at: 2800, do: "callout", id: "gelu-negative" },
      { at: 3300, do: "mark", id: "relu-flat" },
      { at: 3700, do: "callout", id: "relu-flat" },
      { at: 4300, do: "inset" },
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
