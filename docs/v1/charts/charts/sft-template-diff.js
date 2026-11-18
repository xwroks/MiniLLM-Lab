/* 图 19-2　模板差值法：整句一次前向，只算助手段（2D）。
   数据来自 llm_lab/data/prepare.py 的标签规则与真实 tokenizer。
   教学点：不用前向两次；把 prompt 段 label 置 -100，一次前向就够。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("sft-template-diff", {
    dim: "2d",
    data: "sft-template-diff",
    title: "模板差值法：一次前向，段级掩码",
    axes: {
      x: { label: "段", min: -0.5, max: 2.5, ticks: 3,
        marks: [{ at: 0, text: "整句" }, { at: 1, text: "prompt（掩掉）" }, { at: 2, text: "回复（计 loss）" }] },
      y: { label: "token 数", min: 0, max: 60, ticks: 6 },
    },
    teaching:
      "整句 53 个 token：43 个 prompt 被掩掉、10 个回复计入——前向只跑一次",
    annotations: [
      {
        id: "full",
        at: { series: "segments", index: 0 },
        label: "整句 53 个 token 一次前向",
        tone: "default",
      },
      {
        id: "reply",
        at: { series: "segments", index: 2 },
        label: "其中 10 个回复 token 参与 loss",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "一次前向的账本",
      items: function (data) {
        return [
          { label: "整句", value: 1, display: String(data.full_len) },
          {
            label: "掩掉的 prompt",
            value: data.ignored / data.full_len,
            display: String(data.ignored),
            tone: "warn",
          },
          {
            label: "计 loss 的回复",
            value: data.counted / data.full_len,
            display: String(data.counted),
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["segments"] },
      { at: 800, do: "mark", id: "full" },
      { at: 1200, do: "callout", id: "full" },
      { at: 1800, do: "mark", id: "reply" },
      { at: 2200, do: "callout", id: "reply" },
      { at: 2800, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "segments",
            label: "段的长度",
            color: "#4F46E5",
            points: [
              [0, data.full_len, "整句", 0.6],
              [1, data.ignored, "prompt（掩掉）", 0.6],
              [2, data.counted, "回复（计 loss）", 0.6],
            ],
          },
        ],
      };
    },
  });
})();
