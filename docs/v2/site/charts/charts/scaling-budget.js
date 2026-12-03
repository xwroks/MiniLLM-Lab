/* 图 23-1　Scaling law 的算力预算（2D 柱状图）。
   数据来自 experiments/04_scaling_laws.py：C ≈ 6ND、D ≈ 20N，
   算力 1e18 / 1e20 / 1e22 对应参数与 token 各 ×1 / ×10 / ×100。
   教学点：算力 ×100 时参数与 token 各 ×10，而不是参数单独 ×100；
   tokens/param 保持 20，这是 compute-optimal 配比的结论，不是参数越多越好。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("scaling-budget", {
    dim: "2d",
    data: "scaling-budget",
    autoCallouts: true,
    title: "算力每 ×100，参数和 token 各 ×10",
    axes: {
      x: {
        label: "训练算力（FLOPs）",
        min: 0,
        max: 3,
        ticks: 3,
        marks: [
          { at: 0.5, text: "1e18" },
          { at: 1.5, text: "1e20" },
          { at: 2.5, text: "1e22" },
        ],
      },
      y: { label: "相对 1e18 的倍数", min: 0, max: 110, ticks: 6 },
    },
    teaching:
      "按 C ≈ 6ND、D ≈ 20N 估算：相邻两档算力相差 100 倍时，参数与 token 各 ×10，tokens/param 始终是 20。从 1e18 到 1e22 是一万倍算力，参数与 token 各 ×100；参数不是越大越好，算力会同时约束参数量与训练 token 数。",
    annotations: [
      {
        id: "small",
        at: { series: "budget", index: 0 },
        label: "1e18：约 0.91 亿参数，对应约 18.3 亿 token",
        tone: "default",
      },
      {
        id: "mid",
        at: { series: "budget", index: 1 },
        label: "1e20：参数与 token 都 ×10；不是只把模型放大 10 倍",
        tone: "ok",
      },
      {
        id: "large",
        at: { series: "budget", index: 2 },
        label: "1e22：再 ×10 到约 91 亿参数 / 1830 亿 token",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "三档预算的绝对量级",
      items: function (data) {
        return data.budgets.map(function (row) {
          var params =
            row.params >= 1e9
              ? (row.params / 1e9).toFixed(2) + "B"
              : (row.params / 1e6).toFixed(1) + "M";
          var tokens = (row.tokens / 1e9).toFixed(1) + "B";
          return {
            label: "算力 " + row.compute_flops.toExponential(0),
            value: row.param_multiple / 100,
            display: params + " 参数 · " + tokens + " token",
            tone: row.param_multiple >= 100 ? "warn" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["budget"], duration: 700 },
      { at: 700, do: "mark", id: "small", duration: 200 },
      { at: 900, do: "callout", id: "small", duration: 200 },
      { at: 1600, do: "mark", id: "mid", duration: 200 },
      { at: 1800, do: "callout", id: "mid", duration: 200 },
      { at: 2500, do: "mark", id: "large", duration: 200 },
      { at: 2700, do: "callout", id: "large", duration: 200 },
      { at: 3500, do: "inset", duration: 500 },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "budget",
            label: "参数预算（相对 1e18）",
            color: "#4F46E5",
            points: data.budgets.map(function (row, index) {
              return [index + 0.5, row.param_multiple, "", 0.5];
            }),
          },
        ],
      };
    },
  });
})();
