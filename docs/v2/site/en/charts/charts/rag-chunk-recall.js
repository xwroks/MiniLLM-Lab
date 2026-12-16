/* Figure 33-2 Chunking, recall, and reranking (2D).
   Data comes from chart_data() in labs/25_rag.py: real chunks and two rounds of ranking.
   Teaching point: recall takes the top few blocks by similarity, and rerank can pick only among
   those blocks — if the right one is not a candidate, it cannot be answered. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("rag-chunk-recall", {
    dim: "2d",
    data: "rag-chunk-recall",
    title: "Recall → rerank: you can choose only from the candidates",
    axes: {
      x: { label: "Candidate documents (leftmost is recall rank 1)", min: 0, max: 8, ticks: 8,
        marks: [
          { at: 0.5, text: "LoRA" }, { at: 1.5, text: "Quantization" },
          { at: 2.5, text: "DPO" }, { at: 3.5, text: "SFT" },
          { at: 4.5, text: "Training" }, { at: 5.5, text: "RAG" },
          { at: 6.5, text: "KV" }, { at: 7.5, text: "Agent" },
        ] },
      /* Recall scores are cosine similarity, while rerank scores are a rule-based
         "coverage + title hit" score; the two scales are not directly comparable, so the chart
         shows only ranks and each stage's own score. */
      y: { label: "Score (two different scales)", min: 0, max: 1.05, ticks: 5 },
    },
    teaching:
      "Recall ranks the top 3 by cosine similarity (LoRA / Quantization / DPO), and rerank picks the top 1 (LoRA) among those three; if the correct document is not among the candidates, rerank cannot save it.",
    annotations: [
      {
        id: "top3",
        at: { series: "recall", index: 0 },
        label: "Recall top 3: only these three blocks enter rerank",
        tone: "ok",
      },
      {
        id: "rerank",
        at: { series: "rerank", index: 0 },
        label: "Rerank rank 1 (LoRA, 1.000): it can only pick from the candidates",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "Candidate funnel for this query",
      items: function (data) {
        var pool = data.recall_order.length;
        var candidates = data.recall_top3.length;
        var top = data.rerank_order[0] || {};
        return [
          {
            label: "Candidate pool",
            value: 1,
            display: pool + " blocks",
          },
          {
            label: "Enter rerank",
            value: candidates / pool,
            display: candidates + " blocks",
          },
          {
            label: "Kept after rerank",
            value: 1 / pool,
            display: "1 block (" + (top.title || "") + " / " + (top.id || "") + ")",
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
            label: "Recall (cosine)",
            color: "#4F46E5",
            size: 7,
            points: data.recall_order.map(function (row, index) {
              return [index + 0.5, row.score];
            }),
          },
          {
            type: "point",
            id: "rerank",
            label: "Rerank (coverage + title hit)",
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
