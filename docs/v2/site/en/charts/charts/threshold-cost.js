/* Figure 31-3 Choosing a threshold from error costs (2D).
   Data comes from chart_data() in labs/23_evaluation.py: the cost of the same scores under two cost assumptions.
   Teaching point: when false negatives cost 10× more (fp=1, fn=10), total cost ties at 0.2–0.3
   (same FP/FN on this data) and the higher threshold 0.3 breaks the tie; when false positives
   cost 10× more (fp=10, fn=1), 0.7 is lowest — the model has not changed; the threshold moves
   with the cost assumption.
   The two curves' absolute costs differ by an order of magnitude, so each is normalized before comparing shapes. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("threshold-cost", {
    dim: "2d",
    data: "threshold-cost",
    title: "Two cost assumptions, different optimal thresholds",
    axes: {
      x: { label: "Decision threshold", min: 0, max: 1, ticks: 6 },
      /* The two curves' absolute costs differ by an order of magnitude (fn peaks at 95, fp at 950);
         plotting them on one axis would flatten one curve completely. Here each is divided by its
         own maximum to compare shapes only; absolute costs are shown in the inset below. */
      y: { label: "Relative cost (normalized separately)", min: 0, max: 1.05, ticks: 5 },
    },
    teaching:
      "When false negatives cost 10× more, total cost ties for lowest at 0.2 and 0.3 (both cost 5: 5 false positives and 0 false negatives); the tie-break takes the higher threshold, 0.3. When false positives cost 10× more, 0.7 has the lowest total cost (2: 0 false positives and 2 false negatives). The two scenarios weight errors differently, so the optimum moves",
    annotations: [
      {
        id: "fn",
        at: { series: "fn-cost", index: 2 },
        label: "Threshold 0.3: total cost 5 (5 false positives × 1 + 0 false negatives × 10); it ties with 0.2 at the same FP/FN, so the higher threshold breaks the tie",
        tone: "warn",
      },
      {
        id: "fp",
        at: { series: "fp-cost", index: 6 },
        label: "Threshold 0.7: total cost 2 (0 false positives × 10 + 2 false negatives × 1)",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Optimal threshold under the two cost assumptions (higher threshold breaks ties)",
      items: function (data) {
        /* Take the minimum from the full cost array; on ties, prefer the higher threshold
           so users are disturbed as little as possible at the same cost. On this data
           fp=1/fn=10 ties at 0.2 and 0.3 (same 5 FP and 0 FN); the inset says so explicitly. */
        function lowest(key) {
          var min = Math.min.apply(
            null,
            data.cost_curve.map(function (row) { return row[key]; })
          );
          var tied = data.cost_curve.filter(function (row) { return row[key] === min; });
          var best = tied.reduce(function (a, b) { return b.threshold > a.threshold ? b : a; });
          var tiedOthers = tied
            .filter(function (row) { return row.threshold !== best.threshold; })
            .map(function (row) { return row.threshold; });
          return { best: best, tiedOthers: tiedOthers };
        }
        var fnBest = lowest("fn_cost");
        var fpBest = lowest("fp_cost");
        return [
          {
            label: "FN costlier (fp=1, fn=10)",
            value: fnBest.best.threshold,
            display: fnBest.best.threshold + " → total cost " + fnBest.best.fn_cost
              + (fnBest.tiedOthers.length ? " (tie with " + fnBest.tiedOthers.join(", ") + ")" : ""),
            tone: "warn",
          },
          {
            label: "FP costlier (fp=10, fn=1)",
            value: fpBest.best.threshold,
            display: fpBest.best.threshold + " → total cost " + fpBest.best.fp_cost
              + (fpBest.tiedOthers.length ? " (tie with " + fpBest.tiedOthers.join(", ") + ")" : ""),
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
            label: "FN costlier (fp=1, fn=10)",
            color: "#DC2626",
            points: data.cost_curve.map(function (row) {
              return [row.threshold, row.fn_cost / fnMax];
            }),
          },
          {
            type: "line",
            id: "fp-cost",
            label: "FP costlier (fp=10, fn=1)",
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
