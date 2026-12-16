/* Figure 28-2 MoE routing: the router sends each token to 2 of the 8 experts (3D).
   Data comes from chart_data() in experiments/03_moe_distillation.py.
   Teaching point: total parameters ×8, but each token computes only 2 experts; with a small
   sample the load is clearly skewed (expert 4 takes 30% in this illustration), and real training
   needs a load-balancing loss to keep one expert from dominating. */
(function () {
  "use strict";

  var RING = 0.72;
  var TOP = 0.95;

  function expertPosition(index, count) {
    var angle = (2 * Math.PI * index) / count - Math.PI / 2;
    return [RING * Math.cos(angle), RING * Math.sin(angle), 0];
  }

  window.LLMLabChart.registerChart("moe-routing", {
    dim: "3d",
    data: "moe-routing",
    title: "MoE routing: each token computes only 2 experts",
    axes: {
      x: { label: "Plane position x", min: -1, max: 1 },
      y: { label: "Plane position y", min: -1, max: 1 },
      z: { label: "Routing level", min: -0.1, max: 1 },
    },
    teaching:
      "Total parameters ×8, but each token computes only 2 experts; with a small sample the load is clearly skewed (expert 4 takes 30% in this illustration), "
      + "and real training needs a load-balancing loss to keep one expert from dominating",
    annotations: [
      {
        id: "token",
        at: { series: "token", index: 0 },
        label: "Token to route: passes through the router first, then into only 2 experts",
        tone: "default",
      },
      {
        id: "router",
        at: { series: "router", index: 0 },
        label: "Router gate: scores all 8 experts and keeps only the top 2",
        tone: "default",
      },
      {
        id: "picked-a",
        at: { series: "route-a-expert", index: 0 },
        label: "This token picks this expert",
        tone: "ok",
      },
      {
        id: "picked-b",
        at: { series: "route-b-expert", index: 0 },
        label: "And this one: the two experts' outputs are combined as a weighted sum",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "Expert load distribution (top-1 assignment, 10 tokens)",
      items: function (data) {
        return data.counts.map(function (count, index) {
          return {
            label: "Expert " + index,
            value: data.shares[index],
            display: count + (count === 1 ? " token" : " tokens"),
            tone: "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["experts", "token"] },
      { at: 500, do: "draw", series: ["token-router"] },
      { at: 700, do: "mark", id: "token" },
      { at: 1000, do: "callout", id: "token" },
      { at: 1400, do: "mark", id: "router" },
      { at: 1800, do: "callout", id: "router" },
      { at: 2300, do: "draw", series: ["route-a", "route-b"] },
      { at: 2700, do: "mark", id: "picked-a" },
      { at: 3100, do: "callout", id: "picked-a" },
      { at: 3500, do: "mark", id: "picked-b" },
      { at: 3900, do: "callout", id: "picked-b" },
      { at: 4500, do: "inset" },
    ],
    prepare: function (data) {
      var count = data.n_experts;
      var experts = [];
      for (var i = 0; i < count; i += 1) {
        var position = expertPosition(i, count);
        experts.push([position[0], position[1], position[2], "Expert " + i]);
      }
      /* The two experts this token actually picks: replace their indices with the real values from the data. */
      var picked = data.first_token_experts || [];
      var marks = [
        {
          type: "point3",
          id: "experts",
          label: "8 experts",
          color: "#4F46E5",
          size: 0.07,
          points: experts,
        },
        {
          type: "point3",
          id: "token",
          label: "Input token",
          color: "#0EA5E9",
          size: 0.075,
          points: [[0, 0, 0.03, "Input token"]],
        },
        {
          type: "path3",
          id: "token-router",
          label: "Token enters the router",
          hideLegend: true,
          color: "#0EA5E9",
          points: [[0, 0, 0.03], [0, 0, TOP]],
        },
        {
          type: "point3",
          id: "router",
          label: "Router",
          color: "#D97706",
          size: 0.09,
          points: [[0, 0, TOP, "Router gate"]],
        },
      ];
      ["route-a", "route-b"].forEach(function (id, slot) {
        var index = picked[slot];
        if (index === undefined) {
          return;
        }
        var target = expertPosition(index, count);
        marks.push({
          type: "path3",
          id: id,
          label: "Route",
          hideLegend: true,
          color: "#DC2626",
          points: [[0, 0, TOP], target],
        });
        marks.push({
          type: "point3",
          id: id + "-expert",
          label: "Selected expert",
          hideLegend: true,
          color: "#DC2626",
          size: 0.075,
          /* The expert point already carries an "Expert N" label, so do not add another:
             the two labels would overlap completely and turn into a blur. */
          points: [[target[0], target[1], target[2]]],
        });
      });
      return { marks: marks };
    },
  });
})();
