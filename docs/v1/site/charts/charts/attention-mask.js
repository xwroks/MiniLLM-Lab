/* 图 17-1　三种注意力结构的掩码形状（3D，三层平面）。
   数据来自 labs/16_encoder_decoder.py 的 chart_data()：因果掩码是同一个 torch.triu，
   编码器自注意力与交叉注意力没有遮蔽，每个位置都看得见全部位置。
   教学点：只有解码器自注意力带因果掩码——每个位置只能看到自己和前面的词，
   生成时绝不能偷看未来。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("attention-mask", {
    dim: "3d",
    data: "attention-mask",
    title: "三种注意力结构的掩码形状",
    axes: {
      x: { label: "key 位置 j", min: -3, max: 3 },
      y: { label: "query 位置 i", min: -3, max: 3 },
      z: { label: "结构层", min: -1, max: 1 },
    },
    teaching:
      "只有解码器自注意力带因果掩码：每个位置只能看到自己和前面的词，"
      + "生成时绝不能偷看未来",
    annotations: [
      {
        id: "encoder",
        at: { series: "encoder", index: 0 },
        label: "编码器自注意力：双向都能看，没有遮蔽",
        tone: "ok",
      },
      {
        id: "causal-visible",
        at: { series: "causal-visible", index: 0 },
        label: "解码器看得见的位置：对角线与下三角",
        tone: "ok",
      },
      {
        id: "causal-masked",
        at: { series: "causal-masked", index: 4 },
        label: "被挡住的位置：这一行不能看右边的词",
        tone: "warn",
      },
      {
        id: "cross",
        at: { series: "cross", index: 0 },
        label: "交叉注意力：query 来自解码器，看全部 encoder token",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "因果掩码下，每个 query 位置能看见几个 key",
      items: function (data) {
        var items = [];
        for (var i = 0; i < data.seq_len; i += 1) {
          var visible = 0;
          for (var j = 0; j < data.seq_len; j += 1) {
            if (j <= i) {
              visible += 1;
            }
          }
          items.push({
            label: "query 位置 " + i,
            value: visible / data.seq_len,
            display: visible + "/" + data.seq_len,
            tone: "default",
          });
        }
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["encoder"] },
      { at: 800, do: "mark", id: "encoder" },
      { at: 1200, do: "callout", id: "encoder" },
      { at: 1800, do: "draw", series: ["causal-visible"] },
      { at: 2200, do: "mark", id: "causal-visible" },
      { at: 2600, do: "callout", id: "causal-visible" },
      { at: 3200, do: "draw", series: ["causal-masked"] },
      { at: 3600, do: "mark", id: "causal-masked" },
      { at: 4000, do: "callout", id: "causal-masked" },
      { at: 4600, do: "draw", series: ["cross"] },
      { at: 5000, do: "mark", id: "cross" },
      { at: 5400, do: "callout", id: "cross" },
      { at: 6000, do: "inset" },
    ],
    prepare: function (data) {
      var size = data.seq_len;
      var half = (size - 1) / 2;
      function place(cell, level, label) {
        var point = [cell[1] - half, half - cell[0], level];
        if (label) {
          point.push(label);
        }
        return point;
      }
      return {
        marks: [
          {
            type: "point3",
            id: "encoder",
            label: "编码器自注意力",
            color: "#16A34A",
            size: 0.07,
            points: data.full.map(function (cell, index) {
              return place(cell, -0.6, index === 0 ? "编码器自注意力" : null);
            }),
          },
          {
            type: "point3",
            id: "causal-visible",
            label: "解码器看得见",
            color: "#3B82F6",
            size: 0.07,
            points: data.visible.map(function (cell, index) {
              return place(cell, 0, index === 0 ? "解码器看得见" : null);
            }),
          },
          {
            type: "point3",
            id: "causal-masked",
            label: "解码器被挡住",
            color: "#DC2626",
            size: 0.07,
            points: data.masked.map(function (cell, index) {
              return place(cell, 0, index === 0 ? "解码器被挡住" : null);
            }),
          },
          {
            type: "point3",
            id: "cross",
            label: "交叉注意力",
            color: "#D97706",
            size: 0.07,
            points: data.full.map(function (cell, index) {
              return place(cell, 0.6, index === 0 ? "交叉注意力" : null);
            }),
          },
        ],
      };
    },
  });
})();
