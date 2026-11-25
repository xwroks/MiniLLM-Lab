/* 图 38-1　warmup 与 cosine 调度（2D）。
   数据来自 labs/35_training_core.py 的 chart_data()：同一个 get_lr 算出的曲线。
   教学点：第一次更新的 lr 是 0.001，不是 0——warmup 从第 1 个更新步开始，避免初期震荡。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("design-lr-warmup", {
    dim: "2d",
    data: "design-lr-warmup",
    title: "先慢后快，最后再慢下来",
    axes: {
      x: { label: "训练步", min: 0, max: 40, ticks: 6 },
      y: { label: "学习率", min: 0, max: 0.011, ticks: 6 },
    },
    teaching:
      "前 10 个更新步从 0.001 线性升到 0.01（warmup），之后按 cosine 缓慢下降——第一次更新不是 0",
    annotations: [
      {
        id: "first",
        at: { series: "lr", index: 0 },
        label: "第 1 次更新 lr=0.001：warmup 从第一步就开始，不是 0",
        tone: "warn",
      },
      {
        id: "peak",
        at: { series: "lr", index: 9 },
        label: "第 10 步达到峰值 0.01",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "这张图的账",
      items: function (data) {
        return [
          { label: "基准 lr", value: data.base_lr / 0.011, display: String(data.base_lr) },
          { label: "warmup 步数", value: data.warmup / 40, display: String(data.warmup), tone: "warn" },
          { label: "总步数", value: 1, display: String(data.total), tone: "ok" },
          {
            label: "梯度累积步数",
            value: data.accum / data.total,
            display: String(data.accum),
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["lr"] },
      { at: 900, do: "mark", id: "first" },
      { at: 1300, do: "callout", id: "first" },
      { at: 1900, do: "mark", id: "peak" },
      { at: 2300, do: "callout", id: "peak" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "line",
            id: "lr",
            label: "学习率",
            color: "#4F46E5",
            points: data.lr_curve,
          },
        ],
      };
    },
  });
})();
