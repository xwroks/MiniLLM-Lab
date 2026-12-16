/* Figure 24-2 Template diff: isolate the assistant segment from two renders' difference (2D two-row token strip).
   Data comes from preprocess_sft in llm_lab/data/prepare.py and the repository tokenizer.
   Teaching point: rendering the prompt gives 43 tokens and rendering the full conversation gives 53;
   full is strictly prefixed by prompt, and the extra 10 tokens are this assistant reply.
   Note: this describes rendering twice; training still runs only one forward pass. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("sft-template-diff", {
    dim: "2d",
    hideOrigin: true,
    data: "sft-template-diff",
    title: "Template diff: isolate the assistant segment from two renders",
    axes: {
      x: { label: "Token position (left to right)", min: 0, max: 53, ticks: 6 },
      y: { label: "Render", min: 0, max: 2, ticks: 2,
        marks: [
          { at: 1.5, text: "Prompt render (43)" },
          { at: 0.5, text: "Full render (53)" },
        ] },
    },
    teaching:
      "The same sample is rendered twice with the same template: the prompt version stops at the current assistant's generation prompt (including <|im_start|>assistant and the empty think block), 43 tokens in total; the full version adds the reply body, <|im_end|>, and the newline, for 53 tokens in total. Full is strictly prefixed by prompt, and the extra 10 tokens are the assistant segment that counts toward the loss.",
    annotations: [
      {
        id: "prefix",
        at: { series: "anchors", index: 0 },
        label: "Common prefix: the first 43 tokens are identical in both renders",
        tone: "default",
      },
      {
        id: "diff",
        at: { series: "anchors", index: 1 },
        label: "Difference: the 10 tokens that appear only in full = this assistant reply",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Token ledger for the two renders",
      items: function (data) {
        var total = data.full_len || 53;
        return [
          { label: "Full render", value: 1, display: String(total) },
          { label: "Prompt prefix (ignored)", value: data.prompt_len / total,
            display: String(data.prompt_len), tone: "warn" },
          { label: "Difference = reply", value: data.reply_len / total,
            display: String(data.reply_len), tone: "ok" },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["rows"] },
      { at: 900, do: "mark", id: "prefix" },
      { at: 1300, do: "callout", id: "prefix" },
      { at: 1900, do: "mark", id: "diff" },
      { at: 2300, do: "callout", id: "diff" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      var cols = [];
      var promptCells = [];
      var fullCells = [];
      var promptColors = [];
      var fullColors = [];
      var i;
      for (i = 0; i < data.full_len; i += 1) {
        cols.push(String(i));
        fullCells.push(1);
        fullColors.push(i < data.prompt_len ? "#C7D2FE" : "#4F46E5");
      }
      for (i = 0; i < data.prompt_len; i += 1) {
        promptCells.push(1);
        /* Same color as the common prefix in the full row: the first 43 tokens are identical
           in both renders; only the 10 extra cells in the full row switch to the dark color,
           so readers see the difference at a glance. */
        promptColors.push("#C7D2FE");
      }
      return {
        marks: [
          {
            /* The two rows are left-aligned: the prompt row has only the first 43 cells, and
               the full row has 10 more. The difference is not computed; it is simply seen. */
            type: "cells",
            id: "rows",
            label: "Token strips",
            color: "#4F46E5",
            rows: ["Prompt render (43)", "Full render (53)"],
            cols: cols,
            values: [promptCells, fullCells],
            cellColors: [promptColors, fullColors],
          },
          {
            type: "point",
            id: "anchors",
            hideLegend: true,
            color: "#DC2626",
            size: 3,
            points: [[data.prompt_len / 2, 1.5], [data.prompt_len + data.reply_len / 2, 0.5]],
          },
        ],
      };
    },
  });
})();
