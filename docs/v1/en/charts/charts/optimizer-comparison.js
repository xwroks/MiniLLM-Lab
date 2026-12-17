/* Figure 5-3 (Chapter 5; Basics volume: Figure 5-1) Same starting point, three optimizers' paths (3D).
   Data comes from chart_data() in labs/22_optimizers.py: real trajectories on a narrow valley.
   Teaching point: SGD descends steadily without oscillating, Momentum overshoots back and forth in the
   steep direction, and Adam adapts a step size per parameter and converges fastest. */
(function () {
  "use strict";

  function landscape(xs, ys) {
    var zs = ys.map(function (y) {
      return xs.map(function (x) {
        return 0.5 * (x * x + 20 * y * y);
      });
    });
    return { xs: xs, ys: ys, zs: zs };
  }

  function axis(min, max, count) {
    var values = [];
    for (var i = 0; i < count; i += 1) {
      values.push(min + ((max - min) * i) / (count - 1));
    }
    return values;
  }

  window.LLMLabChart.registerChart("optimizer-comparison", {
    dim: "3d",
    data: "optimizer-comparison",
    title: "Same starting point, three paths",
    axes: {
      x: { label: "Parameter x", min: -3, max: 9 },
      y: { label: "Parameter y", min: -3, max: 3 },
      z: { label: "Loss L", min: 0, max: 130 },
    },
    teaching:
      "Same starting point, three paths: SGD descends steadily, Momentum overshoots back and forth in the steep direction, and Adam's adaptive step size is the most stable",
    annotations: [
      {
        id: "momentum-zigzag",
        at: { series: "momentum", index: 7 },
        label: "Momentum overshoots the valley bottom and swings back: oscillating in the y direction",
        tone: "warn",
      },
      {
        id: "adam-settled",
        at: { series: "adam", index: 120 },
        label: "Adam has already settled near the bottom of the valley",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Final loss after 120 steps (lower is better; bar length shows the relative value)",
      items: function (data) {
        var order = ["sgd", "momentum", "adam"];
        var names = { sgd: "SGD", momentum: "Momentum", adam: "Adam" };
        var worst = Math.max.apply(null, order.map(function (key) {
          return data.final_loss[key];
        }));
        return order.map(function (key) {
          var loss = data.final_loss[key];
          return {
            label: names[key],
            value: worst ? loss / worst : 0,
            display: loss.toExponential(2),
            tone: key === "adam" ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["surface"] },
      { at: 400, do: "draw", series: ["sgd"] },
      { at: 1400, do: "draw", series: ["momentum"] },
      { at: 2400, do: "draw", series: ["adam"] },
      { at: 3000, do: "mark", id: "momentum-zigzag" },
      { at: 3400, do: "callout", id: "momentum-zigzag" },
      { at: 4000, do: "mark", id: "adam-settled" },
      { at: 4400, do: "callout", id: "adam-settled" },
      { at: 5000, do: "inset" },
    ],
    prepare: function (data) {
      var colors = { sgd: "#DC2626", momentum: "#D97706", adam: "#16A34A" };
      var names = { sgd: "SGD", momentum: "Momentum", adam: "Adam" };
      var xs = axis(-3, 9, 13);
      var ys = axis(-3, 3, 13);
      var marks = [
        {
          type: "surface",
          id: "surface",
          label: "Surface (x²+20y²)/2",
          color: "#3B82F6",
          xs: xs,
          ys: ys,
          zs: landscape(xs, ys).zs,
        },
      ];
      Object.keys(colors).forEach(function (key) {
        marks.push({
          type: "path3",
          id: key,
          label: names[key],
          color: colors[key],
          /* The lab gives 2D trajectories (x, y); adding height z = loss puts each
             trajectory right on the loss surface — which is exactly what this chart shows. */
          points: [[9, 1, 50.5]].concat(data.paths[key].map(function (point) {
            return [point[0], point[1], 0.5 * (point[0] * point[0] + 20 * point[1] * point[1])];
          })),
        });
        /* 3D line segments often render at only 1px in WebGL, so add a row of small dots
           to keep the trajectories visible. */
        marks.push({
          type: "point3",
          id: key + "-dots",
          hideLegend: true,
          color: colors[key],
          size: 0.028,
          points: data.paths[key].filter(function (point, index) {
            return index % 8 === 0;
          }).map(function (point) {
            return [point[0], point[1], 0.5 * (point[0] * point[0] + 20 * point[1] * point[1])];
          }),
        });
      });
      /* Lines are thin when they hug the surface; mark the shared start so readers can see
         where the three lines begin. */
      marks.push({
        type: "point3",
        id: "start",
        label: "Start",
        hideLegend: true,
        color: "#1A1F2E",
        size: 0.075,
        points: [[9, 1, 50.5, "Start (9, 1)"]],
      });
      return { marks: marks };
    },
  });
})();
