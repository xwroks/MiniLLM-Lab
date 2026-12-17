/* Figure 3-1 (Basics volume) / Figure 3-3 (Chapter 3) 3D word vectors and cosine similarity (3D).
   Data comes from chart_data() in labs/01_vector.py, using the "size / ferocity / aquatic" three dimensions.
   Teaching point: cosine looks only at direction — cat and tiger point almost the same way, while cat
   and goldfish are nearly perpendicular. */
(function () {
  "use strict";

  var DIMENSIONS = [0, 1, 3];   // size, ferocity, aquatic

  window.LLMLabChart.registerChart("vector-similarity", {
    dim: "3d",
    data: "vector-similarity",
    title: "Cosine similarity: smaller angle, closer meaning",
    axes: {
      x: { label: "Size", min: 0, max: 1 },
      y: { label: "Ferocity", min: 0, max: 1 },
      z: { label: "Aquatic", min: 0, max: 1 },
    },
    teaching:
      "Cosine looks only at direction: cat and tiger score 0.997, while cat and goldfish score only 0.0515",
    annotations: [
      {
        id: "cat",
        at: { series: "animals", index: 0 },
        label: "Cat: a land mammal with low size and ferocity",
        tone: "default",
      },
      {
        id: "tiger",
        at: { series: "animals", index: 2 },
        label: "Tiger and cat point in almost the same direction, cosine 0.997",
        tone: "ok",
      },
      {
        id: "fish",
        at: { series: "animals", index: 6 },
        label: "Goldfish lies on the 'aquatic' dimension and is nearly perpendicular to cat, cosine 0.0515",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Cosine similarity (depends only on direction, not length)",
      items: function (data) {
        var wanted = [["cat", "tiger"], ["cat", "dog"], ["cat", "rabbit"], ["cat", "goldfish"]];
        return wanted.map(function (pair) {
          var found = data.pairs.filter(function (row) {
            return (row[0] === pair[0] && row[1] === pair[1]) ||
              (row[0] === pair[1] && row[1] === pair[0]);
          })[0];
          return {
            label: pair[0] + " · " + pair[1],
            value: found ? found[2] : 0,
            tone: found && found[2] > 0.9 ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["animals"] },
      { at: 900, do: "mark", id: "cat" },
      { at: 1300, do: "callout", id: "cat" },
      { at: 1900, do: "mark", id: "tiger" },
      { at: 2300, do: "callout", id: "tiger" },
      { at: 2900, do: "mark", id: "fish" },
      { at: 3300, do: "callout", id: "fish" },
      { at: 3900, do: "inset" },
    ],
    prepare: function (data) {
      /* Label all 7 animals so every sphere can be read as a specific animal. When points nearly
         overlap (rabbit and bird are only about 0.12 world units apart in projection), the layout
         algorithm offsets the labels and draws leader lines. The data snapshot is sorted by key
         (bird, cat, dog, ...), so dictionary order cannot be relied on; take points in a fixed
         order here so annotation indices have stable meaning. */
      var order = ["cat", "dog", "tiger", "shark", "rabbit", "bird", "goldfish"];
      var points = order.map(function (name) {
        var vector = data.vectors[name];
        return [
          vector[DIMENSIONS[0]],
          vector[DIMENSIONS[1]],
          vector[DIMENSIONS[2]],
          name,
        ];
      });
      return {
        marks: [
          {
            type: "point3",
            id: "animals",
            label: "7 animal word vectors",
            color: "#4F46E5",
            /* Rabbit and bird are only about 0.12 world units apart in projection, so oversized
               spheres would blur together; use a slightly smaller size so the two points stay
               separate, with leader lines pointing to their names. */
            size: 0.045,
            points: points,
          },
        ],
      };
    },
  });
})();
