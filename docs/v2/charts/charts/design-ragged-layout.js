/* 图 41-1　变长 memmap 的布局（2D）。
   数据来自 labs/34_data_pipeline.py 的 chart_data()：真实的 token 平铺与 offsets。
   教学点：token 首尾相接平铺，offsets 记录每条的起止——文件只按有效 token 占空间。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("design-ragged-layout", {
    dim: "2d",
    data: "design-ragged-layout",
    title: "变长布局：token 平铺，offsets 记区间",
    axes: {
      x: { label: "平铺位置（token 序号）", min: 0, max: 820, ticks: 5 },
      y: { label: "样本序号", min: 0, max: 12, ticks: 6 },
    },
    teaching:
      "每条样本按自己的长度落盘，长度记在 offsets 里——没有 padding，文件大小 = 4 × 有效 token 数",
    annotations: [
      {
        id: "first",
        at: { series: "spans", index: 0 },
        label: "第 1 条：从 0 开始，长度就是它自己的",
        tone: "ok",
      },
      {
        id: "next",
        at: { series: "spans", index: 1 },
        label: "第 2 条紧接第 1 条：中间没有补齐",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "前几条样本的区间",
      items: function (data) {
        var items = [];
        var maxSpan = Math.max.apply(null, data.offsets.map(function (span) {
          return span[1] - span[0];
        }));
        data.offsets.slice(0, 8).forEach(function (span, index) {
          items.push({
            label: "样本 " + index,
            /* 按最长的一条归一化，条形长度才代表相对长度；
               除以固定 60 会让多条爆表、全画成满格。 */
            value: (span[1] - span[0]) / maxSpan,
            display: "[" + span[0] + ", " + span[1] + ")",
          });
        });
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["spans"] },
      { at: 900, do: "mark", id: "first" },
      { at: 1300, do: "callout", id: "first" },
      { at: 1900, do: "mark", id: "next" },
      { at: 2300, do: "callout", id: "next" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            /* 每条样本画成一段横线，y 是样本序号，x 是平铺区间。 */
            type: "line",
            id: "spans",
            label: "样本区间",
            color: "#4F46E5",
            points: data.offsets.reduce(function (points, span, index) {
              points.push([span[0], index + 0.5]);
              points.push([span[1], index + 0.5]);
              return points;
            }, []),
          },
        ],
      };
    },
  });
})();
