/* 图 26-1　训练显存的四部分（2D）。
   数据来自 llm_lab/model/architecture.py 的 LLMConfig 与真实模型参数：
   hidden=512、8 层、8 头（4 个 KV 头，head_dim=64）、vocab=6400、max_seq_len=512、
   micro_batch=1；权重 bf16，梯度与 AdamW 状态 fp32，激活按
   batch × seq × hidden × 层数 × 2 × 4 B 粗估（不含注意力分数矩阵）。
   教学点：权重只占一小块，优化器状态（fp32 的 m 与 v）反而更大。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("training-memory", {
    dim: "2d",
    data: "training-memory",
    title: "训练显存到底被谁吃掉了",
    axes: {
      x: { label: "显存的组成部分", min: 0, max: 4, ticks: 4,
        marks: [
          { at: 0.5, text: "权重" },
          { at: 1.5, text: "梯度" },
          { at: 2.5, text: "优化器状态" },
          { at: 3.5, text: "激活值" },
        ] },
      /* 四部分最大 201 MB、总占用 367.8 MB；400 的上限会让柱子只剩一条缝。 */
      y: { label: "占用（MB）", min: 0, max: 400, ticks: 5 },
    },
    teaching:
      "优化器状态（fp32 的 m 与 v）是权重的 4 倍；梯度是权重的 2 倍——省显存先动这三样",
    annotations: [
      {
        id: "optimizer",
        at: { series: "parts", index: 2 },
        label: "优化器状态：每参数 8 字节（fp32 的 m 与 v），比权重还大 4 倍",
        tone: "warn",
      },
      {
        id: "weights",
        at: { series: "parts", index: 0 },
        label: "权重只占一小块——bf16 每参数 2 字节",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "这四部分各占多少",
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
            label: "显存占用",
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
