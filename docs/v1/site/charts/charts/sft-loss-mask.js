/* 图 19-1　SFT 只对助手段计算 loss（2D 掩码条）。
   数据来自 llm_lab/data/prepare.py 的标签规则（prompt=-100）与真实 tokenizer。
   教学点：53 个 token 里只有 10 个参与 loss，前 43 个是 prompt。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("sft-loss-mask", {
    dim: "2d",
    data: "sft-loss-mask",
    title: "SFT：只对助手的回复算 loss",
    axes: {
      x: { label: "token 位置（从左到右）", min: 0, max: 53, ticks: 6 },
      y: { label: "是否计入 loss", min: 0, max: 1, ticks: 2,
        marks: [{ at: 0.5, text: "不计（−100）" }, { at: 1, text: "" }] },
    },
    teaching:
      "53 个 token 里只有 10 个参与 loss（最右那段回复），前 43 个 prompt 全部置 −100",
    annotations: [
      {
        id: "prompt",
        at: { series: "marks", index: 0 },
        label: "system + user 段：label = −100，不计 loss",
        tone: "warn",
      },
      {
        id: "reply",
        at: { series: "marks", index: 1 },
        label: "助手段：label 是真实 token id，只有这里计入 loss",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "这条样本的账本",
      items: function (data) {
        return [
          { label: "总 token", value: 1, display: String(data.tokens.length) },
          { label: "prompt（不计）", value: 0.8, display: String(data.prompt_len), tone: "warn" },
          { label: "回复（计 loss）", value: 1, display: String(data.reply_len), tone: "ok" },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["mask"] },
      { at: 800, do: "mark", id: "prompt" },
      { at: 1200, do: "callout", id: "prompt" },
      { at: 1800, do: "mark", id: "reply" },
      { at: 2200, do: "callout", id: "reply" },
      { at: 2800, do: "inset" },
    ],
    prepare: function (data) {
      var firstReply = data.labels.findIndex(function (value) {
        return value !== -100;
      });
      var cols = data.labels.map(function (value, index) {
        return String(index);
      });
      return {
        marks: [
          {
            /* 一行热力格子：0 = 不计 loss（近白），1 = 计入（深色）。 */
            type: "cells",
            id: "mask",
            label: "是否计入 loss",
            color: "#4F46E5",
            rows: ["loss"],
            cols: cols,
            values: [data.labels.map(function (value) {
              return value === -100 ? 0 : 1;
            })],
          },
          {
            type: "point",
            id: "marks",
            hideLegend: true,
            color: "#DC2626",
            size: 3,
            points: [[0.5, 0.5], [firstReply + 0.5, 0.5]],
          },
        ],
      };
    },
  });
})();
