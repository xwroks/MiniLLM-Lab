/* 图 25-2　KV Cache 随生成步数线性增长（2D）。
   数据来自 llm_lab/model/architecture.py 的 LLMConfig：
   batch=1、8 层、4 个 KV 头、head_dim=64、fp16，每 token 8192 字节。
   教学点：生成越长缓存越大，但权重不变——这是「显存换时间」的账。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("kv-cache-growth", {
    dim: "2d",
    data: "kv-cache-growth",
    title: "KV Cache：生成越长，缓存越大",
    axes: {
      x: { label: "已生成 token 数", min: 0, max: 512, ticks: 6 },
      y: { label: "KV Cache 显存（MiB，fp16）", min: 0, max: 4.4, ticks: 5 },
    },
    teaching:
      "batch=1、8 层、4 个 KV 头、head_dim=64、fp16：每生成一个 token 缓存涨 8192 字节，512 个 token 时共 4 MiB——权重不变，缓存线性涨",
    annotations: [
      {
        id: "per-token",
        at: { series: "cache", index: 1 },
        label: "每个 token 8192 字节（K 与 V 各一半）",
        tone: "default",
      },
      {
        id: "full",
        at: { series: "cache", index: 16 },
        label: "512 个 token 时 4 MiB：完全是线性的",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "这份配置的账",
      items: function (data) {
        return [
          {
            label: "层数 × KV 头 × 头维",
            display: data.num_layers + " × " + data.num_kv_heads + " × " + data.head_dim,
            value: 1.0,
          },
          {
            label: "每 token 字节（fp16）",
            display: String(data.bytes_per_token),
            value: 1.0,
            tone: "ok",
          },
          {
            label: "max_seq_len 时的缓存",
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
            label: "KV Cache（MiB）",
            color: "#4F46E5",
            points: data.curve,
          },
        ],
      };
    },
  });
})();
