/* 图 31-3　按错误成本选阈值（2D）。
   数据来自 labs/23_evaluation.py 的 chart_data()：同一批分数在两种成本假设下的代价。
   教学点：漏报贵 10 倍（fp=1, fn=10）时最优阈值是 0.3，误报贵 10 倍（fp=10, fn=1）
   时是 0.7——模型没变，阈值随成本假设移动。
   两条曲线的绝对代价相差一个数量级，所以各自归一化后比较形状。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("threshold-cost", {
    dim: "2d",
    data: "threshold-cost",
    title: "两种成本假设，最优阈值不同",
    axes: {
      x: { label: "判定阈值", min: 0, max: 1, ticks: 6 },
      /* 两条曲线的绝对代价相差一个数量级（fn 最高 95，fp 最高 950）；
         同轴直接画会把其中一条整段压扁。这里各自除以自己的最大值，
         只比较形状，绝对代价放在下方 inset。 */
      y: { label: "相对代价（各自归一化）", min: 0, max: 1.05, ticks: 5 },
    },
    teaching:
      "漏报贵 10 倍时，0.2~0.3 总代价并列最低，取 0.3 顺带少误报；误报贵 10 倍时，0.7 总代价最低——两个场景的成本权重不同，最优点也不同",
    annotations: [
      {
        id: "fn",
        at: { series: "fn-cost", index: 2 },
        label: "阈值 0.3：总代价 5（5 次误报 × 1 + 0 次漏报 × 10）",
        tone: "warn",
      },
      {
        id: "fp",
        at: { series: "fp-cost", index: 6 },
        label: "阈值 0.7：总代价 2（0 次误报 × 10 + 2 次漏报 × 1）",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "两种成本假设下的最优阈值",
      items: function (data) {
        /* 从完整成本数组取最小值；并列时取更高阈值，
           在同样代价下尽量少打扰用户。 */
        function lowest(key) {
          var min = Math.min.apply(
            null,
            data.cost_curve.map(function (row) { return row[key]; })
          );
          return data.cost_curve
            .filter(function (row) { return row[key] === min; })
            .reduce(function (a, b) { return b.threshold > a.threshold ? b : a; });
        }
        var fnBest = lowest("fn_cost");
        var fpBest = lowest("fp_cost");
        return [
          {
            label: "漏报贵（fp=1, fn=10）最优阈值",
            value: fnBest.threshold,
            display: fnBest.threshold + " → 总代价 " + fnBest.fn_cost,
            tone: "warn",
          },
          {
            label: "误报贵（fp=10, fn=1）最优阈值",
            value: fpBest.threshold,
            display: fpBest.threshold + " → 总代价 " + fpBest.fp_cost,
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["fn-cost"] },
      { at: 800, do: "draw", series: ["fp-cost"] },
      { at: 1600, do: "mark", id: "fn" },
      { at: 2000, do: "callout", id: "fn" },
      { at: 2600, do: "mark", id: "fp" },
      { at: 3000, do: "callout", id: "fp" },
      { at: 3600, do: "inset" },
    ],
    prepare: function (data) {
      var fnMax = Math.max.apply(null, data.cost_curve.map(function (row) { return row.fn_cost; }));
      var fpMax = Math.max.apply(null, data.cost_curve.map(function (row) { return row.fp_cost; }));
      return {
        marks: [
          {
            type: "line",
            id: "fn-cost",
            label: "漏报贵（fp=1, fn=10，归一化）",
            color: "#DC2626",
            points: data.cost_curve.map(function (row) {
              return [row.threshold, row.fn_cost / fnMax];
            }),
          },
          {
            type: "line",
            id: "fp-cost",
            label: "误报贵（fp=10, fn=1，归一化）",
            color: "#16A34A",
            points: data.cost_curve.map(function (row) {
              return [row.threshold, row.fp_cost / fpMax];
            }),
          },
        ],
      };
    },
  });
})();
