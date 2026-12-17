/* 图表运行时的纯逻辑部分。
   不碰 DOM、不碰 three.js，所以能在 Node 里直接测；
   浏览器里挂在 window.LLMLabChartCore 上，Node 里走 module.exports。 */
(function (root, factory) {
  var api = factory();
  if (typeof module === "object" && module.exports) {
    module.exports = api;
  } else {
    root.LLMLabChartCore = api;
  }
})(typeof globalThis !== "undefined" ? globalThis : this, function () {
  "use strict";

  /* 线性比例尺：把 [d0, d1] 映射到 [r0, r1]。 */
  function scaleLinear(domain, range) {
    var d0 = domain[0];
    var d1 = domain[1];
    var r0 = range[0];
    var r1 = range[1];
    var span = d1 - d0;
    if (span === 0) {
      span = 1;
    }
    return function (value) {
      return r0 + ((value - d0) * (r1 - r0)) / span;
    };
  }

  /* 取"好看"的刻度：步长落在 1/2/5 × 10^k 上。 */
  function niceTicks(min, max, count) {
    if (typeof min !== "number" || typeof max !== "number") {
      return [];
    }
    if (!isFinite(min) || !isFinite(max)) {
      return [];
    }
    if (min === max) {
      return [min];
    }
    var target = count > 1 ? count : 2;
    var raw = Math.abs(max - min) / (target - 1);
    var magnitude = Math.pow(10, Math.floor(Math.log10(raw)));
    var normalized = raw / magnitude;
    var step = (normalized < 1.5 ? 1 : normalized < 3 ? 2 : normalized < 7 ? 5 : 10) * magnitude;
    var start = Math.ceil(min / step) * step;
    /* 步长决定小数位数：0.2 的刻度应该是 0.6 而不是 0.6000000000000001。 */
    var decimals = Math.max(0, -Math.floor(Math.log10(step)) + 1);
    var ticks = [];
    for (var value = start; value <= max + step * 1e-9; value += step) {
      ticks.push(Number((Math.round(value / step) * step).toFixed(decimals)));
    }
    return ticks;
  }

  /* 递归收集数据里的全部数值。 */
  function collectNumbers(value, out) {
    var list = out || [];
    if (typeof value === "number" && isFinite(value)) {
      list.push(value);
    } else if (Array.isArray(value)) {
      for (var i = 0; i < value.length; i += 1) {
        collectNumbers(value[i], list);
      }
    } else if (value && typeof value === "object") {
      for (var key in value) {
        if (Object.prototype.hasOwnProperty.call(value, key)) {
          collectNumbers(value[key], list);
        }
      }
    }
    return list;
  }

  /* 保留固定小数位，并去掉多余的 0。 */
  function formatNumber(value, digits) {
    if (typeof value !== "number" || !isFinite(value)) {
      return String(value);
    }
    var text = value.toFixed(digits == null ? 3 : digits);
    if (text.indexOf(".") >= 0) {
      text = text.replace(/0+$/, "").replace(/\.$/, "");
    }
    return text;
  }

  /* 提示文本里的单个数值：按数量级选择小数位。
     浮点噪声归零，极小值用科学计数法，避免 4.4e-17 或 0.000329 被显示成误导性的 0。 */
  function formatTooltipValue(value) {
    if (typeof value !== "number" || !isFinite(value)) {
      return String(value);
    }
    var abs = Math.abs(value);
    if (abs < 1e-9) {
      return "0";
    }
    if (value % 1 === 0) {
      return String(value);
    }
    if (abs >= 0.001) {
      return formatNumber(value, 3);
    }
    if (abs >= 1e-6) {
      return formatNumber(value, 6);
    }
    return value.toExponential(2);
  }

  function axisTooltipValue(axis, value) {
    var marks = (axis && axis.marks) || [];
    for (var i = 0; i < marks.length; i += 1) {
      if (marks[i].at === value) {
        return String(marks[i].text);
      }
    }
    return formatTooltipValue(value);
  }

  function pointLabelOf(mark, point, index, dim) {
    var labelIndex = dim === "3d" ? 3 : 2;
    var label = point[labelIndex];
    if (typeof label === "string" && label.trim()) {
      return label;
    }
    var markLabel = typeof mark.label === "string" ? mark.label.trim() : "";
    if (markLabel) {
      var count = (mark.points || []).length;
      return count > 1 ? markLabel + " #" + (index + 1) : markLabel;
    }
    return mark.id + " #" + (index + 1);
  }

  function formatPointTooltip(mark, point, index, axes, dim) {
    var names = dim === "3d" ? ["x", "y", "z"] : ["x", "y"];
    var rows = [];
    for (var i = 0; i < names.length; i += 1) {
      var axis = axes[names[i]];
      /* 轴名与数值之间必须有分隔符：只留空格时，「维度 1 1」这种轴名自带
         数字的提示会读成两个数字。全站圆点提示统一为
         「名称 / 轴 = 值」逐行面板：一行一个轴，换行由 CSS 的 pre-line 保留。 */
      rows.push(axis.label + " = " + axisTooltipValue(axis, point[i]));
    }
    return pointLabelOf(mark, point, index, dim) + "\n" + rows.join("\n");
  }

  function pointMarkIsInteractive(mark) {
    if (!mark) {
      return false;
    }
    if (mark.tooltips === false) {
      return false;
    }
    if (mark.tooltips === true) {
      return true;
    }
    if (typeof mark.label === "string" && mark.label.trim()) {
      return true;
    }
    var labelIndex = mark.type === "point3" ? 3 : 2;
    var points = mark.points || [];
    for (var i = 0; i < points.length; i += 1) {
      var label = points[i][labelIndex];
      if (typeof label === "string" && label.trim()) {
        return true;
      }
    }
    return false;
  }

  /* 在 {x, y, ...} 目标数组里找半径内最近的一个；等距时保留先登记的。
     返回 { target, distance }，供调用方与注解命中距离比较。 */
  function nearestTarget(targets, x, y, radius) {
    var limit = radius == null ? 16 : radius;
    var best = null;
    var bestDistance = Infinity;
    for (var i = 0; i < targets.length; i += 1) {
      var target = targets[i];
      var dx = target.x - x;
      var dy = target.y - y;
      var distance = Math.sqrt(dx * dx + dy * dy);
      if (distance <= limit && distance < bestDistance) {
        bestDistance = distance;
        best = target;
      }
    }
    return best ? { target: best, distance: bestDistance } : null;
  }

  function annotationTarget(annotation) {
    return {
      kind: "annotation",
      id: annotation.id,
      label: annotation.label,
      tone: annotation.tone || "default",
    };
  }

  function pointTarget(point) {
    return {
      kind: "point",
      id: point.key,
      label: point.label,
      key: point.key,
    };
  }

  function resolveTarget(annotationHit, annotationsById, pointHit, pointCoreRadius) {
    if (annotationHit && annotationsById[annotationHit.id]) {
      /* 注解环套在数据点上时，环心与球心重合。给球心留一小块「核心区」：
         点在核心区内一律算点数据，避免点球心却弹出注解说明；核心区外
         仍按原来的距离规则，点注解环边缘即可看注解。 */
      if (
        pointHit
        && typeof pointCoreRadius === "number"
        && pointHit.distance <= pointCoreRadius
      ) {
        return pointTarget(pointHit.target);
      }
      if (!pointHit || annotationHit.distance <= pointHit.distance) {
        return annotationTarget(annotationsById[annotationHit.id]);
      }
    }
    return pointHit ? pointTarget(pointHit.target) : null;
  }

  /* 当前提示目标的状态机：同一时刻只有一个目标。
     2D / 3D 后端共用，避免两边各写一份切换与收起逻辑。 */
  function createTargetState(hide) {
    var active = null;
    function replace(target) {
      if (active) {
        hide(active.id);
      }
      active = target;
    }
    return {
      get: function () {
        return active;
      },
      annotation: function (annotation) {
        replace(annotationTarget(annotation));
      },
      toggle: function (target) {
        if (active && active.id === target.id) {
          replace(null);
          return;
        }
        replace(target);
      },
      clear: function () {
        replace(null);
      },
    };
  }

  /* 校验图表 spec，返回问题列表（空数组 = 合法）。 */
  function validateSpec(spec) {
    var problems = [];
    if (!spec || typeof spec !== "object") {
      return ["spec 必须是对象"];
    }
    if (spec.dim !== "2d" && spec.dim !== "3d") {
      problems.push('dim 必须是 "2d" 或 "3d"');
    }
    if (typeof spec.data !== "string" || !spec.data) {
      problems.push("data 必须是非空字符串");
    }
    var axes = spec.axes;
    if (!axes || typeof axes !== "object") {
      problems.push("axes 必须是对象");
    } else {
      var needed = spec.dim === "3d" ? ["x", "y", "z"] : ["x", "y"];
      for (var i = 0; i < needed.length; i += 1) {
        var name = needed[i];
        var axis = axes[name];
        if (!axis || typeof axis.label !== "string" || !axis.label) {
          problems.push("axes." + name + ".label 必须是非空字符串");
        } else if (typeof axis.min !== "number" || typeof axis.max !== "number") {
          problems.push("axes." + name + " 必须有数值 min/max");
        }
      }
    }
    if (typeof spec.teaching !== "string" || !spec.teaching.trim()) {
      problems.push("teaching 必须是非空字符串");
    }
    if (!Array.isArray(spec.annotations) || spec.annotations.length === 0) {
      problems.push("annotations 至少要有一条");
    } else {
      for (var j = 0; j < spec.annotations.length; j += 1) {
        var item = spec.annotations[j];
        if (!item || typeof item.id !== "string" || !item.id) {
          problems.push("annotations[" + j + "].id 必须是非空字符串");
        }
        if (!item || typeof item.label !== "string" || !item.label) {
          problems.push("annotations[" + j + "].label 必须是非空字符串");
        }
      }
    }
    var linkedItems = spec.linked && Array.isArray(spec.linked.items) ? spec.linked.items : null;
    var hasLinked = !!spec.linked && (!linkedItems || linkedItems.length > 0);
    var hasTimeline = Array.isArray(spec.timeline) && spec.timeline.length > 0;
    if (!hasLinked && !hasTimeline) {
      problems.push("linked 与 timeline 至少要有一个非空");
    }
    return problems;
  }

  /* 时间轴状态：此刻该执行哪一步、进度多少。 */
  function timelineState(steps, elapsed, reduced) {
    if (!Array.isArray(steps) || steps.length === 0) {
      return { done: true, index: -1, progress: 1, final: true };
    }
    if (reduced) {
      return { done: true, index: steps.length - 1, progress: 1, final: true };
    }
    for (var i = 0; i < steps.length; i += 1) {
      var step = steps[i];
      var at = step.at || 0;
      var duration = step.duration == null ? 600 : step.duration;
      if (elapsed < at + duration) {
        var progress = duration > 0 ? (elapsed - at) / duration : 1;
        if (progress < 0) {
          progress = 0;
        }
        if (progress > 1) {
          progress = 1;
        }
        return { done: false, index: i, progress: progress, final: false };
      }
    }
    return { done: true, index: steps.length - 1, progress: 1, final: false };
  }

  /* 提示框排布：每个气泡想待在锚点的位置，但彼此不能压住。

     items: [{key, desired, width, height}]（desired = 锚点位置）
     bounds: {min, max}（可放置的范围）
     axis: "x" 横向排（提示框在画布下方），"y" 纵向排（提示框在右侧）
     返回排好的数组，每项带上最终 left / top。
  */
  function layoutCallouts(items, bounds, gap, axis) {
    var horizontal = axis === "x";
    var sizeKey = horizontal ? "width" : "height";
    var posKey = horizontal ? "left" : "top";
    var spacing = gap == null ? 8 : gap;
    var sorted = items.slice().sort(function (a, b) {
      return a.desired - b.desired;
    });
    var i;
    /* 起始位置就是锚点位置 */
    for (i = 0; i < sorted.length; i += 1) {
      sorted[i][posKey] = sorted[i].desired;
    }
    /* 先往后推开 */
    for (i = 1; i < sorted.length; i += 1) {
      var minPos = sorted[i - 1][posKey] + sorted[i - 1][sizeKey] + spacing;
      if (sorted[i][posKey] < minPos) {
        sorted[i][posKey] = minPos;
      }
    }
    /* 整体超出末边界就整体前移，再从后往前压一遍 */
    var last = sorted[sorted.length - 1];
    if (last) {
      var overflow = last[posKey] + last[sizeKey] - bounds.max;
      if (overflow > 0) {
        for (i = 0; i < sorted.length; i += 1) {
          sorted[i][posKey] -= overflow;
        }
        for (i = sorted.length - 2; i >= 0; i -= 1) {
          var limit = sorted[i + 1][posKey] - sorted[i][sizeKey] - spacing;
          if (sorted[i][posKey] > limit) {
            sorted[i][posKey] = limit;
          }
        }
      }
    }
    /* 不能越出起点 */
    for (i = 0; i < sorted.length; i += 1) {
      if (sorted[i][posKey] < bounds.min) {
        sorted[i][posKey] = bounds.min;
      }
    }
    return sorted;
  }

  /* 给一个标签找一个不压住别人的位置。
     items: [{x, y, width, height}]（候选位置，按优先级排列）
     avoid: [{x0, y0, x1, y1}]（已占用的区域）
     bounds: {min, max}（可用范围，水平方向）
     返回选中的下标；全都压住时返回罚分最小的那个。

     罚分统一用面积（像素²）：压住别人的面积 + 越出边界的面积，
     两者量纲一致，才能公平比较。 */
  function pickLabelSpot(items, avoid, bounds) {
    var best = -1;
    var bestScore = Infinity;
    for (var i = 0; i < items.length; i += 1) {
      var item = items[i];
      var score = 0;
      for (var j = 0; j < avoid.length; j += 1) {
        var other = avoid[j];
        var ox = Math.min(item.x + item.width, other.x1) - Math.max(item.x, other.x0);
        var oy = Math.min(item.y + item.height, other.y1) - Math.max(item.y, other.y0);
        if (ox > 0 && oy > 0) {
          score += ox * oy;
        }
      }
      if (bounds) {
        if (item.x < bounds.min) {
          score += (bounds.min - item.x) * item.height;
        }
        if (item.x + item.width > bounds.max) {
          score += (item.x + item.width - bounds.max) * item.height;
        }
      }
      if (score < bestScore) {
        bestScore = score;
        best = i;
      }
      if (score === 0) {
        break;
      }
    }
    return best;
  }

  /* 多边形的面积重心（标准公式，收尾的重复点不影响结果）。
     给「整个形状」的注解用它当锚点：顶点只是轮廓上的一个角，
     标在那里读者会以为在讲那个角，而不是这个形状。 */
  function polygonCentroid(points) {
    if (!Array.isArray(points) || points.length === 0) {
      return null;
    }
    var area = 0;
    var cx = 0;
    var cy = 0;
    var count = points.length;
    for (var i = 0; i < count; i += 1) {
      var j = (i + 1) % count;
      var cross = points[i][0] * points[j][1] - points[j][0] * points[i][1];
      area += cross;
      cx += (points[i][0] + points[j][0]) * cross;
      cy += (points[i][1] + points[j][1]) * cross;
    }
    area /= 2;
    if (Math.abs(area) < 1e-12) {
      /* 退化多边形（点重合）：退回顶点平均。 */
      var sumX = 0;
      var sumY = 0;
      for (var k = 0; k < count; k += 1) {
        sumX += points[k][0];
        sumY += points[k][1];
      }
      return [sumX / count, sumY / count];
    }
    return [cx / (6 * area), cy / (6 * area)];
  }

  return {
    scaleLinear: scaleLinear,
    niceTicks: niceTicks,
    collectNumbers: collectNumbers,
    formatNumber: formatNumber,
    formatTooltipValue: formatTooltipValue,
    formatPointTooltip: formatPointTooltip,
    pointMarkIsInteractive: pointMarkIsInteractive,
    nearestTarget: nearestTarget,
    annotationTarget: annotationTarget,
    pointTarget: pointTarget,
    resolveTarget: resolveTarget,
    createTargetState: createTargetState,
    validateSpec: validateSpec,
    timelineState: timelineState,
    layoutCallouts: layoutCallouts,
    pickLabelSpot: pickLabelSpot,
    polygonCentroid: polygonCentroid,
  };
});
