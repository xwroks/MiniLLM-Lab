/* Pure logic for the chart runtime.
   It touches neither the DOM nor three.js, so it can be tested directly under Node;
   in the browser it is exposed on window.LLMLabChartCore, and in Node it goes through module.exports. */
(function (root, factory) {
  var api = factory();
  if (typeof module === "object" && module.exports) {
    module.exports = api;
  } else {
    root.LLMLabChartCore = api;
  }
})(typeof globalThis !== "undefined" ? globalThis : this, function () {
  "use strict";

  /* Linear scale: maps [d0, d1] onto [r0, r1]. */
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

  /* Choose "nice" ticks: step sizes land on 1/2/5 × 10^k. */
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
    /* The step decides how many decimals are needed: a 0.2 step should give 0.6 rather than 0.6000000000000001. */
    var decimals = Math.max(0, -Math.floor(Math.log10(step)) + 1);
    var ticks = [];
    for (var value = start; value <= max + step * 1e-9; value += step) {
      ticks.push(Number((Math.round(value / step) * step).toFixed(decimals)));
    }
    return ticks;
  }

  /* Recursively collect every numeric value in the data. */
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

  /* Keep a fixed number of decimals and strip trailing zeros. */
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

  /* A single numeric value in tooltip text: choose decimals by magnitude.
     Floating-point noise is rounded to zero and tiny values use scientific notation, so 4.4e-17 or 0.000329
     is not displayed as a misleading 0. */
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
      /* There must be a separator between the axis name and the value: with only a space, a tooltip for
         an axis whose name contains a number ("Dimension 1 1") would read as two numbers. All point tooltips
         across the site use the line-per-axis panel "name / axis = value"; CSS pre-line preserves the newlines. */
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

  /* Find the closest target within radius in the {x, y, ...} target array; on ties keep the one registered first.
     Returns { target, distance } so callers can compare it with an annotation's hit distance. */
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
      /* When an annotation ring sits on a data point, the ring center coincides with the sphere center.
         Reserve a small "core zone" around the sphere center: clicks inside the core zone always count
         as the data point, so clicking the sphere center never pops up the annotation; outside the core
         zone the original distance rule still applies, and clicking the annotation ring edge shows the
         annotation. */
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

  /* State machine for the current tooltip target: only one target exists at a time.
     Shared by the 2D / 3D backends so neither has to implement its own switch-and-dismiss logic. */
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

  /* Validate a chart spec and return a list of problems (an empty array = valid). */
  function validateSpec(spec) {
    var problems = [];
    if (!spec || typeof spec !== "object") {
      return ["spec must be an object"];
    }
    if (spec.dim !== "2d" && spec.dim !== "3d") {
      problems.push('dim must be "2d" or "3d"');
    }
    if (typeof spec.data !== "string" || !spec.data) {
      problems.push("data must be a non-empty string");
    }
    var axes = spec.axes;
    if (!axes || typeof axes !== "object") {
      problems.push("axes must be an object");
    } else {
      var needed = spec.dim === "3d" ? ["x", "y", "z"] : ["x", "y"];
      for (var i = 0; i < needed.length; i += 1) {
        var name = needed[i];
        var axis = axes[name];
        if (!axis || typeof axis.label !== "string" || !axis.label) {
          problems.push("axes." + name + ".label must be a non-empty string");
        } else if (typeof axis.min !== "number" || typeof axis.max !== "number") {
          problems.push("axes." + name + " must have numeric min/max");
        }
      }
    }
    if (typeof spec.teaching !== "string" || !spec.teaching.trim()) {
      problems.push("teaching must be a non-empty string");
    }
    if (!Array.isArray(spec.annotations) || spec.annotations.length === 0) {
      problems.push("annotations must have at least one entry");
    } else {
      for (var j = 0; j < spec.annotations.length; j += 1) {
        var item = spec.annotations[j];
        if (!item || typeof item.id !== "string" || !item.id) {
          problems.push("annotations[" + j + "].id must be a non-empty string");
        }
        if (!item || typeof item.label !== "string" || !item.label) {
          problems.push("annotations[" + j + "].label must be a non-empty string");
        }
      }
    }
    var linkedItems = spec.linked && Array.isArray(spec.linked.items) ? spec.linked.items : null;
    var hasLinked = !!spec.linked && (!linkedItems || linkedItems.length > 0);
    var hasTimeline = Array.isArray(spec.timeline) && spec.timeline.length > 0;
    if (!hasLinked && !hasTimeline) {
      problems.push("at least one of linked or timeline must be non-empty");
    }
    return problems;
  }

  /* Timeline state: which step should run now and how far along it is. */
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

  /* Callout layout: each bubble wants to sit at its anchor, but bubbles must not cover one another.

     items: [{key, desired, width, height}] (desired = anchor position)
     bounds: {min, max} (placement range)
     axis: "x" lays out horizontally (callouts below the canvas), "y" vertically (callouts on the right)
     Returns the placed array, with the final left / top on each item.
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
    /* Start at the anchor position */
    for (i = 0; i < sorted.length; i += 1) {
      sorted[i][posKey] = sorted[i].desired;
    }
    /* First push forward to clear the previous one */
    for (i = 1; i < sorted.length; i += 1) {
      var minPos = sorted[i - 1][posKey] + sorted[i - 1][sizeKey] + spacing;
      if (sorted[i][posKey] < minPos) {
        sorted[i][posKey] = minPos;
      }
    }
    /* If the whole group overflows the far bound, shift it back as a whole, then compress from the end toward the start */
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
    /* Must not cross the start bound */
    for (i = 0; i < sorted.length; i += 1) {
      if (sorted[i][posKey] < bounds.min) {
        sorted[i][posKey] = bounds.min;
      }
    }
    return sorted;
  }

  /* Flow legend items left-to-right into rows that fit between `left` and `right`.
     widths: measured item widths in order; options: {left, right, gap}.
     Returns {placements: [{left, row, width}], rowCount}. A single item wider than the
     available row is kept on its own row so the caller can still see where it overflowed. */
  function layoutLegendRows(widths, options) {
    var left = options && typeof options.left === "number" ? options.left : 0;
    var right = options && typeof options.right === "number" ? options.right : left;
    var gap = options && typeof options.gap === "number" ? options.gap : 24;
    var x = left;
    var row = 0;
    var placements = [];
    for (var i = 0; i < widths.length; i += 1) {
      var width = widths[i];
      if (x > left && x + width > right + 0.5) {
        row += 1;
        x = left;
      }
      placements.push({ left: x, row: row, width: width });
      x += width + gap;
    }
    return { placements: placements, rowCount: widths.length ? row + 1 : 0 };
  }

  /* Find a spot for a label that does not cover anything else.
     items: [{x, y, width, height}] (candidate positions, in priority order)
     avoid: [{x0, y0, x1, y1}] (occupied regions)
     bounds: {min, max} (available horizontal range)
     Returns the index of the chosen spot; if every candidate overlaps, returns the one with the lowest penalty.

     Penalty is always an area (pixels²): area overlapping others + area outside the bounds,
     so both terms share the same unit and compare fairly. */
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

  /* Area centroid of a polygon (standard formula; a repeated closing point does not change the result).
     Used as the anchor for annotations about the whole shape: a vertex is only a corner on the outline, and
     labeling it there would make readers think the annotation is about that corner rather than the shape. */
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
      /* Degenerate polygon (coincident points): fall back to the average of the vertices. */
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
    layoutLegendRows: layoutLegendRows,
    pickLabelSpot: pickLabelSpot,
    polygonCentroid: polygonCentroid,
  };
});
