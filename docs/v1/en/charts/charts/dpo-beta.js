/* Figure 25-3 Three β values for DPO (2D).
   Data comes from dpo_loss in llm_lab/training/strategies.py (only beta changes).
   Teaching point: smaller β makes the loss "flatter" and pushes harder; larger β is more
   conservative — the same margin, three personalities. */
(function () {
  "use strict";

  var COLORS = { "0.1": "#DC2626", "0.3": "#D97706", "0.7": "#4F46E5" };

  window.LLMLabChart.registerChart("dpo-beta", {
    dim: "2d",
    data: "dpo-beta",
    title: "β sets the personality of DPO",
    axes: {
      x: { label: "margin", min: 0, max: 4, ticks: 5 },
      y: { label: "DPO loss", min: 0, max: 1.5, ticks: 5 },
    },
    teaching:
      "At the same margin=0.5: loss 0.6685 at β=0.1, 0.6210 at β=0.3, 0.5334 at β=0.7 — larger β is more conservative",
    annotations: [
      {
        id: "small",
        at: { series: "β=0.1", index: 1 },
        label: "β=0.1: the usual starting point; learns fast, watch KL",
        tone: "ok",
      },
      {
        id: "large",
        at: { series: "β=0.7", index: 1 },
        label: "β=0.7: a strong constraint that may underfit",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Loss for the three β values at the same margin",
      items: function (data) {
        var items = [];
        data.rows.forEach(function (row) {
          items.push({
            label: "β=" + row.beta + " · margin=" + row.points[1][0],
            value: row.points[1][1],
            display: row.points[1][1].toFixed(3),
            tone: row.beta === 0.1 ? "ok" : "default",
          });
        });
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["β=0.1"] },
      { at: 700, do: "draw", series: ["β=0.3"] },
      { at: 1400, do: "draw", series: ["β=0.7"] },
      { at: 2100, do: "mark", id: "small" },
      { at: 2500, do: "callout", id: "small" },
      { at: 3100, do: "mark", id: "large" },
      { at: 3500, do: "callout", id: "large" },
      { at: 4100, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: data.rows.map(function (row) {
          return {
            type: "line",
            id: "β=" + row.beta,
            label: "β=" + row.beta,
            color: COLORS[String(row.beta)],
            points: row.points,
          };
        }),
      };
    },
  });
})();
