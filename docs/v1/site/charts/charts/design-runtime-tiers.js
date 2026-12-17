/* 图 41-1　运行时三档（2D）。
   数据来自 llm_lab/runtime/profiles.py 的 PROFILE_DEFAULTS：真实档位定义。
   教学点：三档不是拍脑袋的——序列长度上限与自动调 batch 的上限随档位一起放大。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("design-runtime-tiers", {
    dim: "2d",
    data: "design-runtime-tiers",
    title: "三档运行时：两个上限一起放大",
    axes: {
      x: { label: "档位", min: 0, max: 3, ticks: 3,
        marks: [{ at: 0.5, text: "minimal" }, { at: 1.5, text: "balanced" }, { at: 2.5, text: "throughput" }] },
      /* 序列上限 256–1024 与 batch 上限 4–128 差两个数量级，
         同轴绝对数值会把 batch 柱压成看不见的一条缝。
         这里各自除以 minimal 档的值，只比较「相对放大倍数」；
         绝对数值放在 inset 里。 */
      y: { label: "相对 minimal 的倍数", min: 0, max: 36, ticks: 6 },
    },
    teaching:
      "以 minimal 为 1×：balanced 的序列上限是 2×、batch 上限是 8×；throughput 是 4× / 32×。绝对数值：256/4、512/32、1024/128（token / batch）",
    annotations: [
      {
        id: "minimal",
        at: { series: "seq", index: 0 },
        label: "minimal：序列 256 / batch 4，作为 1× 基线",
        tone: "default",
      },
      {
        id: "throughput",
        at: { series: "seq", index: 2 },
        label: "throughput：序列 1024（4×）、batch 128（32×）",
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
      /* 两柱并排而不是叠在一起：叠在同一位置会看成「堆叠柱」，
         读不出 batch 上限与序列上限是两个独立旋钮。
         纵轴是相对 minimal 的倍数，两个旋钮才能在同一个尺度上比较。 */
      var base = data.tiers[0];
      return {
        marks: [
          {
            type: "bar",
            id: "seq",
            label: "序列长度上限",
            color: "#4F46E5",
            points: data.tiers.map(function (tier, index) {
              return [index + 0.5 - 0.17,
                tier.sequence_length_limit / base.sequence_length_limit, "", 0.28];
            }),
          },
          {
            type: "bar",
            id: "batch",
            label: "自动调 batch 上限",
            color: "#D97706",
            points: data.tiers.map(function (tier, index) {
              return [index + 0.5 + 0.17,
                tier.auto_tune_max_batch / base.auto_tune_max_batch, "", 0.28];
            }),
          },
        ],
      };
    },
  });
})();
