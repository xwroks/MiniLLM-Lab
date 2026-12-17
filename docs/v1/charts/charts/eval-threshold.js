/* 图 31-1　阈值放宽：precision 降、recall 升（2D）。
   数据来自 labs/23_evaluation.py 的 chart_data()：同一批 100 条样本扫 9 个阈值。
   教学点：阈值不是"调好就固定"的旋钮——它决定你更怕误报还是漏报。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("eval-threshold", {
    dim: "2d",
    data: "eval-threshold",
    title: "阈值一动，两条曲线就交叉",
    axes: {
      x: { label: "判定阈值", min: 0, max: 1, ticks: 6 },
      y: { label: "指标", min: 0, max: 1.05, ticks: 6 },
    },
    teaching:
      "阈值 0.9 时 precision=1、recall=0.2；降到 0.1 后 recall 涨到 1，precision 只剩 0.05——两者此消彼长",
    annotations: [
      {
        id: "cross",
        at: { series: "precision", index: 4 },
        label: "阈值约 0.55：precision 与 recall 相交（0.5 时 P=0.667、R=0.8）",
        tone: "default",
      },
      {
        id: "loose",
        at: { series: "recall", index: 0 },
        label: "阈值 0.1：几乎全判正，recall 拉满但 precision 崩了",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "各阈值下的 F1",
      items: function (data) {
        return data.curve.map(function (row) {
          return {
            label: "阈值 " + row.threshold,
            value: row.f1,
            display: row.f1.toFixed(3),
            tone: row.threshold === 0.3 ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["precision"] },
      { at: 700, do: "draw", series: ["recall"] },
      { at: 1400, do: "mark", id: "cross" },
      { at: 1800, do: "callout", id: "cross" },
      { at: 2400, do: "mark", id: "loose" },
      { at: 2800, do: "callout", id: "loose" },
      { at: 3400, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "line",
            id: "precision",
            label: "precision",
            color: "#4F46E5",
            points: data.curve.map(function (row) {
              return [row.threshold, row.precision];
            }),
          },
          {
            type: "line",
            id: "recall",
            label: "recall",
            color: "#D97706",
            points: data.curve.map(function (row) {
              return [row.threshold, row.recall];
            }),
          },
        ],
      };
    },
  });
})();
