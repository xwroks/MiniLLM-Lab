/* Figure 19-4 Character count ≠ token count (2D grouped bar chart).
   Data comes from the real encodings produced by scripts/export_chart_data.py with the project tokenizer.
   Teaching point: characters and tokens have no fixed ratio; common words can merge, while numbers,
   emoji, and accented or rare characters split into several tokens. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("tokenizer-counts", {
    dim: "2d",
    data: "tokenizer-counts",
    title: "Character count ≠ token count: the same text, different splits",
    axes: {
      x: { label: "Sample text", min: 0, max: 6, ticks: 6,
        marks: [
          { at: 0.5, text: "Common sentence" }, { at: 1.5, text: "Short phrase" },
          { at: 2.5, text: "Year" }, { at: 3.5, text: "Decimal" },
          { at: 4.5, text: "Emoji" }, { at: 5.5, text: "Accented word" },
        ] },
      y: { label: "Count", min: 0, max: 30, ticks: 7 },
    },
    teaching:
      "The same text has no fixed characters-to-tokens ratio: 'I love artificial intelligence' is 30 characters but only 4 tokens; 😊 is 1 character but takes 3 tokens; 'café' is 4 characters and 3 tokens.",
    annotations: [
      {
        id: "emoji",
        at: { series: "tokens", index: 4 },
        label: "😊 is only 1 character, yet it falls back to 3 byte tokens",
        tone: "warn",
      },
      {
        id: "rare",
        at: { series: "tokens", index: 5 },
        label: "Accented word 'café': 4 characters → 3 tokens; do not estimate the window from character count alone",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Character count → token count (project tokenizer)",
      items: function (data) {
        var maxTokens = Math.max.apply(null, data.samples.map(function (sample) {
          return sample.tokens;
        }));
        return data.samples.map(function (sample) {
          return {
            label: sample.label,
            /* Inset bar widths are normalized to 0–1, so do not pass raw token counts directly. */
            value: sample.tokens / maxTokens,
            display: sample.chars + " → " + sample.tokens,
            tone: sample.tokens > sample.chars ? "warn" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["chars"] },
      { at: 700, do: "draw", series: ["tokens"] },
      { at: 1500, do: "mark", id: "emoji" },
      { at: 1900, do: "callout", id: "emoji" },
      { at: 2500, do: "mark", id: "rare" },
      { at: 2900, do: "callout", id: "rare" },
      { at: 3500, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "chars",
            label: "Characters",
            color: "#94A3B8",
            points: data.samples.map(function (sample, index) {
              return [index + 0.36, sample.chars, "", 0.28];
            }),
          },
          {
            type: "bar",
            id: "tokens",
            label: "Tokens",
            color: "#4F46E5",
            points: data.samples.map(function (sample, index) {
              return [index + 0.64, sample.tokens, "", 0.28];
            }),
          },
        ],
      };
    },
  });
})();
