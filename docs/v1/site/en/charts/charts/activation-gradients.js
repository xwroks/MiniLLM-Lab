/* Figure 8-2 Derivatives of four activation functions (2D).
   Data comes from chart_data() in labs/06_activation.py: the true derivatives
   computed by PyTorch autograd.
   Teaching point: sigmoid/tanh derivatives approach 0 in the saturated region,
   so multiplying them across layers makes gradients vanish. GELU's negative-side
   derivative briefly crosses 0 (minimum about -0.13), unlike ReLU's hard zero. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("activation-gradients", {
    dim: "2d",
    data: "activation-gradients",
    title: "Derivatives of activation functions: where do they vanish?",
    axes: {
      x: { label: "Input x", min: -6, max: 6, ticks: 7 },
      /* GELU is the only derivative that turns negative: its minimum is about
         -0.1289 (near x≈±1.41). The y-axis must keep the negative half, or this
         small section gets clipped and the chart no longer stays faithful to the data. */
      y: { label: "Derivative", min: -0.2, max: 1.2, ticks: 8 },
    },
    teaching:
      "At x=10 the sigmoid derivative is only 0.000045; ReLU is always 1 in the positive region. GELU's derivative briefly turns negative in the negative region — both the magnitude and the direction of the gradient are worth a look",
    annotations: [
      {
        id: "sigmoid-zero",
        at: { series: "sigmoid", index: 0 },
        label: "x=-6: sigmoid derivative ≈ 0.0025, almost no signal gets back",
        tone: "warn",
      },
      {
        id: "gelu-negative",
        at: { series: "gelu", index: 18 },
        label: "x=-1.5: GELU derivative ≈ -0.127, the gradient direction flips (minimum about -0.129)",
      },
      {
        id: "relu-flat",
        at: { series: "relu", index: 32 },
        label: "At x=2, ReLU derivative = 1: it does not vanish on the positive side",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Multiplying sigmoid derivatives: the more layers, the closer to 0",
      items: function (data) {
        /* All three rows must use the same denominator (the single-layer derivative)
           for the layer-by-layer decay to be visible;
           do not normalize the tiny 10-layer value to full scale on its own. */
        var g = data.saturated_grad;
        return [
          { label: "1 layer (x=±10)", value: 1,
            display: g.toExponential(2) },
          { label: "5 layers multiplied", value: Math.pow(g, 4),
            display: Math.pow(g, 5).toExponential(2), tone: "warn" },
          { label: "10 layers multiplied", value: Math.pow(g, 9),
            display: (data.saturated_grad_10 != null
              ? data.saturated_grad_10
              : Math.pow(g, 10)).toExponential(2), tone: "warn" },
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
            label: name + " derivative",
            color: colors[name],
            points: data.grads[name],
          };
        }),
      };
    },
  });
})();
