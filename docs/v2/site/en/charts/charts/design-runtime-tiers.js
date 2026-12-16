/* Figure 41-1 Three runtime tiers (2D).
   Data comes from PROFILE_DEFAULTS in llm_lab/runtime/profiles.py: real tier definitions.
   Teaching point: the three tiers are not arbitrary — the sequence length cap and the
   auto-tune batch cap both scale up with the tier. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("design-runtime-tiers", {
    dim: "2d",
    data: "design-runtime-tiers",
    title: "Three runtime tiers: two limits scale up together",
    axes: {
      x: { label: "Tier", min: 0, max: 3, ticks: 3,
        marks: [{ at: 0.5, text: "minimal" }, { at: 1.5, text: "balanced" }, { at: 2.5, text: "throughput" }] },
      /* The sequence cap (256–1024) and the batch cap (4–128) differ by two orders of magnitude;
         plotting absolute values on the same axis would flatten the batch bars into an invisible sliver.
         Here each is divided by the minimal tier's value, comparing only the relative multiplier;
         absolute values are in the inset. */
      y: { label: "Multiple of minimal", min: 0, max: 36, ticks: 6 },
    },
    teaching:
      "With minimal as 1×: balanced has a 2× sequence cap and an 8× batch cap; throughput is 4× / 32×. Absolute values: 256/4, 512/32, 1024/128 (tokens / batch)",
    annotations: [
      {
        id: "minimal",
        at: { series: "seq", index: 0 },
        label: "minimal: sequence 256 / batch 4, the 1× baseline",
        tone: "default",
      },
      {
        id: "throughput",
        at: { series: "seq", index: 2 },
        label: "throughput: sequence 1024 (4×), batch 128 (32×)",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "All defaults for the three tiers",
      items: function (data) {
        var items = [];
        data.tiers.forEach(function (tier) {
          items.push({
            label: tier.name + " · seq limit",
            value: tier.sequence_length_limit / 1024,
            display: String(tier.sequence_length_limit),
          });
          items.push({
            label: tier.name + " · batch limit",
            value: tier.auto_tune_max_batch / 128,
            display: String(tier.auto_tune_max_batch),
            tone: "ok",
          });
        });
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["seq"] },
      { at: 700, do: "draw", series: ["batch"] },
      { at: 1400, do: "mark", id: "minimal" },
      { at: 1800, do: "callout", id: "minimal" },
      { at: 2400, do: "mark", id: "throughput" },
      { at: 2800, do: "callout", id: "throughput" },
      { at: 3500, do: "inset" },
    ],
    prepare: function (data) {
      /* Two bars side by side instead of stacked: stacking them at the same position would read
         as a stacked bar and hide that the batch cap and sequence cap are two independent knobs.
         The y-axis is a multiple of minimal so both knobs can be compared on one scale. */
      var base = data.tiers[0];
      return {
        marks: [
          {
            type: "bar",
            id: "seq",
            label: "Max sequence length",
            color: "#4F46E5",
            points: data.tiers.map(function (tier, index) {
              return [index + 0.5 - 0.17,
                tier.sequence_length_limit / base.sequence_length_limit, "", 0.28];
            }),
          },
          {
            type: "bar",
            id: "batch",
            label: "Auto-tuned batch cap",
            color: "#D97706",
            points: data.tiers.map(function (tier, index) {
              return [index + 0.5 + 0.17,
                tier.auto_tune_max_batch / base.auto_tune_max_batch, "", 0.28];
            }),
          },
        ],
      };
    },
  });
})();
