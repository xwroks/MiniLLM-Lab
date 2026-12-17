/* Figure 36-2 Quantization grid points and outliers (2D).
   Data comes from chart_data() in labs/28_quantization.py: real dequantized values and errors after
   quantizing weights.
   Teaching point: 4bit has only 16 representable values (15 intervals); the tensor maximum
   inflates the per-tensor scale, so ordinary weights snap to a few coarse grid points. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("quantize-grid", {
    dim: "2d",
    data: "quantize-grid",
    title: "Outliers inflate the scale",
    axes: {
      x: { label: "Weight index (first 8 in the outlier channel)", min: 0, max: 8, ticks: 8 },
      y: { label: "Value", min: -15, max: 15, ticks: 7 },
    },
    teaching:
      "8bit has 256 values (255 intervals) and 4bit has 16 (15 intervals). The tensor maximum 20.46 (index 59 of this channel, outside the 8 plotted) sets the per-tensor 4bit range to ±20.46 (grid step 2.92), so ordinary weights like −6.76 / −6.91 snap to a few coarse grid points (−5.85, −2.92, 2.92, 5.85) and detail is lost",
    annotations: [
      {
        id: "outlier",
        at: { series: "weight", index: 7 },
        label: "Outlier −12.69: the same channel peaks at 20.46 (index 59), so the per-tensor 4bit range is ±20.46, not ±12.7",
        tone: "warn",
      },
      {
        id: "flat",
        at: { series: "restored", index: 3 },
        label: "Under 4bit, ordinary weights snap to only a few coarse grid points (−6.76 and −6.91 both become −5.85; −1.50 and −2.60 both become −2.92), and that is how detail is lost",
        tone: "default",
      },
    ],
    linked: {
      type: "inset",
      title: "Quantization error at each granularity",
      items: function (data) {
        return data.rows.map(function (row) {
          return {
            label: row.label,
            value: row.max_error,
            display: "max " + row.max_error.toFixed(3),
            tone: row.bits === 4 ? "warn" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["weight"] },
      { at: 700, do: "mark", id: "outlier" },
      { at: 1100, do: "callout", id: "outlier" },
      { at: 1700, do: "draw", series: ["restored"] },
      { at: 2400, do: "mark", id: "flat" },
      { at: 2800, do: "callout", id: "flat" },
      { at: 3500, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "point",
            id: "weight",
            label: "Original weights",
            color: "#DC2626",
            size: 6,
            points: data.outlier_row.map(function (value, index) {
              return [index + 0.5, value];
            }),
          },
          {
            type: "point",
            id: "restored",
            label: "4bit dequantized",
            color: "#4F46E5",
            size: 6,
            points: data.restored_row_4bit.map(function (value, index) {
              return [index + 0.5, value];
            }),
          },
        ],
      };
    },
  });
})();
