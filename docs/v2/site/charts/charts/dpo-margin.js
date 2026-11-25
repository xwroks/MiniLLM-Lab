/* 图 20-2　DPO 的 margin：chosen 与 rejected 的对数概率差（2D）。
   数据来自 llm_lab/training/strategies.py 的 dpo_loss 本身。
   教学点：margin 越负损失越大；margin=0 是「不分高下」，但不是最难。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("dpo-margin", {
    dim: "2d",
    data: "dpo-margin",
    title: "margin 越负，DPO 损失越大",
    axes: {
      x: { label: "margin（chosen 与 rejected 的对数概率差）", min: -2, max: 2, ticks: 5 },
      /* margin=-2 时损失 2.127，y 轴必须把整条曲线装下；
         原来的 1.4 会把最难的负 margin 整段裁掉。 */
      y: { label: "DPO 损失", min: 0, max: 2.2, ticks: 6 },
    },
    teaching:
      "margin=-2 时损失 2.127（最难）；margin=0 时 0.693，只是模型不分高下；margin=2 时降到 0.127",
    annotations: [
      {
        id: "hard",
        at: { series: "loss", index: 0 },
        label: "margin=-2：损失 2.127，模型把 rejected 排得更高——这才是最难",
        tone: "warn",
      },
      {
        id: "neutral",
        at: { series: "loss", index: 5 },
        label: "margin=0：损失 0.693，模型对两个答案不分高下",
        tone: "default",
      },
      {
        id: "easy",
        at: { series: "loss", index: 10 },
        label: "margin=2：损失 0.127，模型已经偏好 chosen",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "各 margin 的损失",
      items: function (data) {
        var worst = Math.max.apply(null, data.rows.map(function (row) { return row.loss; }));
        return data.rows.map(function (row) {
          return {
            label: "margin " + row.margin,
            value: row.loss / worst,
            display: row.loss.toFixed(3),
            tone: row.margin < 0 ? "warn" : row.margin === 0 ? "default" : "ok",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["loss"] },
      { at: 800, do: "mark", id: "hard" },
      { at: 1200, do: "callout", id: "hard" },
      { at: 1800, do: "mark", id: "neutral" },
      { at: 2200, do: "callout", id: "neutral" },
      { at: 2800, do: "mark", id: "easy" },
      { at: 3200, do: "callout", id: "easy" },
      { at: 3800, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "line",
            id: "loss",
            label: "DPO 损失",
            color: "#4F46E5",
            points: data.rows.map(function (row) {
              return [row.margin, row.loss];
            }),
          },
        ],
      };
    },
  });
})();
