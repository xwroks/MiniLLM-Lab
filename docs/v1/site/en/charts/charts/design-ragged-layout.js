/* Figure 42-1 Layout of a ragged memmap (2D).
   Data comes from chart_data() in labs/34_data_pipeline.py: real token packing and offsets.
   Teaching point: tokens are packed end to end, and offsets record each sample's start and end —
   the file only uses space for valid tokens. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("design-ragged-layout", {
    dim: "2d",
    data: "design-ragged-layout",
    title: "Ragged layout: tokens packed flat, offsets record spans",
    axes: {
      x: { label: "Flat position (token index)", min: 0, max: 3000, ticks: 7 },
      y: { label: "Sample index", min: 0, max: 12, ticks: 6 },
    },
    teaching:
      "Each sample is written at its own length, recorded in offsets — no padding; file size = 4 × valid tokens. Only the first 12 of the 120 samples are plotted (the offsets slice holds those 12 spans; the last plotted sample ends at 2785)",
    annotations: [
      {
        id: "first",
        at: { series: "spans", index: 0 },
        label: "Sample 1: starts at 0 and takes only its own length",
        tone: "ok",
      },
      {
        id: "next",
        at: { series: "spans", index: 2 },
        label: "Sample 2 follows sample 1 directly: no padding in between",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "Spans of the first few samples",
      items: function (data) {
        var items = [];
        var maxSpan = Math.max.apply(null, data.offsets.map(function (span) {
          return span[1] - span[0];
        }));
        data.offsets.slice(0, 8).forEach(function (span, index) {
          items.push({
            label: "Sample " + (index + 1),
            /* Normalize by the longest span so bar length shows relative length;
               dividing by a fixed 60 would overflow several bars and draw them all full. */
            value: (span[1] - span[0]) / maxSpan,
            display: "[" + span[0] + ", " + span[1] + ")",
          });
        });
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["spans"] },
      { at: 900, do: "mark", id: "first" },
      { at: 1300, do: "callout", id: "first" },
      { at: 1900, do: "mark", id: "next" },
      { at: 2300, do: "callout", id: "next" },
      { at: 3000, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            /* Each sample is a horizontal segment: y is the sample index, x is the packed span. */
            type: "line",
            id: "spans",
            label: "Sample spans",
            color: "#4F46E5",
            points: data.offsets.reduce(function (points, span, index) {
              points.push([span[0], index + 0.5]);
              points.push([span[1], index + 0.5]);
              return points;
            }, []),
          },
        ],
      };
    },
  });
})();
