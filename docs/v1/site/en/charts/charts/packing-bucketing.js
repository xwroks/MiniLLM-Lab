/* Figure 22-3 Length bucketing cuts padding waste (2D).
   Data comes from chart_data() in labs/34_data_pipeline.py: the same data and the same padding-ratio definition.
   Teaching point: random sampling must pad every group to its longest sample, while length bucketing
   reduces waste sharply. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("packing-bucketing", {
    dim: "2d",
    data: "packing-bucketing",
    title: "Random sampling vs length bucketing",
    axes: {
      x: { label: "Sampling method", min: 0, max: 2, ticks: 2,
        marks: [{ at: 0.5, text: "Random" }, { at: 1.5, text: "Bucketed" }] },
      y: { label: "Padding share of slots", min: 0, max: 1, ticks: 5 },
    },
    teaching:
      "Random sampling spends about 40.1% of slots on padding; bucketing by length brings that down to 6.2% — the same data needs far less padding",
    annotations: [
      {
        id: "random",
        at: { series: "ratio", index: 0 },
        label: "Random: every group pads to its longest sample, so waste is high",
        tone: "warn",
      },
      {
        id: "bucket",
        at: { series: "ratio", index: 1 },
        label: "Bucketed: similar lengths are grouped together, so less padding is needed",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Same data, two sampling methods",
      items: function (data) {
        return [
          {
            label: "Random-sampling padding",
            value: data.random_ratio,
            display: (data.random_ratio * 100).toFixed(1) + "%",
            tone: "warn",
          },
          {
            label: "Bucketed padding",
            value: data.bucket_ratio,
            display: (data.bucket_ratio * 100).toFixed(1) + "%",
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["ratio"] },
      { at: 800, do: "mark", id: "random" },
      { at: 1200, do: "callout", id: "random" },
      { at: 1800, do: "mark", id: "bucket" },
      { at: 2200, do: "callout", id: "bucket" },
      { at: 2800, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "ratio",
            label: "Padding share",
            color: "#4F46E5",
            points: [
              [0.5, data.random_ratio, "", 0.6],
              [1.5, data.bucket_ratio, "", 0.6],
            ],
          },
        ],
      };
    },
  });
})();
