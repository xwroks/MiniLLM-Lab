/* 图 12-1　1000 字文档的 token 预算（2D 柱状图）。
   数据来自 scripts/export_chart_data.py 的估算：1000 字 × 0.5/0.7/1.0/1.2 token/字，
   8K 窗口能放下的篇数按 8192 token 整除计算。
   0.5–0.7 对应本章 Lab 三句的实测区间（约 0.45–0.71 token/字）；
   1.0–1.2 是代码与罕见符号的保守估计，图上用「实测 / 估计」区分。
   教学点：同样 1000 字，token 数可以差 2.4 倍；窗口容量从 16 篇降到 6 篇，
   所以上下文、计费和截断都必须按实际 tokenizer 的编码结果估算。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("token-budget", {
    dim: "2d",
    data: "token-budget",
    /* 让时间轴按 0.5→1.2 的顺序自动播报注解；其他图表默认不自动弹气泡。 */
    autoCallouts: true,
    title: "切得越细，同样 1000 字占的 token 越多",
    axes: {
      x: {
        label: "切分粒度（token / 字）",
        min: 0,
        max: 4,
        ticks: 4,
        marks: [
          { at: 0.5, text: "0.5 实测" },
          { at: 1.5, text: "0.7 实测" },
          { at: 2.5, text: "1.0 估计" },
          { at: 3.5, text: "1.2 估计" },
        ],
      },
      y: { label: "token 数", min: 0, max: 1400, ticks: 7 },
    },
    teaching:
      "动画按切分从粗到细推进：字数固定为 1000，0.5→1.2 token/字 使 token 数从 500 增到 1200，8K 窗口能放的篇数从 16 降到 6。0.5–0.7 来自本章三句的实测区间（0.45–0.71 token/字），1.0–1.2 是代码与罕见符号的保守估计；实际值始终以手里的 tokenizer 为准。",
    annotations: [
      {
        id: "ratio-0-5",
        at: { series: "tokens", index: 0 },
        label: "0.5 token/字：1000 字约 500 token，8K 窗口放 16 篇（本章实测下界附近）",
        tone: "ok",
      },
      {
        id: "ratio-0-7",
        at: { series: "tokens", index: 1 },
        label: "0.7 token/字：约 700 token，8K 窗口放 11 篇（本章实测上界附近）",
        tone: "default",
      },
      {
        id: "ratio-1-0",
        at: { series: "tokens", index: 2 },
        label: "1.0 token/字：约 1000 token，8K 窗口放 8 篇（代码/数字的保守估计）",
        tone: "default",
      },
      {
        id: "ratio-1-2",
        at: { series: "tokens", index: 3 },
        label: "1.2 token/字：约 1200 token，8K 窗口只放 6 篇（符号/罕见字的保守估计）",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "8K 窗口能放几篇 1000 字文档",
      items: function (data) {
        var maxDocs = Math.max.apply(
          null,
          data.rows.map(function (row) {
            return row.docs_fit;
          })
        );
        return data.rows.map(function (row) {
          return {
            label: row.ratio + " token/字",
            value: row.docs_fit / maxDocs,
            display: row.docs_fit + " 篇",
            tone: row.docs_fit <= 6 ? "warn" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["tokens"], duration: 800 },
      { at: 800, do: "mark", id: "ratio-0-5", duration: 200 },
      { at: 1000, do: "callout", id: "ratio-0-5", duration: 200 },
      { at: 1700, do: "mark", id: "ratio-0-7", duration: 200 },
      { at: 1900, do: "callout", id: "ratio-0-7", duration: 200 },
      { at: 2600, do: "mark", id: "ratio-1-0", duration: 200 },
      { at: 2800, do: "callout", id: "ratio-1-0", duration: 200 },
      { at: 3500, do: "mark", id: "ratio-1-2", duration: 200 },
      { at: 3700, do: "callout", id: "ratio-1-2", duration: 200 },
      { at: 4500, do: "inset", duration: 500 },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "tokens",
            label: "1000 字文档的 token 数",
            color: "#4F46E5",
            points: data.rows.map(function (row, index) {
              return [index + 0.5, row.tokens, "", 0.5];
            }),
          },
        ],
      };
    },
  });
})();
