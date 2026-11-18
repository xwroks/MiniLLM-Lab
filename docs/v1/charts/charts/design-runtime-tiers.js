/* 图 36-1　运行时三档（2D）。
   数据来自 llm_lab/runtime/profiles.py 的 PROFILE_DEFAULTS：真实档位定义。
   教学点：三档不是拍脑袋的——序列长度上限与自动调 batch 的上限随档位一起放大。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("design-runtime-tiers", {
    dim: "2d",
    data: "design-runtime-tiers",
    title: "三档运行时：上限与预算一起放大",
    axes: {
      x: { label: "档位", min: 0, max: 3, ticks: 3,
        marks: [{ at: 0.5, text: "minimal" }, { at: 1.5, text: "balanced" }, { at: 2.5, text: "throughput" }] },
      y: { label: "数值", min: 0, max: 140, ticks: 5 },
    },
    teaching:
      "minimal：序列上限 256、自动调 batch 上限 4；balanced：512 / 32；throughput：1024 / 128",
    annotations: [
      {
        id: "minimal",
        at: { series: "seq", index: 0 },
        label: "minimal：小机器也能跑，代价是上下文短",
        tone: "default",
      },
      {
        id: "throughput",
        at: { series: "seq", index: 2 },
        label: "throughput：序列 1024、batch 上限 128",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "三档的全部默认值",
      items: function (data) {
        var items = [];
        data.tiers.forEach(function (tier) {
          items.push({
            label: tier.name + " · 序列上限",
            value: tier.sequence_length_limit / 1024,
            display: String(tier.sequence_length_limit),
          });
          items.push({
            label: tier.name + " · batch 上限",
            value: tier.auto_tune_max_batch / 128,
            display: String(tier.auto_tune_max_batch),
            tone: "ok",
          });
        });
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["seq"] },
      { at: 700, do: "draw", series: ["batch"] },
      { at: 1400, do: "mark", id: "minimal" },
      { at: 1800, do: "callout", id: "minimal" },
      { at: 2400, do: "mark", id: "throughput" },
      { at: 2800, do: "callout", id: "throughput" },
      { at: 3500, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "seq",
            label: "序列长度上限",
            color: "#4F46E5",
            points: data.tiers.map(function (tier, index) {
              return [index + 0.5, tier.sequence_length_limit, "", 0.32];
            }),
          },
          {
            type: "bar",
            id: "batch",
            label: "自动调 batch 上限",
            color: "#D97706",
            points: data.tiers.map(function (tier, index) {
              return [index + 0.5, tier.auto_tune_max_batch, "", 0.32];
            }),
          },
        ],
      };
    },
  });
})();
