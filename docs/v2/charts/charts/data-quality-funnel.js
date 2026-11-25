/* 图 20-1　数据质量门禁（2D 柱状图）。
   数据来自 experiments/05_data_quality.py 的最小合成样本：
   原始 7 条 → 精确去重 5 条 → 去污染 4 条；PII 命中 2 处，benchmark 重叠 1 条。
   教学点：去重、PII 脱敏、benchmark 去污染是三道独立门禁，各自改变不同的数据问题。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("data-quality-funnel", {
    dim: "2d",
    data: "data-quality-funnel",
    autoCallouts: true,
    title: "三道数据门禁：7 条原始样本只剩 4 条可用",
    axes: {
      x: {
        label: "数据管线阶段",
        min: 0,
        max: 3,
        ticks: 3,
        marks: [
          { at: 0.5, text: "原始" },
          { at: 1.5, text: "精确去重后" },
          { at: 2.5, text: "去污染后" },
        ],
      },
      y: { label: "条数", min: 0, max: 8, ticks: 4 },
    },
    teaching:
      "去重先去掉重复样本（28.6%），PII 扫描标出 2 处需要脱敏的联系方式，去污染再剔除 1 条与 benchmark 重叠的样本。三项统计都必须写进数据卡，不能只看最终条数。",
    annotations: [
      {
        id: "pii",
        at: { series: "records", index: 0 },
        label: "原始样本含 2 处 PII（1 个手机号 + 1 个邮箱）：必须脱敏，不能只靠删除",
        tone: "warn",
      },
      {
        id: "dedup",
        at: { series: "records", index: 1 },
        label: "去重：7 → 5，去掉 2 条精确重复（28.6%）",
        tone: "ok",
      },
      {
        id: "decontam",
        at: { series: "records", index: 2 },
        label: "去污染：5 → 4，1 条样本与 benchmark 的 5-gram 重叠",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "每条门禁后还剩多少条",
      items: function (data) {
        return [
          { label: "原始", value: data.raw / data.raw, display: data.raw + " 条", tone: "default" },
          {
            label: "去重后",
            value: data.after_dedup / data.raw,
            display: data.after_dedup + " 条",
            tone: "default",
          },
          {
            label: "去污染后",
            value: data.after_decontam / data.raw,
            display: data.after_decontam + " 条",
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["records"], duration: 700 },
      { at: 700, do: "mark", id: "pii", duration: 200 },
      { at: 900, do: "callout", id: "pii", duration: 200 },
      { at: 1600, do: "mark", id: "dedup", duration: 200 },
      { at: 1800, do: "callout", id: "dedup", duration: 200 },
      { at: 2500, do: "mark", id: "decontam", duration: 200 },
      { at: 2700, do: "callout", id: "decontam", duration: 200 },
      { at: 3500, do: "inset", duration: 500 },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "records",
            label: "剩余条数",
            color: "#4F46E5",
            points: [
              [0.5, data.raw, "", 0.5],
              [1.5, data.after_dedup, "", 0.5],
              [2.5, data.after_decontam, "", 0.5],
            ],
          },
        ],
      };
    },
  });
})();
