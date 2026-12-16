/* Figure 24-1 SFT computes loss only on the assistant turn (2D mask strip).
   Data comes from the label rule in llm_lab/data/prepare.py (prompt=-100) and the real tokenizer.
   Teaching point: only 10 of the 53 tokens count toward the loss; the first 43 are prompt. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("sft-loss-mask", {
    dim: "2d",
    hideOrigin: true,
    data: "sft-loss-mask",
    title: "SFT: compute loss only on the assistant's reply",
    axes: {
      x: { label: "Token position (left to right)", min: 0, max: 53, ticks: 6 },
      y: { label: "Counted in loss", min: 0, max: 1, ticks: 2 },
    },
    teaching:
      "Only 10 of the 53 tokens count toward the loss (the rightmost reply segment); the first 43 prompt tokens are all set to −100",
    annotations: [
      {
        id: "prompt",
        at: { series: "marks", index: 0 },
        label: "First 43 prompt tokens (system + user + assistant generation prompt): label = −100, not counted in the loss",
        tone: "warn",
      },
      {
        id: "reply",
        at: { series: "marks", index: 1 },
        label: "The assistant's 10 tokens (including <|im_end|>): their labels are real ids; only these count toward the loss",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Token ledger for this sample",
      items: function (data) {
        /* Inset bars are normalized to 0–1: all must share the same denominator, or the
           10-token reply would look as long as the 53-token total. */
        var total = data.tokens.length;
        return [
          { label: "Total tokens", value: 1, display: String(total) },
          { label: "Prompt (ignored)", value: data.prompt_len / total,
            display: String(data.prompt_len), tone: "warn" },
          { label: "Reply (counts in loss)", value: data.reply_len / total,
            display: String(data.reply_len), tone: "ok" },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["mask"] },
      { at: 800, do: "mark", id: "prompt" },
      { at: 1200, do: "callout", id: "prompt" },
      { at: 1800, do: "mark", id: "reply" },
      { at: 2200, do: "callout", id: "reply" },
      { at: 2800, do: "inset" },
    ],
    prepare: function (data) {
      var firstReply = data.labels.findIndex(function (value) {
        return value !== -100;
      });
      var cols = data.labels.map(function (value, index) {
        return String(index);
      });
      return {
        marks: [
          {
            /* One row of heatmap cells: 0 = not counted in loss (near white), 1 = counted (dark). */
            type: "cells",
            id: "mask",
            label: "Counted in loss",
            color: "#4F46E5",
            rows: ["loss"],
            cols: cols,
            values: [data.labels.map(function (value) {
              return value === -100 ? 0 : 1;
            })],
          },
          {
            type: "point",
            id: "marks",
            hideLegend: true,
            color: "#DC2626",
            size: 3,
            points: [[0.5, 0.5], [firstReply + 0.5, 0.5]],
          },
        ],
      };
    },
  });
})();
