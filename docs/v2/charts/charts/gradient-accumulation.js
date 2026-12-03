/* 图 11-1　梯度累积：4 个 micro-batch 合成一次大更新（2D）。
   数据来自 labs/09_neural_network.py 的 chart_data()：真实梯度对比。
   教学点：累积后的梯度与一次性大 batch 完全一致，但显存只按 micro-batch 走。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("gradient-accumulation", {
    dim: "2d",
    data: "gradient-accumulation",
    title: "4 次小步，等于 1 次大步",
    axes: {
      x: { label: "累积步", min: 0, max: 4, ticks: 5,
        marks: [
          { at: 0.5, text: "第 1 步" }, { at: 1.5, text: "第 2 步" },
          { at: 2.5, text: "第 3 步" }, { at: 3.5, text: "第 4 步" },
        ] },
      y: { label: "占最终梯度的比例", min: 0, max: 1.05, ticks: 5 },
    },
    teaching:
      "累积到第 4 步时正好等于一次性大 batch 的梯度（最大差 0.000000）",
    annotations: [
      {
        id: "sum",
        at: { series: "grad", index: 3 },
        label: "累积到第 4 步 = 一次性大 batch 的 100%",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "两种做法的差别",
      items: function (data) {
        /* 三行用同一个分母（等效 batch），才能直接看出
           micro_size × 累积步数 = 等效 batch。 */
        var effective = data.effective_batch;
        return [
          {
            label: "micro-batch 大小",
            value: data.micro_size / effective,
            display: String(data.micro_size),
          },
          {
            label: "累积步数",
            value: data.micro_batches / effective,
            display: String(data.micro_batches),
            tone: "ok",
          },
          {
            label: "等效 batch",
            value: 1,
            display: String(data.effective_batch),
            tone: "warn",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["grad"] },
      { at: 800, do: "mark", id: "sum" },
      { at: 1200, do: "callout", id: "sum" },
      { at: 1900, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "grad",
            label: "梯度",
            color: "#4F46E5",
            points: data.steps.map(function (row, index) {
              return [index + 0.5, row[1], "", 0.6];
            }),
          },
        ],
      };
    },
  });
})();
