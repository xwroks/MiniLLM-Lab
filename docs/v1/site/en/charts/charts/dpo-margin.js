/* Figure 25-2 DPO margin: the log-probability gap between chosen and rejected (2D).
   Data comes from dpo_loss itself in llm_lab/training/strategies.py.
   Teaching point: the more negative the margin, the larger the loss; margin=0 means
   "no preference", but it is not the hardest case. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("dpo-margin", {
    dim: "2d",
    data: "dpo-margin",
    title: "The more negative the margin, the larger the DPO loss",
    axes: {
      x: { label: "margin (log-prob gap between chosen and rejected)", min: -2, max: 2, ticks: 5 },
      /* At margin=-2 the loss is 2.127, so the y-axis must contain the whole curve;
         the earlier 1.4 would clip the entire hardest negative-margin section. */
      y: { label: "DPO loss", min: 0, max: 2.2, ticks: 6 },
    },
    teaching:
      "At margin=-2 the loss is 2.127 (hardest); at margin=0 it is 0.693, meaning the model cannot tell the two apart; at margin=2 it drops to 0.127",
    annotations: [
      {
        id: "hard",
        at: { series: "loss", index: 0 },
        label: "margin=-2: loss 2.127, the model ranks rejected higher — this is the hardest case",
        tone: "warn",
      },
      {
        id: "neutral",
        at: { series: "loss", index: 5 },
        label: "margin=0: loss 0.693, the model has no preference between the two answers",
        tone: "default",
      },
      {
        id: "easy",
        at: { series: "loss", index: 10 },
        label: "margin=2: loss 0.127, the model already prefers chosen",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Loss at each margin",
      items: function (data) {
        var worst = Math.max.apply(null, data.rows.map(function (row) { return row.loss; }));
        return data.rows.map(function (row) {
          return {
            label: "margin " + row.margin,
            value: row.loss / worst,
            display: row.loss.toFixed(3),
            tone: row.margin < 0 ? "warn" : row.margin === 0 ? "default" : "ok",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["loss"] },
      { at: 800, do: "mark", id: "hard" },
      { at: 1200, do: "callout", id: "hard" },
      { at: 1800, do: "mark", id: "neutral" },
      { at: 2200, do: "callout", id: "neutral" },
      { at: 2800, do: "mark", id: "easy" },
      { at: 3200, do: "callout", id: "easy" },
      { at: 3800, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "line",
            id: "loss",
            label: "DPO loss",
            color: "#4F46E5",
            points: data.rows.map(function (row) {
              return [row.margin, row.loss];
            }),
          },
        ],
      };
    },
  });
})();
