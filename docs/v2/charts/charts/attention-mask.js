/* 图 20-2　三种注意力结构的掩码形状（2D 三联 6×6 矩阵）。
   数据来自 labs/16_encoder_decoder.py 的 chart_data()：因果掩码是同一个 torch.triu，
   编码器自注意力与交叉注意力没有遮蔽，每个位置都看得见全部位置。
   教学点：只有解码器自注意力带因果掩码——每个位置只能看到自己和前面的词，
   生成时绝不能偷看未来。用 2D 矩阵而不是 3D 点云，避免多层投影互相遮挡。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("attention-mask", {
    dim: "2d",
    hideOrigin: true,
    data: "attention-mask",
    title: "三种注意力结构的掩码形状",
    axes: {
      x: { label: "key（被关注的词）", min: 0, max: 18, ticks: 6,
        marks: [
          { at: 2.5, text: "编码器（绿=可见）" },
          { at: 8.5, text: "解码器（绿可见 / 红掩码）" },
          { at: 14.5, text: "交叉（橙=可见）" },
        ] },
      y: { label: "query（当前处理的词）", min: 0, max: 6, ticks: 6,
        marks: [
          { at: 5.5, text: "q0" }, { at: 4.5, text: "q1" },
          { at: 3.5, text: "q2" }, { at: 2.5, text: "q3" },
          { at: 1.5, text: "q4" }, { at: 0.5, text: "q5" },
        ] },
    },
    teaching:
      "三块 6×6 矩阵，行是 query、列是 key：绿色 = 可见，红色 = 被掩码，橙色 = 交叉注意力可见。编码器与交叉注意力 36 格全可见；只有解码器自注意力是下三角因果掩码，q_i 只能看 key 0..i。",
    annotations: [
      {
        id: "encoder",
        at: { series: "anchors", index: 0 },
        label: "编码器自注意力：双向都能看，36 格全可见",
        tone: "ok",
      },
      {
        id: "decoder",
        at: { series: "anchors", index: 1 },
        label: "解码器掩码：q1 只能看 key0–1，key2–5 被挡住",
        tone: "warn",
      },
      {
        id: "cross",
        at: { series: "anchors", index: 2 },
        label: "交叉注意力：query 来自解码器，key 是全部 encoder token",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "三块矩阵的可见格数（共 36 格）",
      items: function (data) {
        var visible = data.visible.length;
        var masked = data.masked.length;
        var full = data.full.length;
        return [
          { label: "编码器可见", value: 1, display: full + "/36", tone: "ok" },
          { label: "解码器可见", value: visible / full,
            display: visible + "/36", tone: "ok" },
          { label: "解码器被掩码", value: masked / full,
            display: masked + "/36", tone: "warn" },
          { label: "交叉注意力可见", value: 1, display: full + "/36" },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["masks"] },
      { at: 900, do: "mark", id: "encoder" },
      { at: 1300, do: "callout", id: "encoder" },
      { at: 1900, do: "mark", id: "decoder" },
      { at: 2300, do: "callout", id: "decoder" },
      { at: 2900, do: "mark", id: "cross" },
      { at: 3300, do: "callout", id: "cross" },
      { at: 4000, do: "inset" },
    ],
    prepare: function (data) {
      var size = data.seq_len;
      var cols = [];
      var rows = [];
      var values = [];
      var colors = [];
      var i;
      var j;
      var visibleSet = {};
      var maskedSet = {};
      data.visible.forEach(function (cell) { visibleSet[cell[0] + "," + cell[1]] = true; });
      data.masked.forEach(function (cell) { maskedSet[cell[0] + "," + cell[1]] = true; });
      for (i = 0; i < size * 3; i += 1) {
        cols.push(String(i));
      }
      for (i = 0; i < size; i += 1) {
        rows.push("q" + i);
      }
      for (i = 0; i < size; i += 1) {
        var valueRow = [];
        var colorRow = [];
        for (j = 0; j < size; j += 1) {
          /* 第一块：编码器自注意力，全可见（绿）。 */
          valueRow.push(1);
          colorRow.push("#86EFAC");
        }
        for (j = 0; j < size; j += 1) {
          /* 第二块：解码器掩码自注意力，下三角可见（绿），上三角被掩码（红）。 */
          var allowed = visibleSet[i + "," + j] ? 1 : 0;
          valueRow.push(allowed);
          colorRow.push(maskedSet[i + "," + j] ? "#FCA5A5" : "#86EFAC");
        }
        for (j = 0; j < size; j += 1) {
          /* 第三块：交叉注意力，query 来自解码器、key 来自编码器，全可见（橙）。 */
          valueRow.push(1);
          colorRow.push("#FDBA74");
        }
        values.push(valueRow);
        colors.push(colorRow);
      }
      return {
        marks: [
          {
            /* 一行 18 格 = 三块 6×6 矩阵横向拼接；行是 query，列是 key。 */
            type: "cells",
            id: "masks",
            label: "掩码矩阵（颜色见横轴）",
            color: "#4F46E5",
            rows: rows,
            cols: cols,
            values: values,
            cellColors: colors,
          },
          {
            type: "point",
            id: "anchors",
            hideLegend: true,
            color: "#DC2626",
            size: 3,
            /* 编码器 (q0,key0) / 解码器被掩码 (q1,key3) / 交叉 (q0,key0)。 */
            points: [[2.5, 5.5], [9.5, 4.5], [14.5, 5.5]],
          },
        ],
      };
    },
  });
})();
