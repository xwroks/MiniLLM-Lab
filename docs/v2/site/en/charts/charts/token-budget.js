/* Figure 12-3 Token budget for a 1000-character document (2D bar chart).
   Data comes from the estimate in scripts/export_chart_data.py: 1000 characters × 0.3/0.5/0.8/1.2 tokens per character,
   and the number of documents that fit in an 8K window computed by integer division of 8192 tokens.
   0.3 is near the measured range of the three English sentences in this chapter (about 0.22–0.33 tokens/character);
   0.5 and 0.8 are illustrative scenarios; 1.2 is a conservative estimate for code and rare symbols.
   The chart distinguishes measured vs. estimated points.
   Teaching point: the same 1000 characters can differ 4× in token count; window capacity drops from 27 to 6 documents,
   so context, billing, and truncation must all be estimated from the actual tokenizer's output. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("token-budget", {
    dim: "2d",
    data: "token-budget",
    /* Let the timeline auto-play annotations in ratio order (0.3→1.2); other charts do not
       auto-show callouts by default. */
    autoCallouts: true,
    title: "Finer splits, more tokens for the same 1000 characters",
    axes: {
      x: {
        label: "Split granularity (tokens / character)",
        min: 0,
        max: 4,
        ticks: 4,
        marks: [
          { at: 0.5, text: "0.3 measured" },
          { at: 1.5, text: "0.5 illustrative" },
          { at: 2.5, text: "0.8 illustrative" },
          { at: 3.5, text: "1.2 estimate" },
        ],
      },
      y: { label: "Token count", min: 0, max: 1400, ticks: 7 },
    },
    teaching:
      "The animation runs from coarse to fine splits: with the character count fixed at 1000, 0.3→1.2 tokens/character raises the token count from 300 to 1200, and the number of documents that fit in an 8K window drops from 27 to 6. 0.3 is near the measured range of this chapter's three English sentences (0.22–0.33 tokens/character); 0.5 and 0.8 are illustrative scenarios; 1.2 is a conservative estimate for code and rare symbols. Actual values always depend on the tokenizer you have.",
    annotations: [
      {
        id: "ratio-0-3",
        at: { series: "tokens", index: 0 },
        label: "0.3 tokens/character: a 1000-character document is about 300 tokens; an 8K window holds 27 documents (near the English sentences' measured range)",
        tone: "ok",
      },
      {
        id: "ratio-0-5",
        at: { series: "tokens", index: 1 },
        label: "0.5 tokens/character: about 500 tokens; an 8K window holds 16 documents (illustrative scenario)",
        tone: "default",
      },
      {
        id: "ratio-0-8",
        at: { series: "tokens", index: 2 },
        label: "0.8 tokens/character: about 800 tokens; an 8K window holds 10 documents (illustrative scenario)",
        tone: "default",
      },
      {
        id: "ratio-1-2",
        at: { series: "tokens", index: 3 },
        label: "1.2 tokens/character: about 1200 tokens; an 8K window holds only 6 documents (conservative estimate for code and rare symbols)",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "How many 1000-character documents fit in an 8K window",
      items: function (data) {
        var maxDocs = Math.max.apply(
          null,
          data.rows.map(function (row) {
            return row.docs_fit;
          })
        );
        return data.rows.map(function (row) {
          return {
            label: row.ratio + " tokens/char",
            value: row.docs_fit / maxDocs,
            display: row.docs_fit + " docs",
            tone: row.docs_fit <= 6 ? "warn" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["tokens"], duration: 800 },
      { at: 800, do: "mark", id: "ratio-0-3", duration: 200 },
      { at: 1000, do: "callout", id: "ratio-0-3", duration: 200 },
      { at: 1700, do: "mark", id: "ratio-0-5", duration: 200 },
      { at: 1900, do: "callout", id: "ratio-0-5", duration: 200 },
      { at: 2600, do: "mark", id: "ratio-0-8", duration: 200 },
      { at: 2800, do: "callout", id: "ratio-0-8", duration: 200 },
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
            label: "Tokens for 1000 chars",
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
