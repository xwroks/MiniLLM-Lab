/* Figure 21-1 Data quality gates (2D bar chart).
   Data comes from the minimal synthetic sample in experiments/05_data_quality.py:
   7 raw -> 5 after exact dedup -> 4 after decontamination; 2 PII hits, 1 benchmark overlap.
   Teaching point: deduplication, PII redaction, and benchmark decontamination are three
   independent gates, each fixing a different data problem. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("data-quality-funnel", {
    dim: "2d",
    data: "data-quality-funnel",
    autoCallouts: true,
    title: "Three data gates: only 4 of 7 raw samples remain usable",
    axes: {
      x: {
        label: "Data pipeline stage",
        min: 0,
        max: 3,
        ticks: 3,
        marks: [
          { at: 0.5, text: "Raw" },
          { at: 1.5, text: "After exact dedup" },
          { at: 2.5, text: "After decontamination" },
        ],
      },
      y: { label: "Samples", min: 0, max: 8, ticks: 4 },
    },
    teaching:
      "Deduplication first removes duplicate samples (28.6%); the PII scan flags 2 contact details that need redaction; decontamination then drops 1 sample overlapping the benchmark. All three stats must go into the data card — do not look only at the final count.",
    annotations: [
      {
        id: "pii",
        at: { series: "records", index: 0 },
        label: "Raw samples contain 2 PII hits (1 phone number + 1 email): redact them, do not just delete",
        tone: "warn",
      },
      {
        id: "dedup",
        at: { series: "records", index: 1 },
        label: "Dedup: 7 → 5, removing 2 exact duplicates (28.6%)",
        tone: "ok",
      },
      {
        id: "decontam",
        at: { series: "records", index: 2 },
        label: "Decontamination: 5 → 4, 1 sample overlaps the benchmark's 5-grams",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "How many samples remain after each gate",
      items: function (data) {
        return [
          { label: "Raw", value: data.raw / data.raw, display: data.raw + " samples", tone: "default" },
          {
            label: "After dedup",
            value: data.after_dedup / data.raw,
            display: data.after_dedup + " samples",
            tone: "default",
          },
          {
            label: "After decontam",
            value: data.after_decontam / data.raw,
            display: data.after_decontam + " samples",
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["records"], duration: 700 },
      { at: 700, do: "mark", id: "pii", duration: 200 },
      { at: 900, do: "callout", id: "pii", duration: 200 },
      { at: 1600, do: "mark", id: "dedup", duration: 200 },
      { at: 1800, do: "callout", id: "dedup", duration: 200 },
      { at: 2500, do: "mark", id: "decontam", duration: 200 },
      { at: 2700, do: "callout", id: "decontam", duration: 200 },
      { at: 3500, do: "inset", duration: 500 },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "records",
            label: "Samples remaining",
            color: "#4F46E5",
            points: [
              [0.5, data.raw, "", 0.5],
              [1.5, data.after_dedup, "", 0.5],
              [2.5, data.after_decontam, "", 0.5],
            ],
          },
        ],
      };
    },
  });
})();
