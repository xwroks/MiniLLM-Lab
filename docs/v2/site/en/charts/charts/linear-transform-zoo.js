/* Figure 4-4 Shapes of three linear transformations (2D).
   Data comes from chart_data() in labs/02_matrix.py.
   Teaching point: scaling changes area, shear preserves area, rotation preserves length —
   all three can be written as matrices. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("linear-transform-zoo", {
    dim: "2d",
    equalAspect: true,
    data: "matrix-transform",
    title: "Scale / shear / rotate: three linear transformations",
    axes: {
      /* The negative half-axis only leaves room for the axes (the rotated square pokes out a little);
         labeling -1 would suggest the main content lies in negative territory. */
      x: { label: "x", min: -1.5, max: 3, ticks: 6, hideNegative: true },
      y: { label: "y", min: -0.4, max: 3.2, ticks: 6, hideNegative: true },
    },
    teaching:
      "Scaling multiplies area by 6 (det=6); shear preserves area (det=1); rotation also preserves length",
    annotations: [
      {
        id: "scale",
        /* The scaled rectangle also needs a clickable annotation dot, anchored at the top-right
           corner (2,3): the other three corners lie on the axes or the origin, so only this one
           is unique to the rectangle. */
        at: { series: "scale", index: 2 },
        label: "Scale: x grows 2×, y grows 3×, so area grows 6×",
        tone: "ok",
      },
      {
        id: "shear",
        at: { series: "shear", index: 2 },
        /* [[1,1],[0,1]] fixes only the bottom edge: the top edge shifts right by 1 unit and the right
           edge leans. "The top and bottom edges stay put" is wrong: the top edge actually shifts right
           in proportion to its height. */
        label: "Shear: bottom edge fixed, higher rows shift further right; area is still 1",
        tone: "default",
      },
      {
        id: "rotate",
        at: { series: "rotate", index: 2 },
        label: "Rotate 45°: same shape, only the direction changes",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Determinant = area multiplier",
      items: function (data) {
        var order = ["scale", "shear", "rotate"];
        return order.map(function (key) {
          var item = data.transforms[key];
          return {
            label: item.name,
            value: Math.abs(item.det) / 6,
            display: String(item.det),
            tone: key === "scale" ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["original"] },
      { at: 500, do: "draw", series: ["scale"] },
      { at: 900, do: "mark", id: "scale" },
      { at: 1200, do: "draw", series: ["shear"] },
      { at: 1900, do: "draw", series: ["rotate"] },
      { at: 2600, do: "mark", id: "shear" },
      { at: 3000, do: "callout", id: "shear" },
      { at: 3600, do: "mark", id: "rotate" },
      { at: 4000, do: "callout", id: "rotate" },
      { at: 4600, do: "inset" },
    ],
    prepare: function (data) {
      var colors = { scale: "#4F46E5", shear: "#D97706", rotate: "#16A34A" };
      var names = { scale: "Scale", shear: "Shear", rotate: "Rotate" };
      var marks = [];
      Object.keys(colors).forEach(function (key) {
        marks.push({
          type: "polygon",
          id: key,
          label: names[key],
          color: colors[key],
          points: data.transforms[key].image,
        });
      });
      /* Draw the reference square last so the scaled/sheared/rotated filled shapes do not cover it. */
      marks.push({
        type: "polygon",
        id: "original",
        label: "Unit square (reference)",
        color: "#5B6472",
        dashed: true,
        points: data.original,
      });
      return { marks: marks };
    },
  });
})();
