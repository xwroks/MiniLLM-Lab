/* 图 28-1　切块、召回与重排（2D）。
   数据来自 labs/25_rag.py 的 chart_data()：真实切块与两轮排序。
   教学点：召回只按相似度取前几块，重排只能在这几块里挑——候选里没有就答不了。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("rag-chunk-recall", {
    dim: "2d",
    data: "rag-chunk-recall",
    title: "召回 → 重排：只能在候选里挑",
    axes: {
      x: { label: "候选名次", min: 0, max: 9, ticks: 10 },
      y: { label: "得分", min: 0, max: 1.05, ticks: 5 },
    },
    teaching:
      "召回按相似度排前 3，重排在这 3 块里挑出第 1——候选之外的正确文档，召回阶段就丢了",
    annotations: [
      {
        id: "top3",
        at: { series: "recall", index: 0 },
        label: "召回前 3：只有这三块进入重排",
        tone: "ok",
      },
      {
        id: "rerank",
        at: { series: "rerank", index: 2 },
        label: "重排后的第 1 名：分数更高，才被选中",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "切块统计",
      items: function (data) {
        return [
          {
            label: "切块数",
            value: 1,
            display: String(data.chunk_count),
          },
          {
            label: "每块长度",
            value: data.avg_chunk / 40,
            display: String(data.avg_chunk),
            tone: "ok",
          },
          {
            label: "重叠长度",
            value: data.overlap / 40,
            display: String(data.overlap),
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["recall"] },
      { at: 800, do: "mark", id: "top3" },
      { at: 1200, do: "callout", id: "top3" },
      { at: 1800, do: "draw", series: ["rerank"] },
      { at: 2500, do: "mark", id: "rerank" },
      { at: 2900, do: "callout", id: "rerank" },
      { at: 3500, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "point",
            id: "recall",
            label: "召回（相似度）",
            color: "#4F46E5",
            size: 7,
            points: data.recall_order.map(function (row, index) {
              return [index + 0.5, row.score];
            }),
          },
          {
            type: "point",
            id: "rerank",
            label: "重排（覆盖率 + 标题命中）",
            color: "#16A34A",
            size: 7,
            points: data.rerank_order.map(function (row, index) {
              return [index + 0.5, row.score];
            }),
          },
        ],
      };
    },
  });
})();
