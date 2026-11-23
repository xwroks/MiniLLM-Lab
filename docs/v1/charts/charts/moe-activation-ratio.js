/* 图 23-3　MoE 的两个预算：总参数与激活参数（2D）。
   数据来自 experiments/03_moe_distillation.py 的 chart_data()：真实参数账本。
   教学点：显存按总参数算，算力按激活参数算——8 个专家每个都存着，但每 token 只用 2 个。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("moe-activation-ratio", {
    dim: "2d",
    data: "moe-activation-ratio",
    title: "总参数 ×8，每 token 只激活 1/4",
    axes: {
      x: { label: "口径", min: 0, max: 3, ticks: 3,
        marks: [{ at: 0.5, text: "稠密参数" }, { at: 1.5, text: "MoE 总参数" }, { at: 2.5, text: "每 token 激活" }] },
      y: { label: "参数量（百万）", min: 0, max: 5.5, ticks: 6 },
    },
    teaching:
      "稠密 525568 → MoE 总参数 4206600（约 8 倍，精确 8.0039 倍）；每 token 只激活 1051136，等于总参数的 25%、稠密的 2 倍——算力没有跟着 8 倍涨",
    annotations: [
      {
        id: "total",
        at: { series: "budget", index: 1 },
        label: "总参数涨到 8.0039 倍——显存按它算",
        tone: "warn",
      },
      {
        id: "active",
        at: { series: "budget", index: 2 },
        label: "每 token 激活 1051136 个：总参数的 25%，仍是稠密的 2 倍",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "账本",
      items: function (data) {
        return [
          {
            label: "总参数 / 稠密参数",
            value: 1 / data.dense_ratio,
            display: (1 / data.dense_ratio).toFixed(4) + " 倍",
            tone: "warn",
          },
          {
            label: "激活参数 / 总参数",
            value: data.active_ratio,
            display: (data.active_ratio * 100).toFixed(1) + "%",
            tone: "ok",
          },
          {
            label: "专家数 × top_k",
            display: data.n_experts + " × " + data.top_k,
            value: 1.0,
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["budget"] },
      { at: 900, do: "mark", id: "total" },
      { at: 1300, do: "callout", id: "total" },
      { at: 1900, do: "mark", id: "active" },
      { at: 2300, do: "callout", id: "active" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "budget",
            label: "参数量",
            color: "#4F46E5",
            points: [
              [0.5, data.dense_params / 1e6, "", 0.6],
              [1.5, data.moe_params / 1e6, "", 0.6],
              [2.5, data.active_params / 1e6, "", 0.6],
            ],
          },
        ],
      };
    },
  });
})();
