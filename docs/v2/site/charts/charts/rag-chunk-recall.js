/* 图 32-1　切块、召回与重排（2D）。
   数据来自 labs/25_rag.py 的 chart_data()：真实切块与两轮排序。
   教学点：召回只按相似度取前几块，重排只能在这几块里挑——候选里没有就答不了。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("rag-chunk-recall", {
    dim: "2d",
    data: "rag-chunk-recall",
    title: "召回 → 重排：只能在候选里挑",
    axes: {
      x: { label: "候选文档（左侧是召回第 1 名）", min: 0, max: 8, ticks: 8,
        marks: [
          { at: 0.5, text: "LoRA" }, { at: 1.5, text: "量化" },
          { at: 2.5, text: "SFT" }, { at: 3.5, text: "Agent" },
          { at: 4.5, text: "KV" }, { at: 5.5, text: "训练" },
          { at: 6.5, text: "RAG" }, { at: 7.5, text: "DPO" },
        ] },
      /* 召回分是余弦相似度，重排分是「覆盖率 + 标题命中」的规则分，
         两种口径不可直接比较；图只画名次与各自分数。 */
      y: { label: "得分（两种口径）", min: 0, max: 1.05, ticks: 5 },
    },
    teaching:
      "召回按余弦相似度排前 3（LoRA / 量化 / SFT），重排在这 3 块里挑出第 1（LoRA）；候选里没有正确文档时，重排也救不回来。",
    annotations: [
      {
        id: "top3",
        at: { series: "recall", index: 0 },
        label: "召回前 3：只有这三块进入重排",
        tone: "ok",
      },
      {
        id: "rerank",
        at: { series: "rerank", index: 0 },
        label: "重排后的第 1 名（LoRA，0.750）：只能在候选里挑",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "这次查询的候选漏斗",
      items: function (data) {
        var pool = data.recall_order.length;
        var candidates = data.recall_top3.length;
        var top = data.rerank_order[0] || {};
        return [
          {
            label: "候选池",
            value: 1,
            display: pool + " 块",
          },
          {
            label: "进入重排",
            value: candidates / pool,
            display: candidates + " 块",
          },
          {
            label: "重排保留",
            value: 1 / pool,
            display: "1 块（" + (top.title || "") + " / " + (top.id || "") + "）",
            tone: "ok",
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
            label: "召回（余弦相似度）",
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
