/* 图 32-2　KV Cache 随上下文长度增长（2D）。
   数据来自 labs/29_long_context.py 的 chart_data()：同一个 kv_cache_bytes。
   教学点：32 层 / 32 头 / head_dim 128 的模型，权重 13 GiB；上下文到 128K 时 KV Cache 约 64 GiB——是权重的 4.92 倍。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("kv-cache-scaling", {
    dim: "2d",
    data: "kv-cache-scaling",
    title: "上下文越长，KV Cache 越吃显存",
    axes: {
      x: { label: "上下文长度（token）", min: 0, max: 131072, ticks: 5 },
      y: { label: "显存（GiB）", min: 0, max: 70, ticks: 5 },
    },
    teaching:
      "128K 上下文时 KV Cache 约 64 GiB，是 13 GiB 权重的 4.92 倍",
    annotations: [
      {
        id: "cross",
        at: { series: "kv", index: 3 },
        label: "64K 时 KV Cache 就已经超过权重",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "各长度下的 KV / 权重之比",
      items: function (data) {
        /* inset 条形必须按最大 ratio 归一：直接传 2.46 / 4.92 会被钳到 100%，
           两个长度看起来一样长，读不出「128K 是 64K 的两倍」。 */
        var maxRatio = Math.max.apply(null, data.rows.map(function (row) {
          return row.ratio;
        }));
        return data.rows.map(function (row) {
          return {
            label: row.seq_len + " token",
            value: row.ratio / maxRatio,
            display: row.kv_gib + " GiB · 权重 " + row.weight_gb + " GiB",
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
            label: "KV Cache（GiB）",
            color: "#4F46E5",
            points: data.rows.map(function (row) {
              return [row.seq_len, row.kv_gib];
            }),
          },
          {
            type: "line",
            id: "weights",
            label: "权重（13 GiB）",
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
