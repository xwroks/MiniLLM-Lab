/* Figure 3-4 From vocabulary IDs to one-hot to dense vectors (3D).
   Data comes from chart_data() in labs/01_vector.py.
   Teaching point: one-hot pins each word to a coordinate axis, with all words equally distant from
   one another; dense vectors are what carry semantic direction. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("vector-evolution", {
    dim: "3d",
    data: "vector-evolution",
    title: "From IDs to one-hot to dense vectors",
    axes: {
      x: { label: "Dimension 1", min: -0.1, max: 1.05 },
      y: { label: "Dimension 2", min: -0.1, max: 1.05 },
      z: { label: "Dimension 3", min: -0.1, max: 1.05 },
    },
    teaching:
      "The three one-hot vectors are pairwise orthogonal and equally distant — they only say 'who it is'; dense vectors carry semantic direction, so cat and tiger point in similar directions",
    annotations: [
      {
        id: "onehot",
        at: { series: "one-hot", index: 0 },
        label: "One-hot: each word gets its own axis, with no relation to the others",
        tone: "warn",
      },
      {
        /* Anchor on the tiger: among the dense vectors it is farthest from the origin and easiest
           to spot. Note that only the first 3 dimensions are drawn (size/ferocity/can fly);
           "aquatic" is the undrawn 4th dimension, so do not write "goldfish along the aquatic
           direction". */
        id: "dense",
        at: { series: "dense", index: 1 },
        label: "Dense: the tiger's position is set by semantic features and is no longer pinned to a coordinate axis",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Coordinates for the same word in two representations",
      items: function (data) {
        return [
          {
            label: "cat · one-hot",
            display: data.one_hot[0].vector.join(", "),
            value: 1.0,
            tone: "warn",
          },
          {
            label: "cat · dense (3 dims)",
            display: data.dense[0].vector.join(", "),
            value: 0.25,
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["one-hot"] },
      { at: 900, do: "mark", id: "onehot" },
      { at: 1300, do: "callout", id: "onehot" },
      { at: 1900, do: "draw", series: ["dense"] },
      { at: 2700, do: "mark", id: "dense" },
      { at: 3100, do: "callout", id: "dense" },
      { at: 3700, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "point3",
            id: "one-hot",
            label: "One-hot vectors",
            color: "#8A93A6",
            size: 0.07,
            /* Every point should show who it is and which representation it belongs to; repeated
               words are told apart by the "· one-hot" suffix. */
            points: data.one_hot.map(function (item) {
              return [
                item.vector[0],
                item.vector[1],
                item.vector[2],
                item.word + " · one-hot",
              ];
            }),
          },
          {
            type: "point3",
            id: "dense",
            label: "Dense vectors (first 3 dims)",
            color: "#4F46E5",
            size: 0.07,
            points: data.dense.map(function (item) {
              return [
                item.vector[0],
                item.vector[1],
                item.vector[2],
                item.word + " · dense",
              ];
            }),
          },
        ],
      };
    },
  });
})();
