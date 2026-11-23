/* 图 23-2　MoE 路由：路由器把每个 token 交给 8 个专家里的 2 个（3D）。
   数据来自 experiments/03_moe_distillation.py 的 chart_data()。
   教学点：总参数 ×8，但每个 token 只算 2 个专家；小样本下负载有明显倾斜（示意中专家 4 占 30%），
   真实训练要加负载均衡损失防止一家独大。 */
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
    title: "MoE 路由：每个 token 只算 2 个专家",
    axes: {
      x: { label: "平面位置 x", min: -1, max: 1 },
      y: { label: "平面位置 y", min: -1, max: 1 },
      z: { label: "路由层级", min: -0.1, max: 1 },
    },
    teaching:
      "总参数 ×8，但每个 token 只算 2 个专家；小样本下负载有明显倾斜（示意中专家 4 占 30%），"
      + "真实训练要加负载均衡损失防止一家独大",
    annotations: [
      {
        id: "router",
        at: { series: "router", index: 0 },
        label: "路由器 gate：给 8 个专家打分，只取前 2 个",
        tone: "default",
      },
      {
        id: "picked-a",
        at: { series: "route-a-expert", index: 0 },
        label: "这个 token 选中它",
        tone: "ok",
      },
      {
        id: "picked-b",
        at: { series: "route-b-expert", index: 0 },
        label: "和它：两个专家的输出按权重加权求和",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "专家负载分布（top-1 分配，10 个 token）",
      items: function (data) {
        return data.counts.map(function (count, index) {
          return {
            label: "专家 " + index,
            value: data.shares[index],
            display: count + " tokens",
            tone: "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["experts"] },
      { at: 700, do: "mark", id: "router" },
      { at: 1100, do: "callout", id: "router" },
      { at: 1600, do: "draw", series: ["route-a", "route-b"] },
      { at: 2000, do: "mark", id: "picked-a" },
      { at: 2400, do: "callout", id: "picked-a" },
      { at: 2800, do: "mark", id: "picked-b" },
      { at: 3200, do: "callout", id: "picked-b" },
      { at: 3800, do: "inset" },
    ],
    prepare: function (data) {
      var count = data.n_experts;
      var experts = [];
      for (var i = 0; i < count; i += 1) {
        var position = expertPosition(i, count);
        experts.push([position[0], position[1], position[2], "专家 " + i]);
      }
      /* 这个 token 实际选中的两个专家：把它们的序号换成数据里的真实值 */
      var picked = data.first_token_experts || [];
      var marks = [
        {
          type: "point3",
          id: "experts",
          label: "8 个专家",
          color: "#4F46E5",
          size: 0.07,
          points: experts,
        },
        {
          type: "point3",
          id: "router",
          label: "路由器",
          color: "#D97706",
          size: 0.09,
          points: [[0, 0, TOP, "路由器 gate"]],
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
          label: "路由",
          hideLegend: true,
          color: "#DC2626",
          points: [[0, 0, TOP], target],
        });
        marks.push({
          type: "point3",
          id: id + "-expert",
          label: "被选中的专家",
          hideLegend: true,
          color: "#DC2626",
          size: 0.075,
          /* 专家点本身已有「专家 N」标签，这里不要再加一个：
             两个标签完全重合，会糊成一团。 */
          points: [[target[0], target[1], target[2]]],
        });
      });
      return { marks: marks };
    },
  });
})();
