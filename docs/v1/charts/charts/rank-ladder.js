/* 图 27-1　LoRA 的 rank 阶梯（2D）。
   数据来自 labs/24_lora.py 的 chart_data()：同一个底座 nn.Linear(64, 64) 的真实参数量。
   教学点：rank 翻倍，LoRA 参数翻倍——但底座一个参数都不用动。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("rank-ladder", {
    dim: "2d",
    data: "rank-ladder",
    title: "rank 翻倍，LoRA 参数也翻倍",
    axes: {
      x: { label: "LoRA rank", min: 0, max: 70, ticks: 6,
        marks: [
          { at: 2, text: "r=2" }, { at: 4, text: "r=4" }, { at: 8, text: "r=8" },
          { at: 16, text: "r=16" }, { at: 32, text: "r=32" }, { at: 64, text: "r=64" },
        ] },
      y: { label: "LoRA 参数量（个）", min: 0, max: 560000, ticks: 5 },
    },
    teaching:
      "底座 16781312 个参数一动不动；rank=4 时 LoRA 只要 32768 个（0.1953%），rank=64 时 524288 个（3.1242%）",
    annotations: [
      {
        id: "small",
        at: { series: "params", index: 1 },
        label: "rank=4：32768 个参数，占底座 0.1953%",
        tone: "ok",
      },
      {
        id: "large",
        at: { series: "params", index: 5 },
        label: "rank=64：524288 个参数，已经到 3.1242%",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "各 rank 的参数量与占比",
      items: function (data) {
        return data.ladder.map(function (row) {
          return {
            label: "r=" + row.rank,
            value: row.ratio * 20,
            display: row.lora_params + " 个 · " + row.percent + "%",
            tone: row.rank === 4 ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["params"] },
      { at: 900, do: "mark", id: "small" },
      { at: 1300, do: "callout", id: "small" },
      { at: 1900, do: "mark", id: "large" },
      { at: 2300, do: "callout", id: "large" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "point",
            id: "params",
            label: "LoRA 参数量",
            color: "#4F46E5",
            size: 7,
            points: data.ladder.map(function (row) {
              return [row.rank, row.lora_params];
            }),
          },
        ],
      };
    },
  });
})();
