/* Figure 27-1 The four parts of training GPU memory (2D).
   Data comes from LLMConfig and real model parameters in llm_lab/model/architecture.py:
   hidden=512, 8 layers, 8 heads (4 KV heads, head_dim=64), vocab=6400, max_seq_len=512,
   micro_batch=1; weights in bf16, gradients and AdamW states in fp32, and activations roughly
   estimated as batch × seq × hidden × layers × 2 × 4 B (excluding the attention score matrix).
   Teaching point: weights take only a small slice; optimizer states (fp32 m and v) are even larger. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("training-memory", {
    dim: "2d",
    data: "training-memory",
    title: "What actually eats training GPU memory?",
    axes: {
      x: { label: "Memory component", min: 0, max: 4, ticks: 4,
        marks: [
          { at: 0.5, text: "Weights" },
          { at: 1.5, text: "Gradients" },
          { at: 2.5, text: "Optimizer states" },
          { at: 3.5, text: "Activations" },
        ] },
      /* The largest of the four parts is 201 MB, and the total is 367.8 MB; a 400 upper bound
         would leave the bars as a thin sliver. */
      y: { label: "Memory (MB)", min: 0, max: 400, ticks: 5 },
    },
    teaching:
      "Optimizer states (fp32 m and v) are 4× the weights; gradients are 2× the weights — to save GPU memory, attack these three first",
    annotations: [
      {
        id: "optimizer",
        at: { series: "parts", index: 2 },
        label: "Optimizer states: 8 bytes per parameter (fp32 m and v), 4× larger than the weights",
        tone: "warn",
      },
      {
        id: "weights",
        at: { series: "parts", index: 0 },
        label: "Weights are only a small slice — bf16 takes 2 bytes per parameter",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "How much each of the four parts uses",
      items: function (data) {
        return data.parts.map(function (part) {
          return {
            label: part.name,
            value: part.ratio,
            display: part.mb + " MB",
            tone: part.tone,
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["parts"] },
      { at: 800, do: "mark", id: "weights" },
      { at: 1200, do: "callout", id: "weights" },
      { at: 1800, do: "mark", id: "optimizer" },
      { at: 2200, do: "callout", id: "optimizer" },
      { at: 2900, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "parts",
            label: "Memory usage",
            color: "#4F46E5",
            points: data.parts.map(function (part, index) {
              return [index + 0.5, part.mb, "", 0.6];
            }),
          },
        ],
      };
    },
  });
})();
