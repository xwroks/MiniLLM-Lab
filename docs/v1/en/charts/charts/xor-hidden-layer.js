/* Figure 7-5 XOR: a single linear layer cannot separate it; a hidden layer folds a crease (3D).
   Data comes from chart_data() in labs/05_neuron.py: the truth values of the four corners and the
   surface folded by the hidden layer.
   Teaching point: a linear layer can only cut one plane; XOR requires "equal inputs give 0, different
   inputs give 1", so it must use a hidden layer to fold the space. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("xor-hidden-layer", {
    dim: "3d",
    data: "xor-hidden-layer",
    title: "XOR: not separable by one cut, but foldable",
    axes: {
      x: { label: "Input x₁", min: -0.08, max: 1.08 },
      y: { label: "Input x₂", min: -0.08, max: 1.08 },
      z: { label: "XOR output", min: -0.08, max: 1.08 },
    },
    teaching:
      "Four corners: equal inputs give 0 and different inputs give 1; one plane cannot match all four points at once, so a hidden layer uses two ReLUs to fold a crease along x=y",
    annotations: [
      {
        id: "zero",
        at: { series: "class0", index: 0 },
        label: "Equal (0,0): true label 0",
        tone: "ok",
      },
      {
        id: "one",
        at: { series: "class1", index: 0 },
        label: "Different (0,1): true label 1",
        /* The annotation ring uses a neutral tone: a red ring would blur into the red class-1 data
           point as one big red dot. */
        tone: "default",
      },
      {
        id: "one-b",
        at: { series: "class1", index: 1 },
        label: "Different (1,0): true label 1",
        tone: "default",
      },
      {
        id: "zero-b",
        at: { series: "class0", index: 1 },
        label: "Equal (1,1): true label 0 — the two diagonal points share a label, which is exactly what linearity cannot handle",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Truth table for the four corners",
      items: function (data) {
        return data.corners.map(function (corner) {
          return {
            label: "(" + corner[0] + ", " + corner[1] + ")",
            value: corner[2],
            display: String(corner[2]),
            tone: corner[2] === 1 ? "default" : "ok",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["surface"] },
      { at: 1200, do: "draw", series: ["class0", "class1"] },
      { at: 1800, do: "mark", id: "zero" },
      { at: 2200, do: "callout", id: "zero" },
      { at: 2800, do: "mark", id: "one" },
      { at: 3200, do: "callout", id: "one" },
      { at: 3800, do: "mark", id: "zero-b" },
      { at: 4200, do: "callout", id: "zero-b" },
      /* All four corner points need clickable markers; this one's mark step was missing. */
      { at: 4400, do: "mark", id: "one-b" },
      { at: 4800, do: "inset" },
    ],
    prepare: function (data) {
      var class0 = [];
      var class1 = [];
      data.corners.forEach(function (corner) {
        var point = [corner[0], corner[1], corner[2], "true label " + corner[2]];
        if (corner[2] === 0) {
          class0.push(point);
        } else {
          class1.push(point);
        }
      });
      return {
        marks: [
          {
            type: "surface",
            id: "surface",
            label: "Folded surface",
            color: "#4F46E5",
            xs: data.xs,
            ys: data.ys,
            zs: data.zs,
          },
          {
            type: "point3",
            id: "class0",
            label: "True label 0",
            color: "#16A34A",
            size: 0.09,
            points: class0,
          },
          {
            /* Crease along x=y: the surface drops to 0 here and rises on both sides. */
            type: "line3",
            id: "fold",
            label: "Crease x=y",
            color: "#D97706",
            points: [[0, 0, 0], [1, 1, 0]],
          },
          {
            type: "point3",
            id: "class1",
            label: "True label 1",
            color: "#DC2626",
            size: 0.09,
            points: class1,
          },
        ],
      };
    },
  });
})();
