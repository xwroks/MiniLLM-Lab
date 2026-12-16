/* Figure 7-4 XOR from a 2D view: one straight line gets at most 3 of the 4 corner points right (2D).
   Data comes from chart_data() in labs/05_neuron.py: the truth values of the four corners and the candidate line x+y=0.5.
   Teaching point: XOR's two classes lie on diagonals, so no single straight line can separate them all;
   in the 3D chart (xor-hidden-layer), a hidden layer folds the plane and only then matches all four
   corners at once. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("xor-boundary", {
    dim: "2d",
    equalAspect: true,
    data: "xor-boundary",
    title: "XOR: one straight line gets at most 3 points right",
    axes: {
      x: { label: "Input x₁", min: -0.08, max: 1.08, ticks: 4, hideNegative: true },
      y: { label: "Input x₂", min: -0.08, max: 1.2, ticks: 5, hideNegative: true },
    },
    teaching:
      "XOR: two equal inputs give 0 and two different inputs give 1. The line x+y=0.5 puts (0,0) alone on the 0 side and the other three on the 1 side, so (1,1), whose true label is 0, is still misclassified — one straight line gets at most 3 right",
    annotations: [
      {
        id: "wrong",
        /* Candidate line x+y=0.5: points above it count as class 1. (1,1) has true label 0 but lands
           on the positive side. */
        at: { series: "class0", index: 1 },
        label: "This green point (1,1) has true label 0 but is placed on the 1 side — one straight line cannot solve XOR",
        /* The annotation ring uses neutral charcoal: a red ring would blur into the red data point
           as one big red dot. */
        tone: "default",
      },
    ],
    timeline: [
      { at: 0, do: "draw", series: ["boundary", "class0", "class1"] },
      { at: 800, do: "mark", id: "wrong" },
      { at: 1200, do: "callout", id: "wrong" },
    ],
    prepare: function (data) {
      var class0 = [];
      var class1 = [];
      data.corners.forEach(function (corner) {
        var point = [corner[0], corner[1], "true label " + corner[2]];
        if (corner[2] === 0) {
          class0.push(point);
        } else {
          class1.push(point);
        }
      });
      return {
        marks: [
          {
            /* Light red half-plane: points above the line are classified as class 1; the boundary is
               outlined by the line mark below. */
            type: "halfplane",
            id: "positive",
            label: "Classified as class 1 (above the line)",
            color: "#DC2626",
            opacity: 0.07,
            line: data.boundary,
            positive: [0, 1],
            hideLegend: true,
          },
          {
            type: "line",
            id: "boundary",
            label: "Candidate line x+y=0.5",
            color: "#8A93A6",
            points: data.boundary,
          },
          {
            type: "point",
            id: "class0",
            label: "True label 0",
            color: "#16A34A",
            size: 4,
            points: class0,
          },
          {
            type: "point",
            id: "class1",
            label: "True label 1",
            color: "#DC2626",
            size: 4,
            points: class1,
          },
        ],
      };
    },
  });
})();
