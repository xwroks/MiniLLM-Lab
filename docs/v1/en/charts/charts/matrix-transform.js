/* Figure 4-3 (Chapter 4; Basics volume: Figure 4-1) Matrix multiplication is a linear transformation (2D).
   Data comes from chart_data() in labs/02_matrix.py: the unit square and its image.
   Teaching point: a matrix is not a table of numbers; it is an operation that stretches or rotates
   the whole space. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("matrix-transform", {
    dim: "2d",
    equalAspect: true,
    data: "matrix-transform",
    title: "Matrix multiplication is a linear transformation",
    axes: {
      /* The negative half-axis only leaves room for the axes and holds no data; labeling -1 would
         suggest negative values are in the chart. */
      x: { label: "x", min: -1, max: 3, ticks: 5, hideNegative: true },
      y: { label: "y", min: -0.4, max: 3.4, ticks: 6, hideNegative: true },
    },
    teaching:
      "The scaling matrix stretches the unit square into a 2×3 rectangle: the determinant 6 is the area multiplier",
    annotations: [
      {
        id: "unit",
        /* Anchor at the top-right corner of the unit square: the other three corners either sit at
           the origin or lie on the blue rectangle's edge, so only this corner is unique to the unit square. */
        at: { series: "unit", index: 2 },
        label: "The original 1×1 unit square, area 1",
        tone: "default",
      },
      {
        id: "image",
        at: { series: "image", index: 2 },
        label: "After transformation: 2×3, area grows 6×",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "The numbers for this scaling matrix: det = area multiplier",
      items: function (data) {
        /* The inset only covers the scaling transformation in this chart, not the shear/rotation
           from the next chart. */
        var det = data.transforms.scale.det;
        return [
          { label: "det([[2,0],[0,3]])", value: 1,
            display: String(det), tone: "ok" },
          { label: "Unit square area", value: 1 / det, display: "1" },
          { label: "Area after transform", value: 1, display: String(det), tone: "ok" },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["unit"] },
      { at: 700, do: "mark", id: "unit" },
      { at: 1100, do: "callout", id: "unit" },
      { at: 1700, do: "draw", series: ["image"] },
      { at: 2400, do: "mark", id: "image" },
      { at: 2800, do: "callout", id: "image" },
      { at: 3400, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          /* Draw the transformed image first, then the unit square on top last:
             otherwise the 1×1 reference square would be covered by the filled 2×3 image
             and readers could not see "how big it was before". */
          {
            type: "polygon",
            id: "image",
            label: "Scaled image",
            color: "#4F46E5",
            points: data.transforms.scale.image,
          },
          {
            type: "polygon",
            id: "unit",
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
