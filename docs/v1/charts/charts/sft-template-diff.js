/* 图 24-2　模板差值法：用两次渲染的差集定位 assistant 段（2D 双行 token 条）。
   数据来自 llm_lab/data/prepare.py 的 preprocess_sft 与仓库自带 tokenizer。
   教学点：prompt 渲染 43 个 token，full 渲染 53 个 token；full 严格以
   prompt 为前缀，多出来的 10 个 token 就是本次 assistant 回复。
   注意：这里说的是「渲染两次」，训练仍然只做一次前向。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("sft-template-diff", {
    dim: "2d",
    hideOrigin: true,
    data: "sft-template-diff",
    title: "模板差值法：用两次渲染的差集定位助手段",
    axes: {
      x: { label: "token 位置（从左到右）", min: 0, max: 53, ticks: 6 },
      y: { label: "渲染结果", min: 0, max: 2, ticks: 2,
        marks: [
          { at: 1.5, text: "prompt 渲染（43）" },
          { at: 0.5, text: "full 渲染（53）" },
        ] },
    },
    teaching:
      "同一个样本用同一套模板渲染两次：prompt 版到当前 assistant 的生成提示为止（含 <|im_start|>assistant 与空 think 块），共 43 个 token；full 版再加上回答正文、<|im_end|> 和换行，共 53 个 token。full 严格以 prompt 为前缀，多出的 10 个 token 就是本次要计 loss 的 assistant 段。",
    annotations: [
      {
        id: "prefix",
        at: { series: "anchors", index: 0 },
        label: "公共前缀：两版的前 43 个 token 完全一致",
        tone: "default",
      },
      {
        id: "diff",
        at: { series: "anchors", index: 1 },
        label: "差集：只在 full 里出现的 10 个 token = 本次 assistant 回复",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "两次渲染的 token 账本",
      items: function (data) {
        var total = data.full_len || 53;
        return [
          { label: "full 渲染", value: 1, display: String(total) },
          { label: "prompt 前缀（不计）", value: data.prompt_len / total,
            display: String(data.prompt_len), tone: "warn" },
          { label: "差集 = 回复（计 loss）", value: data.reply_len / total,
            display: String(data.reply_len), tone: "ok" },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["rows"] },
      { at: 900, do: "mark", id: "prefix" },
      { at: 1300, do: "callout", id: "prefix" },
      { at: 1900, do: "mark", id: "diff" },
      { at: 2300, do: "callout", id: "diff" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      var cols = [];
      var promptCells = [];
      var fullCells = [];
      var promptColors = [];
      var fullColors = [];
      var i;
      for (i = 0; i < data.full_len; i += 1) {
        cols.push(String(i));
        fullCells.push(1);
        fullColors.push(i < data.prompt_len ? "#C7D2FE" : "#4F46E5");
      }
      for (i = 0; i < data.prompt_len; i += 1) {
        promptCells.push(1);
        /* 与 full 行的公共前缀同色：两版前 43 个 token 完全一致；
           只有 full 行多出的 10 格换成深色，读者一眼看到「差集」。 */
        promptColors.push("#C7D2FE");
      }
      return {
        marks: [
          {
            /* 两行左对齐：prompt 行只有前 43 格，full 行多出 10 格。
               差值不是算出来的，是直接「看出来」的。 */
            type: "cells",
            id: "rows",
            label: "token 条",
            color: "#4F46E5",
            rows: ["prompt 渲染（43）", "full 渲染（53）"],
            cols: cols,
            values: [promptCells, fullCells],
            cellColors: [promptColors, fullColors],
          },
          {
            type: "point",
            id: "anchors",
            hideLegend: true,
            color: "#DC2626",
            size: 3,
            points: [[data.prompt_len / 2, 1.5], [data.prompt_len + data.reply_len / 2, 0.5]],
          },
        ],
      };
    },
  });
})();
