/* Figure 37-2 KV cache grows with context length (2D).
   Data comes from chart_data() in labs/29_long_context.py: the same kv_cache_bytes.
   Teaching point: for a model with 32 layers / 32 heads / head_dim 128 and 13 GiB of weights,
   the KV cache is about 64 GiB at 128K context — 4.92× the weights. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("kv-cache-scaling", {
    dim: "2d",
    data: "kv-cache-scaling",
    title: "Longer context, more GPU memory for the KV cache",
    axes: {
      x: { label: "Context length (tokens)", min: 0, max: 131072, ticks: 5 },
      y: { label: "Memory (GiB)", min: 0, max: 70, ticks: 5 },
    },
    teaching:
      "At 128K context the KV cache is about 64 GiB, 4.92× the 13 GiB of weights",
    annotations: [
      {
        id: "cross",
        at: { series: "kv", index: 3 },
        label: "By 64K the KV cache already exceeds the weights",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "KV cache / weights ratio at each length (GiB)",
      items: function (data) {
        /* The inset bars must be normalized by the maximum ratio: passing 2.46 / 4.92 directly
           would clamp them to 100%, making the two lengths look equally long and hiding that
           128K is twice 64K. */
        var maxRatio = Math.max.apply(null, data.rows.map(function (row) {
          return row.ratio;
        }));
        return data.rows.map(function (row) {
          return {
            label: row.seq_len + " tokens",
            value: row.ratio / maxRatio,
            display: row.kv_gib + " / " + row.weight_gb + " GiB",
            tone: row.ratio > 1 ? "warn" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["kv"] },
      { at: 900, do: "mark", id: "cross" },
      { at: 1300, do: "callout", id: "cross" },
      { at: 2000, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "line",
            id: "kv",
            label: "KV cache (GiB)",
            color: "#4F46E5",
            points: data.rows.map(function (row) {
              return [row.seq_len, row.kv_gib];
            }),
          },
          {
            type: "line",
            id: "weights",
            label: "Weights (13 GiB)",
            color: "#DC2626",
            points: data.rows.map(function (row) {
              return [row.seq_len, row.weight_gb];
            }),
          },
        ],
      };
    },
  });
})();
