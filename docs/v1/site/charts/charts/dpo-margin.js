/* 图 20-1　DPO 的 margin：chosen 与 rejected 的对数概率差（2D）。
   数据来自 llm_lab/training/strategies.py 的 dpo_loss 本身。
   教学点：margin 接近 0 的样本最难——模型对两个答案几乎没偏好。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("dpo-margin", {
    dim: "2d",
    data: "dpo-margin",
    title: "margin 越接近 0，样本越难",
    axes: {
      x: { label: "margin（chosen 与 rejected 的对数概率差）", min: -2, max: 2, ticks: 5 },
      y: { label: "DPO 损失", min: 0, max: 1.4, ticks: 5 },
    },
    teaching:
      "margin=0 时损失 0.693：模型还没分出高下；margin=2 时损失降到 0.127",
    annotations: [
      {
        id: "hard",
        at: { series: "loss", index: 5 },
        label: "margin=0：最难的一对，损失最高",
        tone: "warn",
      },
      {
        id: "easy",
        at: { series: "loss", index: 9 },
        label: "margin=2：模型已经分出高下，损失很小",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "各 margin 的损失",
      items: function (data) {
        return data.rows.map(function (row) {
          return {
            label: "margin " + row.margin,
            value: row.loss,
            display: row.loss.toFixed(3),
            tone: row.margin === 0 ? "warn" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["loss"] },
      { at: 800, do: "mark", id: "hard" },
      { at: 1200, do: "callout", id: "hard" },
      { at: 1800, do: "mark", id: "easy" },
      { at: 2200, do: "callout", id: "easy" },
      { at: 2800, do: "inset" },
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
