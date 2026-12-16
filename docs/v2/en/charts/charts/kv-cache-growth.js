/* Figure 26-2 KV cache grows linearly with generation steps (2D).
   Data comes from LLMConfig in llm_lab/model/architecture.py:
   batch=1, 8 layers, 4 KV heads, head_dim=64, fp16 — 8192 bytes per token.
   Teaching point: longer generation means a larger cache while the weights stay fixed —
   this is the "trade GPU memory for time" accounting. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("kv-cache-growth", {
    dim: "2d",
    data: "kv-cache-growth",
    title: "KV cache: longer generation, larger cache",
    axes: {
      x: { label: "Generated tokens", min: 0, max: 512, ticks: 6 },
      y: { label: "KV cache memory (MiB, fp16)", min: 0, max: 4.4, ticks: 5 },
    },
    teaching:
      "batch=1, 8 layers, 4 KV heads, head_dim=64, fp16: each generated token adds 8192 bytes to the cache, for 4 MiB total at 512 tokens — the weights stay fixed and the cache grows linearly",
    annotations: [
      {
        id: "per-token",
        at: { series: "cache", index: 1 },
        label: "8192 bytes per token (half for K, half for V)",
        tone: "default",
      },
      {
        id: "full",
        at: { series: "cache", index: 16 },
        label: "At 512 tokens, 4 MiB: perfectly linear",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "The numbers for this configuration",
      items: function (data) {
        return [
          {
            label: "Layers × KV heads × head dim",
            display: data.num_layers + " × " + data.num_kv_heads + " × " + data.head_dim,
            value: 1.0,
          },
          {
            label: "Bytes per token (fp16)",
            display: String(data.bytes_per_token),
            value: 1.0,
            tone: "ok",
          },
          {
            label: "Cache at max_seq_len",
            display: data.at_full + " MiB",
            value: 1.0,
            tone: "warn",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["cache"] },
      { at: 800, do: "mark", id: "per-token" },
      { at: 1200, do: "callout", id: "per-token" },
      { at: 1800, do: "mark", id: "full" },
      { at: 2200, do: "callout", id: "full" },
      { at: 2800, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "line",
            id: "cache",
            label: "KV cache (MiB)",
            color: "#4F46E5",
            points: data.curve,
          },
        ],
      };
    },
  });
})();
