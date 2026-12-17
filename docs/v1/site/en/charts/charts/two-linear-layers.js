/* Figure 4-7 Two linear layers composed are still linear (2D).
   Data comes from chart_data() in labs/02_matrix.py: the composite matrix of shear then scale.
   Teaching point: without a nonlinearity, any number of stacked layers is equivalent to one matrix —
   which is why activation functions are necessary. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("two-linear-layers", {
    dim: "2d",
    equalAspect: true,
    data: "matrix-transform",
    title: "Two stacked linear layers equal one",
    axes: {
      /* The negative half-axis only leaves room for the axes and holds no data; labeling −1 would
         suggest negative values are in the chart. */
      x: { label: "x", min: -1, max: 4.4, ticks: 6, hideNegative: true },
      y: { label: "y", min: -0.4, max: 3.4, ticks: 6, hideNegative: true },
    },
    teaching:
      "Shear first, then scale: the final shape is exactly what the composite matrix [[2,2],[0,3]] produces directly (both multiply area by 6)",
    annotations: [
      {
        id: "after-one",
        at: { series: "after-shear", index: 2 },
        label: "After layer 1: shear turns it into a parallelogram",
        tone: "default",
      },
      {
        id: "after-two",
        at: { series: "after-both", index: 2 },
        label: "After layer 2: a parallelogram 4 wide and 3 high; the composite matrix gives the same result in one step",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Determinant of the composite matrix (= product of the two layers' determinants)",
      items: function (data) {
        var shear = data.transforms.shear.det;
        var scale = data.transforms.scale.det;
        var composite = data.transforms.composite.det;
        return [
          { label: "Layer 1 shear det", value: Math.abs(shear) / 6, display: String(shear) },
          { label: "Layer 2 scale det", value: Math.abs(scale) / 6, display: String(scale) },
          {
            label: "Composite det",
            value: Math.abs(composite) / 6,
            display: String(composite),
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["original"] },
      { at: 600, do: "draw", series: ["after-shear"] },
      { at: 1400, do: "mark", id: "after-one" },
      { at: 1800, do: "callout", id: "after-one" },
      { at: 2400, do: "draw", series: ["after-both"] },
      { at: 3200, do: "mark", id: "after-two" },
      { at: 3600, do: "callout", id: "after-two" },
      { at: 4200, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "polygon",
            id: "after-shear",
            label: "After layer 1 (shear)",
            color: "#D97706",
            points: data.transforms.shear.image,
          },
          {
            type: "polygon",
            id: "after-both",
            label: "After both layers",
            color: "#4F46E5",
            points: data.transforms.composite.image,
          },
          {
            /* Draw the unit square last: if drawn earlier, the filled shapes of the two layers
               would cover it and readers would lose the "how big it was before" reference. */
            type: "polygon",
            id: "original",
            label: "Unit square",
            color: "#5B6472",
            dashed: true,
            points: data.original,
          },
        ],
      };
    },
  });
})();
