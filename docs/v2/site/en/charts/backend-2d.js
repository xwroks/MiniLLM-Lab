/* 2D chart backend: orthographic camera + pixel coordinates (x right, y down, matching SVG).
   All text lives in the HTML overlay instead of 3D sprites, keeping it sharp, selectable, and accessible. */
(function () {
  "use strict";

  var Core = window.LLMLabChartCore;
  var BG = "#FAF8F5";
  var GRID = "#E2DED7";
  var AXIS = "#5A6172";

  /* Canvas background, grid, and axis colors all come from theme tokens;
     switching between light and dark mode only redraws — it never rebuilds the chart instance. */
  function themeColors() {
    var styles = getComputedStyle(document.documentElement);
    return {
      bg: styles.getPropertyValue("--chart-bg").trim() || BG,
      grid: styles.getPropertyValue("--chart-grid").trim() || GRID,
      axis: styles.getPropertyValue("--chart-axis").trim() || AXIS,
    };
  }
  /* Equal left and right padding keeps the plot area horizontally centered; the bottom
     holds the ticks, axis names, legend, and tooltip rail.
     The left margin must fit the y-axis ticks (which can be six digits like 500000) and the
     y-axis title, so the actual margin grows with the tick width (see plotArea). */
  var PAD = { left: 70, right: 70, top: 30, bottom: 60 };
  var LEGEND_HEIGHT = 18;
  /* Legend rows flow from measured item widths: 24px between entries, 4px between rows.
     The first row starts at the same y as before (area.y1 + 52); extra rows or a wrapped
     x-axis title push the plot bottom up so nothing enters the bottom rail or gets clipped. */
  var LEGEND_GAP = 24;
  var LEGEND_ROW_GAP = 4;
  /* CSS line-height 1.3 at 15px: one text line is ~19.5px; 20px is the single-line budget. */
  var X_LINE_HEIGHT = 20;
  var TITLE_TOP = 10;
  /* Gap from the title's last line to the plot top: the top y tick is centered on the plot
     top and rises ~10px above it, so the gap must clear half a tick line. */
  var TITLE_GAP = 14;
  /* Tooltip rail height: tooltips sit below the canvas so the plot area can stay centered in the full canvas. */
  var RAIL_HEIGHT = 92;

  /* How wide the y-axis ticks are (e.g., 500000 is about 44px) determines how wide the left margin
     must be so the y-axis title has room and does not overlap the ticks. */
  var measureCanvas = null;

  function textWidth(text, fontSize) {
    if (!measureCanvas) {
      measureCanvas = document.createElement("canvas");
    }
    var ctx = measureCanvas.getContext("2d");
    ctx.font = fontSize + 'px "Noto Sans SC", "Source Han Sans SC", '
      + '"PingFang SC", "Microsoft YaHei", sans-serif';
    return ctx.measureText(text).width;
  }

  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) {
      node.className = className;
    }
    if (text != null) {
      node.textContent = text;
    }
    return node;
  }

  function create(stage, spec, prepared, options) {
    var core = options.core || Core;
    var canvas = el("canvas", "chart-canvas");
    var overlay = el("div", "chart-overlay");
    var leaders = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    leaders.setAttribute("class", "chart-leaders");
    leaders.setAttribute("width", "100%");
    leaders.setAttribute("height", "100%");
    /* Tooltips sit in the bottom "annotation rail" so they never cover the plot; thin leader lines connect them back to their dot. */
    var rail = el("div", "chart-rail");
    stage.appendChild(canvas);
    stage.appendChild(leaders);
    stage.appendChild(rail);
    stage.appendChild(overlay);
    var callouts = {};

    var renderer = new THREE.WebGLRenderer({ canvas: canvas, antialias: true });
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
    var scene = new THREE.Scene();
    scene.background = new THREE.Color(themeColors().bg);
    var camera = new THREE.OrthographicCamera(0, 1, 1, 0, -100, 100);

    var width = 1;
    var height = 1;
    var marks = prepared.marks || [];
    var progress = {};
    var annotationOn = {};
    /* Current tooltip target: either an annotation or a regular data point; only one is active at a time. */
    var targetState = core.createTargetState(hideAnnotation);
    /* Clickable annotation dots: id -> canvas coordinates (same CSS pixel space as mouse events). */
    var markerPoints = {};
    /* Clickable data points in this frame: screen coordinates + tooltip text. */
    var pointTargets = [];
    var focusId = null;
    var insetNode = null;
    /* When no tooltip is open the annotation rail is empty; this hint tells readers the dots are clickable. */
    var hintNode = null;
    var marksById = {};
    var annotationsById = {};
    var hidden = options.initialHidden || [];

    marks.forEach(function (mark) {
      marksById[mark.id] = mark;
      progress[mark.id] = hidden.indexOf(mark.id) >= 0 ? 0 : 1;
    });

    (spec.annotations || []).forEach(function (annotation) {
      annotationsById[annotation.id] = annotation;
    });

    /* Layout measurements are cached per stage width: a render during the timeline animation
       must not rebuild probe nodes every frame. resize() invalidates the caches. */
    var titleCache = { width: -1, height: 26 };
    var xTitleCache = { width: -1, height: X_LINE_HEIGHT };
    var legendCache = { width: -1, count: -1, widths: [], heights: [] };

    /* Measure the wrapped title height with the real CSS (absolute left/right insets, max-width,
       line-height) so the plot top can clear however many lines the title actually takes. */
    function titleHeight() {
      if (!spec.title) {
        return 0;
      }
      if (titleCache.width === width) {
        return titleCache.height;
      }
      var probe = el("div", "chart-title", spec.title);
      probe.style.visibility = "hidden";
      overlay.appendChild(probe);
      var height = probe.offsetHeight || 26;
      overlay.removeChild(probe);
      titleCache = { width: width, height: height };
      return height;
    }

    /* Measure how tall the x-axis title becomes after CSS wrapping inside the stage. */
    function xTitleHeight() {
      if (xTitleCache.width === width) {
        return xTitleCache.height;
      }
      var probe = el("span", "chart-axis-label", axisName("x", spec.axes.x.label));
      probe.style.left = "0px";
      probe.style.top = "0px";
      probe.style.visibility = "hidden";
      overlay.appendChild(probe);
      var height = probe.offsetHeight || X_LINE_HEIGHT;
      overlay.removeChild(probe);
      xTitleCache = { width: width, height: height };
      return height;
    }

    function legendEntries() {
      return marks.filter(function (mark) { return !mark.hideLegend; });
    }

    /* Measure legend item boxes with the real CSS so wrapping and row heights match the DOM. */
    function legendWidths() {
      var entries = legendEntries();
      if (legendCache.width === width && legendCache.count === entries.length) {
        return legendCache;
      }
      var probes = entries.map(function (mark) {
        var entry = el("span", "chart-legend-item");
        var dot = el("span", "chart-legend-dot");
        dot.style.background = mark.color;
        entry.appendChild(dot);
        entry.appendChild(el("span", "chart-legend-label", mark.label || mark.id));
        entry.style.left = "0px";
        entry.style.top = "0px";
        entry.style.visibility = "hidden";
        overlay.appendChild(entry);
        return entry;
      });
      var widths = probes.map(function (node) { return node.offsetWidth; });
      var heights = probes.map(function (node) { return node.offsetHeight || 20; });
      probes.forEach(function (node) { overlay.removeChild(node); });
      legendCache = { width: width, count: entries.length, widths: widths, heights: heights };
      return legendCache;
    }

    /* Flow the legend entries into rows inside the stage. Wide layouts align the legend with
       the plot's left edge (unchanged from before); narrow layouts use the full stage width. */
    function legendFlow(area) {
      var entries = legendEntries();
      var measured = legendWidths();
      var left = width < 600 ? 12 : area.x0;
      var right = width - 12;
      var flow = core.layoutLegendRows(measured.widths, {
        left: left, right: right, gap: LEGEND_GAP,
      });
      var rowHeights = [];
      flow.placements.forEach(function (placement, index) {
        rowHeights[placement.row] = Math.max(
          rowHeights[placement.row] || 0, measured.heights[index]
        );
      });
      var height = 0;
      for (var row = 0; row < flow.rowCount; row += 1) {
        height += rowHeights[row] + (row ? LEGEND_ROW_GAP : 0);
      }
      return {
        entries: entries,
        placements: flow.placements,
        rowHeights: rowHeights,
        rowCount: flow.rowCount,
        height: height,
        left: left,
        right: right,
      };
    }

    /* Equal aspect: narrow (rather than widen) the plot area so 1 unit of x and y have the same length.
       Widening the domain would leave large blank areas in the coordinate system and shrink the figure to a tiny patch. */
    function applyEqualAspect(area) {
      if (!spec.equalAspect) {
        return;
      }
      var xSpan = spec.axes.x.max - spec.axes.x.min;
      var ySpan = spec.axes.y.max - spec.axes.y.min;
      var availableW = area.x1 - area.x0;
      var availableH = area.y1 - area.y0;
      var neededW = availableH * (xSpan / ySpan);
      if (neededW > 0 && neededW < availableW) {
        var shift = (availableW - neededW) / 2;
        area.x0 += shift;
        area.x1 = area.x0 + neededW;
      }
    }

    function plotArea() {
      /* Equal left and right padding keeps the plot area centered in the canvas.
         The left margin grows with the y-axis tick width: six-digit ticks (like 500000) are
         wider than the default 70px, and without the extra room the tick labels would spill out
         of the canvas and the y-axis title would be squeezed out too. */
      var yTicks = core.niceTicks(
        spec.axes.y.min, spec.axes.y.max, spec.axes.y.ticks || 6
      );
      var widest = 0;
      yTicks.forEach(function (tick) {
        widest = Math.max(widest, textWidth(core.formatNumber(tick, 3), 15));
      });
      /* The categorical y-axis has no numeric ticks; the row labels such as "Head 0 · it"
         take up the real width. If they are not counted in the left margin, the y-axis title
         gets pushed onto the ticks or even crushed into a blob. */
      (spec.axes.y.marks || []).forEach(function (item) {
        widest = Math.max(widest, textWidth(item.text, 15));
      });
      /* tick width + 8px gap + y-axis title width (about 19px) + 10px gap */
      var margin = Math.max(PAD.left, Math.ceil(widest + 8 + 19 + 10));
      var y0 = spec.title
        ? Math.max(PAD.top + 28, TITLE_TOP + titleHeight() + TITLE_GAP)
        : PAD.top;
      var xWrapExtra = Math.max(0, xTitleHeight() - X_LINE_HEIGHT);
      /* Single-row legends and single-line axis titles keep the original bottom budget
         (PAD.bottom + LEGEND_HEIGHT = 78px). Wrapped rows/titles add exactly the height they need. */
      var baseBottom = PAD.bottom + LEGEND_HEIGHT;
      var area = { x0: margin, x1: width - margin, y0: y0, y1: height - railHeight() - baseBottom };
      /* The legend's left edge can depend on the equal-aspect shift, which depends on y1;
         iterate a couple of times so both settle at narrow widths. */
      for (var pass = 0; pass < 4; pass += 1) {
        applyEqualAspect(area);
        var flow = legendFlow(area);
        var needed = 58 + xWrapExtra + flow.height;
        var nextY1 = height - railHeight() - Math.max(baseBottom, needed);
        if (pass > 0 && Math.abs(nextY1 - area.y1) < 0.5) {
          break;
        }
        area.x0 = margin;
        area.x1 = width - margin;
        area.y1 = nextY1;
      }
      applyEqualAspect(area);
      return area;
    }

    /* Bottom tooltip rail: reserve space only when the chart actually has annotations. */
    function railHeight() {
      var list = spec.annotations || [];
      return list.length ? RAIL_HEIGHT : 0;
    }

    /* Tooltips go into the bottom annotation rail and connect back to their dot with a thin leader line.
       First collect the horizontal position each visible tooltip wants, then lay them out together so they never overlap. */
    function placeCallouts(items) {
      var entries = items.map(function (item) {
        var bubble = callouts[item.annotation.id];
        if (!bubble) {
          bubble = el("span", "chart-callout", item.annotation.label);
          if (item.annotation.tone === "warn") {
            bubble.classList.add("is-warn");
          }
          if (item.annotation.isPoint) {
            bubble.classList.add("is-point");
          }
          rail.appendChild(bubble);
          callouts[item.annotation.id] = bubble;
        }
        bubble.style.display = "";
        return {
          key: item.annotation.id,
          annotation: item.annotation,
          bubble: bubble,
          px: item.px,
          py: item.py,
          width: bubble.offsetWidth || 180,
          height: bubble.offsetHeight || 36,
          /* Place each bubble as directly below its anchor point as possible so the leader line is nearly vertical */
          desired: item.px,
        };
      });
      var placed = core.layoutCallouts(
        entries, { min: 10, max: width - 10 }, 12, "x"
      );
      placed.forEach(function (entry) {
        /* The bubble is positioned inside the bottom rail, relative to the rail; the leader line is positioned in the full canvas. */
        entry.bubble.style.left = entry.left + "px";
        entry.bubble.style.top = "12px";
        var line = leaderOf(entry.annotation);
        /* The leader line starts at the bubble's top edge, exits the rail, and points at the dot */
        line.setAttribute("points", [
          entry.left + entry.width / 2 + "," + (height - railHeight() + 12),
          entry.left + entry.width / 2 + "," + (height - railHeight() - 6),
          entry.px + "," + entry.py,
        ].join(" "));
        line.style.display = "";
      });
    }

    function leaderOf(annotation) {
      var id = annotation.id;
      var line = leaders.querySelector('[data-id="' + id + '"]');
      if (!line) {
        line = document.createElementNS("http://www.w3.org/2000/svg", "polyline");
        line.setAttribute("data-id", id);
        line.setAttribute(
          "class",
          "chart-leader" + (annotation.tone === "warn" ? " is-warn" : "")
        );
        leaders.appendChild(line);
      }
      return line;
    }

    function hideAnnotation(id) {
      var bubble = callouts[id];
      if (bubble) {
        bubble.style.display = "none";
      }
      var line = leaders.querySelector('[data-id="' + id + '"]');
      if (line) {
        line.style.display = "none";
      }
    }

    function scales() {
      var area = plotArea();
      var xAxis = spec.axes.x;
      var yAxis = spec.axes.y;
      var xDomain = [xAxis.min, xAxis.max];
      var yDomain = [yAxis.min, yAxis.max];
      return {
        area: area,
        xDomain: xDomain,
        yDomain: yDomain,
        x: core.scaleLinear(xDomain, [area.x0, area.x1]),
        y: core.scaleLinear(yDomain, [area.y1, area.y0]),
      };
    }

    function clearScene() {
      while (scene.children.length) {
        var child = scene.children.pop();
        if (child.geometry) {
          child.geometry.dispose();
        }
      }
    }

    function addPolyline(points, color, fraction) {
      if (points.length < 2) {
        return;
      }
      var geometry = new THREE.BufferGeometry().setFromPoints(
        points.map(function (point) { return new THREE.Vector3(point[0], point[1], 0); })
      );
      geometry.setDrawRange(0, Math.max(2, Math.round(points.length * fraction)));
      var line = new THREE.Line(geometry, new THREE.LineBasicMaterial({ color: color }));
      scene.add(line);
    }

    function addBar(points, color, fraction, scale) {
      points.forEach(function (point) {
        /* The 4th element is the width; the 3rd is reserved for the label text (matching the point convention). */
        /* Width is a fraction of "1 data unit": 0.6 means the bar takes 60% of its slot. */
        var width = (typeof point[3] === "number" ? point[3] : 0.6)
          * (scale.x(1) - scale.x(0));
        var top = scale.y(point[1]);
        var bottom = scale.y(0);
        var height = Math.abs(bottom - top) * fraction;
        var geometry = new THREE.PlaneGeometry(width, Math.max(height, 0.5));
        /* The 2D camera flips the y-axis (top=0 / bottom=h), which reverses triangle winding,
           so single-sided materials get back-face culled — this must be double-sided or the whole bar disappears. */
        var material = new THREE.MeshBasicMaterial({ color: color, side: THREE.DoubleSide });
        var bar = new THREE.Mesh(geometry, material);
        bar.position.set(scale.x(point[0]), bottom - height / 2, 0);
        scene.add(bar);
      });
    }

    /* Closed polygons (the squares in matrix transformations): stroke + very light fill; fraction controls how much has "grown in". */
    function addPolygon(points, color, fraction, scale, dashed) {
      var projected = points.map(function (point) {
        return [scale.x(point[0]), scale.y(point[1])];
      });
      var count = Math.max(2, Math.round(projected.length * fraction));
      var geometry = new THREE.BufferGeometry();
      var vertices = [];
      var segments = Math.min(count - 1, projected.length - 1);
      for (var i = 0; i < segments; i += 1) {
        var a = projected[i];
        var b = projected[i + 1];
        vertices.push(a[0], a[1], 0, b[0], b[1], 0);
      }
      geometry.setAttribute("position", new THREE.Float32BufferAttribute(vertices, 3));
      var lineMaterial = new THREE.LineBasicMaterial({ color: color });
      if (dashed) {
        lineMaterial.dashed = true;
      }
      var lines = new THREE.LineSegments(geometry, lineMaterial);
      if (dashed) {
        lines.computeLineDistances();
      }
      scene.add(lines);
      if (fraction >= 1 && projected.length > 2) {
        var shape = new THREE.Shape();
        shape.moveTo(projected[0][0], projected[0][1]);
        for (var j = 1; j < projected.length; j += 1) {
          shape.lineTo(projected[j][0], projected[j][1]);
        }
        var fillMaterial = new THREE.MeshBasicMaterial({
          color: color, transparent: true, opacity: 0.14, side: THREE.DoubleSide,
        });
        scene.add(new THREE.Mesh(new THREE.ShapeGeometry(shape), fillMaterial));
      }
      /* Vertices are drawn as small dots: in linear transformation figures, "where the corners got pushed" is the point,
         so the vertices must be obvious at a glance. Annotation dots anchor on these vertices.
         Duplicate closing points are drawn once; shared vertices across shapes are registered first and
         emitted together after all shapes are drawn (see drawVertexDots) — otherwise a later shape would cover
         an earlier shape's dot; for example, when four shapes share the origin, the scaled rectangle's origin vertex would be invisible. */
      var drawn = [];
      for (var k = 0; k < count; k += 1) {
        var v = projected[k];
        var isRepeat = drawn.some(function (other) {
          return Math.abs(other[0] - v[0]) < 0.5 && Math.abs(other[1] - v[1]) < 0.5;
        });
        if (isRepeat) {
          continue;
        }
        drawn.push(v);
        registerVertex(v, color);
      }
    }

    /* Half-plane fill: given a line and a known positive-side point, clip the plot area to a polygon and
       shade it lightly. Used to show "above the line is class 1"; no stroke here — the separate line mark draws the boundary. */
    function addHalfPlane(mark, color, scale) {
      var line = mark.line;
      if (!line || line.length < 2 || !mark.positive) {
        return;
      }
      var a = line[0];
      var b = line[1];
      var xMin = spec.axes.x.min;
      var xMax = spec.axes.x.max;
      var yMin = spec.axes.y.min;
      var yMax = spec.axes.y.max;
      var pos = (b[0] - a[0]) * (mark.positive[1] - a[1])
        - (b[1] - a[1]) * (mark.positive[0] - a[0]);
      var sign = pos >= 0 ? 1 : -1;
      function side(p) {
        return sign * ((b[0] - a[0]) * (p[1] - a[1])
          - (b[1] - a[1]) * (p[0] - a[0]));
      }
      var poly = [[xMin, yMin], [xMax, yMin], [xMax, yMax], [xMin, yMax]];
      var out = [];
      for (var i = 0; i < poly.length; i += 1) {
        var p = poly[i];
        var q = poly[(i + 1) % poly.length];
        var sp = side(p);
        var sq = side(q);
        if (sp >= 0) {
          out.push(p);
        }
        if ((sp >= 0) !== (sq >= 0)) {
          var t = sp / (sp - sq);
          out.push([p[0] + (q[0] - p[0]) * t, p[1] + (q[1] - p[1]) * t]);
        }
      }
      if (out.length < 3) {
        return;
      }
      var shape = new THREE.Shape();
      shape.moveTo(scale.x(out[0][0]), scale.y(out[0][1]));
      for (var k = 1; k < out.length; k += 1) {
        shape.lineTo(scale.x(out[k][0]), scale.y(out[k][1]));
      }
      var mesh = new THREE.Mesh(
        new THREE.ShapeGeometry(shape),
        new THREE.MeshBasicMaterial({
          color: color,
          transparent: true,
          opacity: mark.opacity == null ? 0.08 : mark.opacity,
          side: THREE.DoubleSide,
          depthWrite: false,
        })
      );
      /* Draw behind the grid and axes so the translucent fill does not tint lines and dots red. */
      mesh.position.z = -1;
      scene.add(mesh);
    }

    /* Vertices of all polygons within one render, merged by screen position:
       the same position can hold vertices from several shapes (e.g., before and after a transformation both passing through the origin). */
    var vertexSpots = {};

    function vertexKey(x, y) {
      return Math.round(x) + "|" + Math.round(y);
    }

    function registerVertex(point, color) {
      var key = vertexKey(point[0], point[1]);
      if (!vertexSpots[key]) {
        vertexSpots[key] = { x: point[0], y: point[1], colors: [] };
      }
      var spot = vertexSpots[key];
      if (spot.colors.indexOf(color) < 0) {
        spot.colors.push(color);
      }
    }

    /* A vertex used by only one shape becomes a solid dot; a vertex shared by several shapes becomes
       a pie dot split evenly by shape color. That way every shape owns a share of the color at that point
       and is not hidden entirely by the shape drawn last. */
    function drawVertexDots() {
      Object.keys(vertexSpots).forEach(function (key) {
        var spot = vertexSpots[key];
        if (spot.colors.length === 1) {
          var dot = new THREE.Mesh(
            new THREE.CircleGeometry(3, 16),
            new THREE.MeshBasicMaterial({ color: spot.colors[0], side: THREE.DoubleSide })
          );
          dot.position.set(spot.x, spot.y, 1);
          scene.add(dot);
          return;
        }
        var radius = 3.4;
        var share = (2 * Math.PI) / spot.colors.length;
        spot.colors.forEach(function (color, index) {
          /* Draw each wedge a hair past its boundary so antialiasing does not leave a hairline seam between slices. */
          var wedge = new THREE.Mesh(
            new THREE.CircleGeometry(radius, 12, -Math.PI / 2 + index * share, share + 0.02),
            new THREE.MeshBasicMaterial({ color: color, side: THREE.DoubleSide })
          );
          wedge.position.set(spot.x, spot.y, 1.2);
          scene.add(wedge);
        });
      });
    }

    /* Point labels sit beside their dot: on the right by default, flipping to the left near the right edge so they never cover the dot or run off-screen. */
    function placePointLabel(label, x, y) {
      var labelWidth = label.offsetWidth || 60;
      var left = x + 9;
      if (left + labelWidth > width - 6) {
        left = x - 9 - labelWidth;
      }
      left = Math.max(4, Math.min(width - labelWidth - 4, left));
      label.style.left = left + "px";
      label.style.top =
        Math.max(12, Math.min(height - railHeight() - 12, y)) + "px";
    }

    function addPoints(mark, points, color, fraction, scale, size) {
      var count = Math.round(points.length * fraction);
      var interactive = core.pointMarkIsInteractive(mark);
      for (var i = 0; i < count; i += 1) {
        var point = points[i];
        var px = scale.x(point[0]);
        var py = scale.y(point[1]);
        var geometry = new THREE.CircleGeometry(size || 5, 20);
        var material = new THREE.MeshBasicMaterial({ color: color, side: THREE.DoubleSide });
        var dot = new THREE.Mesh(geometry, material);
        dot.position.set(px, py, 0);
        scene.add(dot);
        if (interactive) {
          pointTargets.push({
            key: "point:" + mark.id + ":" + i,
            x: px,
            y: py,
            label: core.formatPointTooltip(mark, point, i, spec.axes, "2d"),
          });
        }
        /* The third element of a point is its label text (same meaning as point[3] in the 3D backend) */
        if (point[2]) {
          var label = el("span", "chart-point-label", point[2]);
          overlay.appendChild(label);
          placePointLabel(label, px, py);
        }
      }
    }

    function addBand(band, color, scale) {
      var geometry = new THREE.PlaneGeometry(
        Math.abs(scale.x(band.x1) - scale.x(band.x0)),
        Math.abs(scale.y(band.y1) - scale.y(band.y0))
      );
      var material = new THREE.MeshBasicMaterial({
        color: color, transparent: true, opacity: 0.16, side: THREE.DoubleSide,
      });
      var plane = new THREE.Mesh(geometry, material);
      plane.position.set(
        (scale.x(band.x0) + scale.x(band.x1)) / 2,
        (scale.y(band.y0) + scale.y(band.y1)) / 2,
        0
      );
      scene.add(plane);
    }

    function addCells(cells, color, fraction, scale) {
      var rows = cells.rows.length;
      var cols = cells.cols.length;
      /* One cell is exactly 1 data unit — do not divide by row/column count again or cells collapse into thin strips. */
      var cellWidth = scale.x(1) - scale.x(0);
      var cellHeight = scale.y(0) - scale.y(1);
      var flat = [];
      cells.values.forEach(function (row) { flat = flat.concat(row); });
      var max = Math.max.apply(null, flat.concat([0]));
      var min = Math.min.apply(null, flat.concat([0]));
      var total = flat.length;
      var shown = Math.round(total * fraction);
      var index = 0;
      cells.values.forEach(function (row, r) {
        row.forEach(function (value, c) {
          if (index >= shown) {
            index += 1;
            return;
          }
          index += 1;
          var t = max === min ? 0 : (value - min) / (max - min);
          var geometry = new THREE.PlaneGeometry(cellWidth * 0.94, cellHeight * 0.94);
          var material = new THREE.MeshBasicMaterial({ color: color, side: THREE.DoubleSide });
          /* Sometimes color encodes semantics rather than magnitude (e.g., TP/FN/FP/TN in a confusion matrix).
             Cells may specify their own color so that "large TN" is not painted the same red as "FN error". */
          var custom = cells.cellColors && cells.cellColors[r] && cells.cellColors[r][c];
          if (custom) {
            material.color.set(custom);
          } else if (t <= 1e-9) {
            /* Zero values (e.g., positions blocked by a mask) are drawn near-white so cells outside the "band" are obvious at a glance. */
            material.color.setHex(0xEDF0F5);
          } else {
            /* The heatmap uses a single hue from light to dark: hue does not vary with value, so readers do not
               misread "small/large" as two categories; zero values still use the near-white background. */
            material.color.setHSL(0.68, 0.65, 0.92 - 0.42 * t);
          }
          var cell = new THREE.Mesh(geometry, material);
          cell.position.set(scale.x(c + 0.5), scale.y(rows - r - 0.5), 0);
          scene.add(cell);
          /* Write the value directly in the cell: color depth alone cannot convey exact counts in a heatmap. */
          var textValue = cells.labels && cells.labels[r] && cells.labels[r][c];
          if (textValue != null) {
            var label = el("span", "chart-cell-label", String(textValue));
            label.style.left = scale.x(c + 0.5) + "px";
            label.style.top = scale.y(rows - r - 0.5) + "px";
            overlay.appendChild(label);
          }
        });
      });
    }

    /* Axis names include "x-axis / y-axis"; skip the prefix when the label itself is already x or y. */
    function axisName(axis, label) {
      var text = label == null ? "" : String(label);
      if (text === axis || text === axis + "-axis") {
        return axis + "-axis";
      }
      return axis + "-axis: " + text;
    }

    /* Find positions for the two axis names.
       Once the axes are drawn at 0, the default positions (bottom-center / left-center) may land right on
       data or ticks, so try candidate positions one by one and pick the least obstructed one. */
    function placeAxisTitles(scale, axisX, axisY, widestTick, yTitleHalfWidth, xLabel, yLabel) {
      var area = scale.area;
      /* Occupied regions: tick text + data points. */
      var avoid = [];
      overlay.querySelectorAll(".chart-tick").forEach(function (node) {
        var left = parseFloat(node.style.left);
        var top = parseFloat(node.style.top);
        var w = node.offsetWidth;
        var h = node.offsetHeight;
        avoid.push({
          x0: left - w / 2, y0: top - h / 2,
          x1: left + w / 2, y1: top + h / 2,
        });
      });
      marks.forEach(function (mark) {
        if (mark.type !== "point" && mark.type !== "bar") {
          return;
        }
        var fraction = progress[mark.id] == null ? 1 : progress[mark.id];
        var count = Math.round((mark.points || []).length * fraction);
        for (var i = 0; i < count; i += 1) {
          var point = mark.points[i];
          var px = scale.x(point[0]);
          var py = scale.y(point[1]);
          avoid.push({ x0: px - 9, y0: py - 9, x1: px + 9, y1: py + 9 });
        }
      });
      /* Polygon vertices are real points on the plot too; axis names should stay clear of them. */
      marks.forEach(function (mark) {
        if (mark.type !== "polygon") {
          return;
        }
        var fraction = progress[mark.id] == null ? 1 : progress[mark.id];
        var count = Math.round((mark.points || []).length * fraction);
        for (var i = 0; i < count; i += 1) {
          var point = mark.points[i];
          avoid.push({
            x0: scale.x(point[0]) - 5,
            y0: scale.y(point[1]) - 5,
            x1: scale.x(point[0]) + 5,
            y1: scale.y(point[1]) + 5,
          });
        }
      });

      /* x-axis name: with the compact tick line-height (20px), the single-line title placed 34px
         below the axis clears the tick row vertically, so it normally stays centered.
         Wrapped titles are taller: put them below the tick row so they never sit on tick text. */
      var xW = xLabel.offsetWidth;
      var xH = xLabel.offsetHeight;
      var xWrapped = xH > X_LINE_HEIGHT + 1;
      var xCenter = (area.x0 + area.x1) / 2;
      var xCandidates;
      if (xWrapped) {
        /* Directly under the tick row; fall back to directly under the plot when the x-axis
           itself sits inside the plot (negative y domain). */
        xCandidates = [
          { x: xCenter, y: axisY + 13 + X_LINE_HEIGHT / 2 + 4 + xH / 2 },
          { x: xCenter, y: area.y1 + 27 + xH / 2 },
        ];
      } else {
        xCandidates = [
          { x: xCenter, y: axisY + 34 },
          { x: xCenter, y: area.y1 + 34 },
          { x: axisX, y: axisY + 34 },
        ];
      }
      /* Clamp every candidate inside the stage before scoring, so no pick can land outside
         the overlay (the old third candidate at axisX could spill past the left edge). */
      var xSpots = xCandidates.map(function (candidate) {
        return {
          x: Math.min(Math.max(candidate.x - xW / 2, 4), Math.max(4, width - 4 - xW)),
          y: Math.min(Math.max(candidate.y - xH / 2, 4), Math.max(4, height - 4 - xH)),
          width: xW,
          height: xH,
        };
      });
      var xPick = core.pickLabelSpot(
        xSpots, avoid, { min: 4, max: width - 4 }
      );
      var xChosen = xSpots[xPick];
      xLabel.style.left = (xChosen.x + xW / 2) + "px";
      xLabel.style.top = (xChosen.y + xH / 2) + "px";

      /* y-axis name: stacked vertically to the left of the y-axis, clear of the widest tick
         (y-axis ticks are now right-aligned, so the widest tick's left edge is axisX - 8 - widestTick).
         The left margin was widened for the tick width, so it normally fits here. */
      var yH = yLabel.offsetWidth;
      var yW = yTitleHalfWidth * 2;
      var yX = axisX - 8 - widestTick - 10 - yTitleHalfWidth;
      /* When the y-axis lies inside the plot area (x domain crosses 0), placing the title next to the axis
         would cover the data curve. In that case prefer the left margin instead, keeping ticks on the axis. */
      var outsideX = area.x0 - 8 - widestTick - 10 - yTitleHalfWidth;
      var yCandidates = axisX > area.x0 + 1
        ? [
            { x: outsideX, y: (area.y0 + area.y1) / 2 },
            { x: outsideX, y: area.y0 + yH / 2 },
            { x: yX, y: (area.y0 + area.y1) / 2 },
          ]
        : [
            { x: yX, y: (area.y0 + area.y1) / 2 },
            { x: yX, y: area.y0 + yH / 2 },
            { x: outsideX, y: (area.y0 + area.y1) / 2 },
          ];
      var ySpots = yCandidates.map(function (candidate) {
        return {
          x: candidate.x - yW / 2,
          y: candidate.y - yH / 2,
          width: yW,
          height: yH,
        };
      });
      var yPick = core.pickLabelSpot(
        ySpots, avoid, { min: 4, max: width - 4 }
      );
      /* Clamp the whole rotated title box inside the stage: very wide ticks (500000) or a long
         title on a narrow stage can push candidates past an edge. */
      var yLeft = Math.min(Math.max(ySpots[yPick].x, 4), Math.max(4, width - 4 - yW));
      var yTop = Math.min(Math.max(ySpots[yPick].y, 4), Math.max(4, height - 4 - yH));
      yLabel.style.left = (yLeft + yW / 2) + "px";
      yLabel.style.top = (yTop + yH / 2) + "px";
    }

    function drawAxes(scale) {
      var area = scale.area;
      var theme = themeColors();
      var xAxis = spec.axes.x;
      var yAxis = spec.axes.y;
      var xTicks = core.niceTicks(scale.xDomain[0], scale.xDomain[1], xAxis.ticks || 6);
      var yTicks = core.niceTicks(scale.yDomain[0], scale.yDomain[1], yAxis.ticks || 6);

      /* The coordinate system is anchored at 0: the two axis lines are drawn at x=0 and y=0 and cross at the origin.
         An axis whose domain excludes 0 (e.g., y starting at 5000) falls back to the plot area border;
         otherwise that axis would have nowhere to go.
         On a categorical axis (eating / apples / bananas …), 0 means "first category", not a numeric zero;
         drawing the vertical axis there would cut through the middle of the first bar, so categorical axes stay on the left border. */
      var isCategorical = !!(xAxis.marks && xAxis.marks.length);
      var isCategoricalY = !!(yAxis.marks && yAxis.marks.length);
      var hasZeroX = !isCategorical && xAxis.min <= 0 && xAxis.max >= 0;
      var hasZeroY = yAxis.min <= 0 && yAxis.max >= 0;
      var axisX = hasZeroX ? scale.x(0) : area.x0;
      var axisY = hasZeroY ? scale.y(0) : area.y1;

      var gridGeometry = new THREE.BufferGeometry();
      var gridPoints = [];
      /* hideNegative: when the negative half-axis is only blank space with no data, skip its ticks
         and remove the grid lines too — an unnumbered grid line suggests there is something there. */
      xTicks.forEach(function (tick) {
        if (xAxis.hideNegative && tick < 0) {
          return;
        }
        var px = scale.x(tick);
        gridPoints.push(new THREE.Vector3(px, area.y0, 0), new THREE.Vector3(px, area.y1, 0));
      });
      yTicks.forEach(function (tick) {
        if (yAxis.hideNegative && tick < 0) {
          return;
        }
        var py = scale.y(tick);
        gridPoints.push(new THREE.Vector3(area.x0, py, 0), new THREE.Vector3(area.x1, py, 0));
      });
      gridGeometry.setFromPoints(gridPoints);
      scene.add(new THREE.LineSegments(
        gridGeometry, new THREE.LineBasicMaterial({ color: theme.grid })
      ));

      /* Axis lines: the x-axis at y=0 and the y-axis at x=0, crossing at the origin.
         Axes are one shade darker than the grid so readers see the coordinate system before the curves. */
      var axisGeometry = new THREE.BufferGeometry().setFromPoints([
        new THREE.Vector3(area.x0, axisY, 0), new THREE.Vector3(area.x1, axisY, 0),
        new THREE.Vector3(axisX, area.y0, 0), new THREE.Vector3(axisX, area.y1, 0),
      ]);
      scene.add(new THREE.LineSegments(
        axisGeometry, new THREE.LineBasicMaterial({ color: theme.axis })
      ));

      /* Arrowheads at the axis ends: mark each axis's positive direction, a standard element of coordinate plots.
         Arrows sit just outside the plot area (a little beyond the axis end)
         so they do not crowd the tick numbers at the end. */
      var arrowSize = 6;
      var arrowGeometry = new THREE.BufferGeometry().setFromPoints([
        /* x-axis positive-direction arrow */
        new THREE.Vector3(area.x1 + arrowSize, axisY, 0),
        new THREE.Vector3(area.x1, axisY - arrowSize * 0.6, 0),
        new THREE.Vector3(area.x1 + arrowSize, axisY, 0),
        new THREE.Vector3(area.x1, axisY + arrowSize * 0.6, 0),
        /* y-axis positive-direction arrow */
        new THREE.Vector3(axisX, area.y0 - arrowSize, 0),
        new THREE.Vector3(axisX - arrowSize * 0.6, area.y0, 0),
        new THREE.Vector3(axisX, area.y0 - arrowSize, 0),
        new THREE.Vector3(axisX + arrowSize * 0.6, area.y0, 0),
      ]);
      scene.add(new THREE.LineSegments(
        arrowGeometry, new THREE.LineBasicMaterial({ color: theme.axis })
      ));

      /* Short tick marks on the axes: a small segment at each axis/grid intersection
         makes it obvious which axis a tick belongs to. */
      var tickGeometry = new THREE.BufferGeometry();
      var tickPoints = [];
      var tickHalf = 4;
      xTicks.forEach(function (tick) {
        if (xAxis.hideNegative && tick < 0) {
          return;
        }
        var px = scale.x(tick);
        tickPoints.push(
          new THREE.Vector3(px, axisY - tickHalf, 0), new THREE.Vector3(px, axisY + tickHalf, 0)
        );
      });
      yTicks.forEach(function (tick) {
        if (yAxis.hideNegative && tick < 0) {
          return;
        }
        var py = scale.y(tick);
        tickPoints.push(
          new THREE.Vector3(axisX - tickHalf, py, 0), new THREE.Vector3(axisX + tickHalf, py, 0)
        );
      });
      if (tickPoints.length) {
        tickGeometry.setFromPoints(tickPoints);
        scene.add(new THREE.LineSegments(
          tickGeometry, new THREE.LineBasicMaterial({ color: theme.axis })
        ));
      }

      overlay.innerHTML = "";
      if (spec.title) {
        overlay.appendChild(el("div", "chart-title", spec.title));
      }
      /* With categorical labels, skip numeric ticks: two sets of labels on one axis would overlap. */
      if (!(xAxis.marks && xAxis.marks.length)) {
        xTicks.forEach(function (tick) {
          /* Same as above: no negative ticks when the negative half-axis has no data. */
          if (xAxis.hideNegative && tick < 0) {
            return;
          }
          var label = el("span", "chart-tick", core.formatNumber(tick, 3));
          label.style.left = scale.x(tick) + "px";
          label.style.top = axisY + 13 + "px";
          overlay.appendChild(label);
        });
      }
      /* Categorical axis: text labels replace numeric ticks (e.g., "eating / apples / bananas"). */
      (xAxis.marks || []).forEach(function (item) {
        var label = el("span", "chart-tick chart-tick-category", item.text);
        label.style.left = scale.x(item.at) + "px";
        label.style.top = axisY + 13 + "px";
        overlay.appendChild(label);
      });
      var yTickLabels = [];
      if (!isCategoricalY) {
        yTicks.forEach(function (tick) {
          /* Some charts want positive ticks only: the negative half-axis has no data, and labeling it implies negative values. */
          if (yAxis.hideNegative && tick < 0) {
            return;
          }
          /* Right-align y-axis ticks against the axis: wide ticks (e.g., 800) would touch the axis if centered. */
          var label = el("span", "chart-tick chart-tick-y", core.formatNumber(tick, 3));
          label.style.left = axisX - 8 + "px";
          label.style.top = scale.y(tick) + "px";
          overlay.appendChild(label);
          yTickLabels.push(label);
        });
      }
      /* Categorical y-axis labels (e.g., rows of the attention matrix = query words). */
      (yAxis.marks || []).forEach(function (item) {
        var label = el(
          "span", "chart-tick chart-tick-category chart-tick-y", item.text
        );
        label.style.left = axisX - 8 + "px";
        label.style.top = scale.y(item.at) + "px";
        overlay.appendChild(label);
        yTickLabels.push(label);
      });

      /* Axis names include "x-axis / y-axis" so readers immediately know which axis the text belongs to. */
      var xLabel = el("span", "chart-axis-label", axisName("x", xAxis.label));
      overlay.appendChild(xLabel);

      /* The y-axis title is stacked vertically: attached to the left of the y-axis and rotated 90°, so it does not drift away when an equal-aspect plot narrows.
         Tick numbers may have six digits (500000), so the title must clear the widest one
         or the two overlap. */
      var yLabel = el(
        "span", "chart-axis-label chart-axis-label-y", axisName("y", yAxis.label)
      );
      overlay.appendChild(yLabel);
      var widestTick = 0;
      yTickLabels.forEach(function (node) {
        widestTick = Math.max(widestTick, node.offsetWidth);
      });
      /* After rotating 90°, the title's horizontal extent on screen equals its font height (about 19px). */
      var yTitleHalfWidth = yLabel.offsetHeight / 2;
      placeAxisTitles(scale, axisX, axisY, widestTick, yTitleHalfWidth, xLabel, yLabel);

      /* Coordinate zero: when both domains contain 0 the axes cross at the origin; just add a text label
         so readers do not mistake the crossing for an ordinary grid intersection.
         On a categorical axis, 0 means "first category" rather than numeric zero, so do not mark the origin. */
      /* For matrix-like charts such as heatmaps and mask strips, the axes are just row/column indices;
         origin (0,0) has no data meaning and would cover cells, so charts turn it off with hideOrigin. */
      if (!spec.hideOrigin
        && !isCategorical && !isCategoricalY
        && xAxis.min <= 0 && xAxis.max >= 0 && yAxis.min <= 0 && yAxis.max >= 0) {
        var zeroX = scale.x(0);
        var zeroY = scale.y(0);
        /* The text says "Origin (0,0)": a bare "0" looks the same as the tick 0, so they are indistinguishable. */
        var zeroLabel = el("span", "chart-zero-label", "Origin (0,0)");
        overlay.appendChild(zeroLabel);
        var zeroHalfW = zeroLabel.offsetWidth / 2;
        var zeroHalfH = zeroLabel.offsetHeight / 2;
        /* The origin often sits right next to the axis 0 ticks and data points, so the text must avoid them;
           otherwise "Origin (0,0)" collides with the tick "0" or a data point. */
        var avoid = [];
        overlay.querySelectorAll(".chart-tick").forEach(function (node) {
          var left = parseFloat(node.style.left);
          var top = parseFloat(node.style.top);
          var w = node.offsetWidth;
          var h = node.offsetHeight;
          avoid.push({
            x0: left - w / 2, y0: top - h / 2,
            x1: left + w / 2, y1: top + h / 2,
          });
        });
        /* Data points must be avoided too: the first data point often sits right near the origin. */
        marks.forEach(function (mark) {
          if (mark.type !== "point" && mark.type !== "bar") {
            return;
          }
          var fraction = progress[mark.id] == null ? 1 : progress[mark.id];
          var count = Math.round((mark.points || []).length * fraction);
          for (var i = 0; i < count; i += 1) {
            var point = mark.points[i];
            var px = scale.x(point[0]);
            var py = scale.y(point[1]);
            avoid.push({
              x0: px - 9, y0: py - 9, x1: px + 9, y1: py + 9,
            });
          }
        });
        /* Place the whole text inside one quadrant of the origin so it never sits on an axis:
           the axis lines pass through 0, so directly above/below/left/right would be crossed by a line.
           Candidates therefore give the text box's top-left corner, one per quadrant. */
        var boxW = zeroHalfW * 2;
        var boxH = zeroHalfH * 2;
        var gap = 8;
        var spots = [
          { x: zeroX + gap, y: zeroY - gap - boxH },
          { x: zeroX - gap - boxW, y: zeroY - gap - boxH },
          { x: zeroX + gap, y: zeroY + gap },
          { x: zeroX - gap - boxW, y: zeroY + gap },
        ];
        var pick = core.pickLabelSpot(
          spots,
          avoid,
          { min: 4, max: width - 4 }
        );
        zeroLabel.style.left = (spots[pick].x + zeroHalfW) + "px";
        zeroLabel.style.top = (spots[pick].y + zeroHalfH) + "px";
      }

      /* Legend: measured entries flow into rows across the stage width. The first row keeps the
         original top (area.y1 + 52); extra rows and a wrapped x-axis title are already reserved
         in plotArea() so the block ends above the bottom rail. */
      var flow = legendFlow(scale.area);
      var xWrapExtra = Math.max(0, xLabel.offsetHeight - X_LINE_HEIGHT);
      var legendTop = area.y1 + 52 + xWrapExtra;
      var rowTops = [];
      var legendCursor = legendTop;
      for (var legendRow = 0; legendRow < flow.rowCount; legendRow += 1) {
        rowTops[legendRow] = legendCursor;
        legendCursor += flow.rowHeights[legendRow] + LEGEND_ROW_GAP;
      }
      flow.entries.forEach(function (mark, index) {
        var placement = flow.placements[index];
        var entry = el("span", "chart-legend-item");
        var dot = el("span", "chart-legend-dot");
        dot.style.background = mark.color;
        entry.appendChild(dot);
        entry.appendChild(el("span", "chart-legend-label", mark.label || mark.id));
        entry.style.left = placement.left + "px";
        entry.style.top = rowTops[placement.row] + "px";
        overlay.appendChild(entry);
      });
    }

    function drawAnnotations(scale) {
      var activeTarget = targetState.get();
      var calloutItems = [];
      markerPoints = {};
      (spec.annotations || []).forEach(function (annotation) {
        if (!annotationOn[annotation.id]) {
          hideAnnotation(annotation.id);
          return;
        }
        var at = annotation.at || {};
        var mark = marksById[at.series];
        if (!mark || !mark.points) {
          return;
        }
        var point = null;
        if (typeof at.index === "number") {
          point = mark.points[at.index];
        } else if (typeof at.x === "number") {
          mark.points.forEach(function (candidate) {
            if (candidate[0] === at.x) {
              point = candidate;
            }
          });
        }
        if (!point) {
          return;
        }
        /* Annotation markers are hollow rings around data points:
           a solid dot would cover the vertex dot and readers could not tell which shape the corner belongs to;
           a hollow ring marks the location while preserving the vertex color underneath (= shape ownership).
           Rings use neutral dark gray: data series come in six colors (blue/red/orange/green/gray/light blue),
           and if the annotation ring reused one of them it would be mistaken for that series' point.
           warn uses red — red means "something is wrong here", not a series-specific color. */
        var outer = 7;
        var inner = 3.6;
        var geometry = new THREE.RingGeometry(inner, outer, 28);
        var material = new THREE.MeshBasicMaterial({
          color: annotation.tone === "warn" ? "#DC2626" : "#1A1F2E",
          /* Same as above: a single-sided disc gets back-face culled and the annotation dot vanishes entirely. */
          side: THREE.DoubleSide,
        });
        var marker = new THREE.Mesh(geometry, material);
        marker.position.set(scale.x(point[0]), scale.y(point[1]), 1);
        scene.add(marker);

        /* Every annotation dot is clickable; only the currently open one shows its tooltip. */
        markerPoints[annotation.id] = {
          x: scale.x(point[0]),
          y: scale.y(point[1]),
        };
        if (activeTarget && activeTarget.kind === "annotation" && activeTarget.id === annotation.id) {
          calloutItems.push({
            annotation: annotation,
            px: scale.x(point[0]),
            py: scale.y(point[1]),
          });
        }
      });
      /* Show only one tooltip at a time: collapse all other annotations. */
      (spec.annotations || []).forEach(function (annotation) {
        var active = activeTarget
          && activeTarget.kind === "annotation"
          && activeTarget.id === annotation.id;
        if (!active) {
          hideAnnotation(annotation.id);
        }
      });
      if (activeTarget && activeTarget.kind === "point") {
        var pointTarget = null;
        for (var pointIndex = 0; pointIndex < pointTargets.length; pointIndex += 1) {
          if (pointTargets[pointIndex].key === activeTarget.key) {
            pointTarget = pointTargets[pointIndex];
            break;
          }
        }
        if (pointTarget) {
          calloutItems.push({
            annotation: {
              id: activeTarget.id,
              label: activeTarget.label,
              tone: "default",
              isPoint: true,
            },
            px: pointTarget.x,
            py: pointTarget.y,
          });
        } else {
          hideAnnotation(activeTarget.id);
        }
      }
      placeCallouts(calloutItems);
      if (calloutItems.length) {
        if (hintNode) {
          hintNode.hidden = true;
        }
      } else if ((spec.annotations || []).length || pointTargets.length) {
        var hintText = pointTargets.length
          ? "Click a data point to view its tooltip"
          : "Click a hollow dot to view its annotation";
        if (!hintNode) {
          hintNode = el("div", "chart-hint", hintText);
          rail.appendChild(hintNode);
        }
        hintNode.textContent = hintText;
        hintNode.hidden = false;
      } else if (hintNode) {
        hintNode.hidden = true;
      }
    }

    function drawInset() {
      var linked = spec.linked;
      if (!linked || linked.type !== "inset") {
        return;
      }
      if (!insetNode) {
        insetNode = el("div", "chart-inset");
        /* The linked inset panel hangs outside the chart (on the figure), not inside the canvas container —
           the container has overflow:hidden, so it would be clipped if mounted inside. */
        (stage.parentElement || stage).appendChild(insetNode);
      }
      insetNode.innerHTML = "";
      insetNode.appendChild(el("strong", "chart-inset-title", linked.title || "Linked view"));
      var items = typeof linked.items === "function"
        ? linked.items(options.data)
        : (linked.items || []);
      items.forEach(function (item) {
        var row = el("div", "chart-inset-row");
        row.appendChild(el("span", "chart-inset-label", item.label));
        var track = el("span", "chart-inset-track");
        var fill = el("span", "chart-inset-fill");
        fill.style.width = Math.max(2, Math.min(100, item.value * 100)) + "%";
        if (item.tone === "ok") {
          fill.classList.add("is-ok");
        }
        track.appendChild(fill);
        row.appendChild(track);
        row.appendChild(el("span", "chart-inset-value",
          item.display != null ? item.display : core.formatNumber(item.value, 3)));
        insetNode.appendChild(row);
      });
      insetNode.hidden = false;
    }

    function hideInset() {
      if (insetNode) {
        insetNode.hidden = true;
      }
    }

    function render() {
      scene.background.set(themeColors().bg);
      var scale = scales();
      clearScene();
      vertexSpots = {};
      pointTargets = [];
      drawAxes(scale);
      marks.forEach(function (mark) {
        var fraction = progress[mark.id] == null ? 1 : progress[mark.id];
        var color = focusId && focusId !== mark.id ? "#B9BFC9" : mark.color;
        if (mark.type === "line") {
          addPolyline(mark.points.map(function (point) {
            return [scale.x(point[0]), scale.y(point[1])];
          }), color, fraction);
        } else if (mark.type === "bar") {
          addBar(mark.points, color, fraction, scale);
        } else if (mark.type === "point") {
          addPoints(mark, mark.points, color, fraction, scale, mark.size);
        } else if (mark.type === "band") {
          addBand(mark, color, scale);
        } else if (mark.type === "polygon") {
          addPolygon(mark.points, color, fraction, scale, mark.dashed);
        } else if (mark.type === "halfplane") {
          addHalfPlane(mark, color, scale);
        } else if (mark.type === "cells") {
          addCells(mark, color, fraction, scale);
        }
      });
      drawVertexDots();
      drawAnnotations(scale);
      renderer.render(scene, camera);
    }

    function resize() {
      /* Use the real stage width (not a 320px floor): a 360px viewport leaves ~307px of stage,
         and laying out at 320 shifted overlay coordinates 13px right of the visible canvas. */
      width = Math.max(240, stage.clientWidth);
      height = Math.max(240, stage.clientHeight);
      renderer.setSize(width, height);
      camera.left = 0;
      camera.right = width;
      camera.top = 0;
      camera.bottom = height;
      camera.updateProjectionMatrix();
    }

    function requestRender() {
      /* The 2D backend has no persistent loop: callers call render directly after external changes. */
    }

    /* Hit radius for annotation dots (CSS pixels). The dot itself has radius 6px; a little extra makes clicking easier. */
    var HIT_RADIUS = 16;

    function hitAnnotation(event) {
      var rect = canvas.getBoundingClientRect();
      if (!rect.width || !rect.height) {
        return null;
      }
      var px = (event.clientX - rect.left) * (width / rect.width);
      var py = (event.clientY - rect.top) * (height / rect.height);
      var best = null;
      var bestDist = HIT_RADIUS;
      Object.keys(markerPoints).forEach(function (id) {
        var point = markerPoints[id];
        var dx = px - point.x;
        var dy = py - point.y;
        var distance = Math.sqrt(dx * dx + dy * dy);
        if (distance <= bestDist) {
          bestDist = distance;
          best = id;
        }
      });
      return best ? { id: best, distance: bestDist } : null;
    }

    function hitPoint(event) {
      var rect = canvas.getBoundingClientRect();
      if (!rect.width || !rect.height) {
        return null;
      }
      var px = (event.clientX - rect.left) * (width / rect.width);
      var py = (event.clientY - rect.top) * (height / rect.height);
      return core.nearestTarget(pointTargets, px, py, HIT_RADIUS);
    }

    function hitTarget(event) {
      return core.resolveTarget(hitAnnotation(event), annotationsById, hitPoint(event), 8);
    }

    /* Click vs. drag threshold (CSS pixels). */
    var DRAG_THRESHOLD = 4;
    var pressStart = null;

    canvas.addEventListener("pointerdown", function (event) {
      pressStart = { x: event.clientX, y: event.clientY };
      canvas.setPointerCapture(event.pointerId);
    });

    canvas.addEventListener("pointerup", function (event) {
      if (!pressStart) {
        return;
      }
      var dx = event.clientX - pressStart.x;
      var dy = event.clientY - pressStart.y;
      pressStart = null;
      if (Math.sqrt(dx * dx + dy * dy) > DRAG_THRESHOLD) {
        return;
      }
      var target = hitTarget(event);
      if (target) {
        targetState.toggle(target);
        render();
      } else if (targetState.get()) {
        targetState.clear();
        render();
      }
    });

    canvas.addEventListener("pointercancel", function () {
      pressStart = null;
    });

    canvas.addEventListener("pointermove", function (event) {
      var target = hitTarget(event);
      canvas.style.cursor = target ? "pointer" : "default";
    });

    canvas.addEventListener("pointerleave", function () {
      if (!pressStart) {
        canvas.style.cursor = "default";
      }
    });

    function applyCommand(step, value) {
      if (step.do === "draw") {
        (step.series || []).forEach(function (id) {
          progress[id] = value;
        });
      } else if (step.do === "mark") {
        annotationOn[step.id] = value > 0;
      } else if (step.do === "callout" && spec.autoCallouts) {
        /* Charts that explicitly declare autoCallouts play their annotations in timeline order:
           only one tooltip at a time; click-toggle semantics match ordinary points. */
        var active = targetState.get();
        if (value > 0 && annotationsById[step.id]) {
          targetState.annotation(annotationsById[step.id]);
        } else if (
          active
          && active.kind === "annotation"
          && active.id === step.id
        ) {
          targetState.clear();
        }
      } else if (step.do === "focus") {
        focusId = (step.series || [])[0] || null;
      } else if (step.do === "inset") {
        if (value > 0) {
          drawInset();
        } else {
          hideInset();
        }
      }
    }

    resize();
    return {
      applyCommand: applyCommand,
      render: render,
      resize: resize,
      requestRender: requestRender,
      setTheme: render,
    };
  }

  window.LLMLabChart2D = { create: create };
})();
