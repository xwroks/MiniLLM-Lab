/* Figure 14-1 An embedding is a lookup table (3D).
   Data comes from chart_data() in labs/11_word_embedding.py: real vectors after random initialization.
   Teaching point: before training the vectors are random and carry no meaning; training is what
   gives direction meaning. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("embedding-space", {
    dim: "3d",
    data: "embedding-space",
    title: "Embedding before training: just a random lookup table",
    axes: {
      x: { label: "Dimension 1", min: -2.5, max: 2.5 },
      y: { label: "Dimension 2", min: -2.5, max: 2.5 },
      z: { label: "Dimension 3", min: -2.5, max: 2.5 },
    },
    teaching:
      "The 1000 × 64 lookup table has 64000 parameters; at initialization each token lands in a random direction and has no meaning yet",
    annotations: [
      {
        id: "table",
        at: { series: "tokens", index: 1 },
        label: "Each token id looks up one row: this table is the embedding layer",
        tone: "default",
      },
      {
        id: "random",
        at: { series: "tokens", index: 2 },
        label: "Random directions: token 100 and token 500 are neither close nor far in meaning — before training this is just random initialization",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Two sets of numbers for the same table",
      items: function (data) {
        return [
          {
            label: "Vocabulary × dimension",
            display: data.vocab_size + " × " + data.hidden_size,
            value: 1.0,
          },
          {
            label: "Total parameters",
            display: String(data.params),
            value: 1.0,
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["tokens"] },
      { at: 900, do: "mark", id: "table" },
      { at: 1300, do: "callout", id: "table" },
      { at: 1900, do: "mark", id: "random" },
      { at: 2300, do: "callout", id: "random" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "point3",
            id: "tokens",
            label: "Vectors of a few tokens (first 3 dimensions)",
            color: "#4F46E5",
            size: 0.09,
            /* Point labels are easy to clip at the edges in a 3D projection,
               so use only coordinates plus the inset to explain. */
            points: data.tokens.map(function (item) {
              return [item.first3[0], item.first3[1], item.first3[2], "token " + item.id];
            }),
          },
        ],
      };
    },
  });
})();
