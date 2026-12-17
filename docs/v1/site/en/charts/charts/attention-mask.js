/* Figure 20-2 Mask shapes of three attention architectures (2D triptych of 6×6 matrices).
   Data comes from chart_data() in labs/16_encoder_decoder.py: the causal mask is the same torch.triu,
   and encoder self-attention and cross-attention have no mask — every position sees all positions.
   Teaching point: only decoder self-attention has a causal mask — each position can see only itself
   and earlier words, so generation must never peek at the future. A 2D matrix is used instead of a
   3D point cloud to avoid multi-layer projections occluding each other. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("attention-mask", {
    dim: "2d",
    hideOrigin: true,
    data: "attention-mask",
    title: "Mask shapes of three attention architectures",
    axes: {
      x: { label: "key (word being attended to)", min: 0, max: 18, ticks: 6,
        marks: [
          { at: 2.5, text: "Encoder (green = visible)" },
          { at: 8.5, text: "Decoder (green visible / red masked)" },
          { at: 14.5, text: "Cross (orange = visible)" },
        ] },
      y: { label: "query (word being processed)", min: 0, max: 6, ticks: 6,
        marks: [
          { at: 5.5, text: "q0" }, { at: 4.5, text: "q1" },
          { at: 3.5, text: "q2" }, { at: 2.5, text: "q3" },
          { at: 1.5, text: "q4" }, { at: 0.5, text: "q5" },
        ] },
    },
    teaching:
      "Three 6×6 matrices, rows are queries and columns are keys: green = visible, red = masked, orange = visible in cross-attention. Encoder and cross-attention show all 36 cells; only decoder self-attention is a lower-triangular causal mask, where q_i can see only keys 0..i.",
    annotations: [
      {
        id: "encoder",
        at: { series: "anchors", index: 0 },
        label: "Encoder self-attention: visible both ways, all 36 cells",
        tone: "ok",
      },
      {
        id: "decoder",
        at: { series: "anchors", index: 1 },
        label: "Decoder mask: q1 sees only keys 0–1, keys 2–5 are blocked",
        tone: "warn",
      },
      {
        id: "cross",
        at: { series: "anchors", index: 2 },
        label: "Cross-attention: queries come from the decoder, keys are all encoder tokens",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "Visible cells in the three matrices (36 cells total)",
      items: function (data) {
        var visible = data.visible.length;
        var masked = data.masked.length;
        var full = data.full.length;
        return [
          { label: "Encoder visible", value: 1, display: full + "/36", tone: "ok" },
          { label: "Decoder visible", value: visible / full,
            display: visible + "/36", tone: "ok" },
          { label: "Decoder masked", value: masked / full,
            display: masked + "/36", tone: "warn" },
          { label: "Cross-attention visible", value: 1, display: full + "/36" },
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
          /* Block 1: encoder self-attention, everything visible (green). */
          valueRow.push(1);
          colorRow.push("#86EFAC");
        }
        for (j = 0; j < size; j += 1) {
          /* Block 2: decoder masked self-attention, lower triangle visible (green),
             upper triangle masked (red). */
          var allowed = visibleSet[i + "," + j] ? 1 : 0;
          valueRow.push(allowed);
          colorRow.push(maskedSet[i + "," + j] ? "#FCA5A5" : "#86EFAC");
        }
        for (j = 0; j < size; j += 1) {
          /* Block 3: cross-attention, queries from the decoder and keys from the encoder,
             everything visible (orange). */
          valueRow.push(1);
          colorRow.push("#FDBA74");
        }
        values.push(valueRow);
        colors.push(colorRow);
      }
      return {
        marks: [
          {
            /* One row of 18 cells = three 6×6 matrices tiled horizontally;
               rows are queries and columns are keys. */
            type: "cells",
            id: "masks",
            label: "Mask matrices (colors explained on the x-axis)",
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
            /* Encoder (q0,key0) / decoder masked (q1,key3) / cross (q0,key0). */
            points: [[2.5, 5.5], [9.5, 4.5], [14.5, 5.5]],
          },
        ],
      };
    },
  });
})();
