/* 3D chart backend: perspective camera + hand-rolled orbit controls.
   All text lives in the HTML overlay and is repositioned by camera projection every frame, keeping it sharp and readable. */
(function () {
  "use strict";

  var Core = window.LLMLabChartCore;
  var BG = "#FAF8F5";
  var GRID = "#E2DED7";
  /* Axes use gray-blue: data series often use red/green/blue, so axes in those colors would collide with trajectories. */
  var AXIS_COLORS = { x: "#8A93A6", y: "#A8B0BF", z: "#C3CAD6" };

  /* 3D background, grid, and axes follow theme tokens too. */
  function themeColors() {
    var styles = getComputedStyle(document.documentElement);
    var axis = styles.getPropertyValue("--chart-axis").trim() || AXIS_COLORS.x;
    return {
      bg: styles.getPropertyValue("--chart-bg").trim() || BG,
      grid: styles.getPropertyValue("--chart-grid").trim() || GRID,
      axis: {
        x: axis,
        y: axis,
        z: axis,
      },
    };
  }
  /* Bottom annotation rail height: tooltips sit here, with leader lines connecting back to dots in 3D space. */
  var RAIL_HEIGHT = 92;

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
    /* Tooltips sit in the bottom "annotation rail" so they do not cover the 3D scene; thin leader lines connect them back to their dot. */
    var rail = el("div", "chart-rail");
    stage.appendChild(canvas);
    stage.appendChild(leaders);
    stage.appendChild(rail);
    stage.appendChild(overlay);
    var callouts = {};
    /* Horizontal tooltip positions: recorded once and kept fixed; while rotating, only leader lines follow the dots. */
    var slots = {};
    /* 3D coordinates of annotation anchors: reprojected every frame so leader lines stay attached to the dots. */
    var anchorPoints = {};
    /* Only annotations with no data point to attach to draw hollow rings; annotations attached to data points
       draw no ring, avoiding a second circle around the dot that looks like several dots stacked together. */
    var ringVisible = {};
    /* Annotations attached to data points: click the point label to see the annotation; points without labels use double-click. */
    var pointAnnotation = {};

    var renderer = new THREE.WebGLRenderer({ canvas: canvas, antialias: true });
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
    var scene = new THREE.Scene();
    scene.background = new THREE.Color(themeColors().bg);
    scene.add(new THREE.AmbientLight(0xffffff, 0.75));
    var key = new THREE.DirectionalLight(0xffffff, 0.55);
    key.position.set(3, 4, 2);
    scene.add(key);

    var camera = new THREE.PerspectiveCamera(42, 1, 0.1, 200);
    var target = new THREE.Vector3(0, 0, 0);
    /* The initial camera position only picks the viewing angle; distance is computed from the content by the framing algorithm (see fitCamera). */
    var home = { x: 2.3, y: 1.8, z: 2.7 };
    camera.position.set(home.x, home.y, home.z);
    camera.lookAt(target);
    /* Camera distance computed by the framing algorithm. Dot size is normalized against it:
       perspective makes nearer dots look larger and farther ones smaller,
       but dot size should not imply magnitude in a data chart, so dots are scaled proportionally to
       their "distance to the camera" to keep them roughly the same size on screen. */
    var HOME_DISTANCE = Math.sqrt(
      home.x * home.x + home.y * home.y + home.z * home.z
    );
    /* Framing reference distance: the shortest distance needed to fit the whole coordinate cube into the viewport.
       User wheel zoom multiplies this value rather than changing it directly. */
    var baseDistance = HOME_DISTANCE;
    /* User zoom factor (mouse wheel): 1 means the whole coordinate system just fits. */
    var userZoom = 1;

    var marks = prepared.marks || [];
    var marksById = {};
    var annotationsById = {};
    var progress = {};
    var annotationOn = {};
    /* Current tooltip target: either an annotation or a regular data point; only one is active at a time. */
    var targetState = core.createTargetState(hideAnnotation);
    var focusId = null;
    var insetNode = null;
    var hintNode = null;
    /* Clickable data points in this frame: world coordinates + tooltip text. */
    var pointTargets = [];
    var anchors = [];
    /* Axis-name labels for the three axes; rebuilt every frame and positioned in placeAxisLabels(). */
    var axisLabelItems = [];
    /* Origin label: repositioned every frame to follow the origin. */
    var zeroLabelItem = null;
    var hidden = options.initialHidden || [];

    marks.forEach(function (mark) {
      marksById[mark.id] = mark;
      progress[mark.id] = hidden.indexOf(mark.id) >= 0 ? 0 : 1;
    });

    (spec.annotations || []).forEach(function (annotation) {
      annotationsById[annotation.id] = annotation;
    });

    /* Wrapped title geometry: measured once per stage width so plotTop can reserve the real
       title height (a 360px viewport turns long titles into two or three lines). */
    var TITLE_TOP = 10;
    var TITLE_GAP = 10;
    var titleCache = { width: -1, height: 26 };
    function titleHeight() {
      if (!spec.title) {
        return 0;
      }
      var stageWidth = Math.max(120, stage.clientWidth);
      if (titleCache.width === stageWidth) {
        return titleCache.height;
      }
      var probe = el("div", "chart-title", spec.title);
      probe.style.visibility = "hidden";
      overlay.appendChild(probe);
      var height = probe.offsetHeight || 26;
      overlay.removeChild(probe);
      titleCache = { width: stageWidth, height: height };
      return height;
    }

    /* Normalize each of the three axes to [-1, 1] separately.
       On data such as loss surfaces the three axes differ in scale by tens of times (x spans 12, z spans 130);
       sharing one span would squash x and y into a line, while separate normalization keeps the shape correct and readable. */
    function scales() {
      function unit(name) {
        var axis = spec.axes[name];
        return core.scaleLinear([axis.min, axis.max], [-1, 1]);
      }
      return { x: unit("x"), y: unit("y"), z: unit("z") };
    }

    /* Chart coordinates -> world coordinates.

       Key point: the chart's z-axis (usually the "height/level" dimension) should be vertical on screen,
       while three.js's "up" is world y. So map chart z to world y and
       chart y to world z — only then is the floor grid really on the ground and do the three axes pass through the origin.
       The normalized coordinates (nx, ny, nz) all lie in [-1, 1]. */
    function toWorld(nx, ny, nz) {
      return new THREE.Vector3(nx, nz, ny);
    }

    function clearScene() {
      while (scene.children.length) {
        var child = scene.children.pop();
        if (child.geometry) {
          child.geometry.dispose();
        }
      }
      anchors = [];
    }

    /* The three axes pass through the origin (classic 3D coordinate axes); the floor grid lies on the chart's z=-1 layer. */
    function drawAxes(scale) {
      var theme = themeColors();
      var ends = {
        x: toWorld(1, 0, 0),
        y: toWorld(0, 1, 0),
        z: toWorld(0, 0, 1),
      };
      Object.keys(ends).forEach(function (name) {
        var geometry = new THREE.BufferGeometry().setFromPoints([
          ends[name].clone().multiplyScalar(-1),
          ends[name],
        ]);
        scene.add(new THREE.Line(
          geometry, new THREE.LineBasicMaterial({ color: theme.axis[name] })
        ));
      });

      var gridPoints = [];
      var steps = 8;
      for (var i = 0; i <= steps; i += 1) {
        var t = -1 + (2 * i) / steps;
        gridPoints.push(toWorld(t, -1, -1), toWorld(t, 1, -1));
        gridPoints.push(toWorld(-1, t, -1), toWorld(1, t, -1));
      }
      var gridGeometry = new THREE.BufferGeometry().setFromPoints(gridPoints);
      scene.add(new THREE.LineSegments(
        gridGeometry, new THREE.LineBasicMaterial({ color: theme.grid })
      ));

      /* Axis-name labels are created first; where they go is decided by placeAxisLabels() after avoiding point labels.
         Labels are HTML overlay elements, reprojected every frame as the camera rotates. */
      var origin = projectPoint(toWorld(0, 0, 0));
      axisLabelItems = [];
      ["x", "y", "z"].forEach(function (name) {
        var label = el(
          "span", "chart-axis-name", axisName(name, spec.axes[name].label)
        );
        overlay.appendChild(label);
        axisLabelItems.push({
          el: label,
          origin: origin,
          ends: [
            projectPoint(ends[name]),
            projectPoint(ends[name].clone().multiplyScalar(-1)),
          ],
        });
      });

      /* Coordinate zero: the intersection of the three axes is the origin; mark it with a small gray dot.
         In 3D all three axes pass through the origin, so a dot + text is enough — no crosshair needed. */
      var zeroDot = new THREE.Mesh(
        new THREE.SphereGeometry(0.028, 12, 10),
        new THREE.MeshBasicMaterial({ color: "#5A6172" })
      );
      scene.add(zeroDot);
      /* The 3D origin has three components; writing "(0,0)" would make it look two-dimensional. */
      var zeroLabel = el("span", "chart-zero-label", "Origin (0,0,0)");
      overlay.appendChild(zeroLabel);
      var zeroHalfW = zeroLabel.offsetWidth / 2;
      var zeroHalfH = zeroLabel.offsetHeight / 2;
      zeroLabel.style.left =
        Math.min(
          Math.max(origin.x + 12, zeroHalfW + 4),
          plotWidth() - zeroHalfW - 4
        ) + "px";
      zeroLabel.style.top =
        Math.min(
          Math.max(origin.y - 14, plotTop() + zeroHalfH + 2),
          plotBottom() - zeroHalfH - 4
        ) + "px";
      /* The origin label must be repositioned every frame: dots move in 3D and the label must not be covered by data points. */
      zeroLabelItem = { el: zeroLabel, origin: origin };
    }

    /* Title: an HTML overlay, not canvas text. */
    /* 3D charts have no axis tick legend, so multiple series cannot be told apart by color alone;
       draw a one-row legend in the bottom annotation rail, sharing the 2D chart's styles. */
    function drawLegend() {
      var entries = marks.filter(function (mark) {
        return !mark.hideLegend && mark.label;
      });
      if (!entries.length) {
        return;
      }
      var left = 12;
      var right = Math.max(left + 40, plotWidth() - 12);
      /* Build and measure the real items first so rows follow the actual rendered widths
         (long labels wrap inside the stage instead of running past its right edge). */
      var nodes = entries.map(function (mark) {
        var entry = el("span", "chart-legend-item");
        var dot = el("span", "chart-legend-dot");
        dot.style.background = mark.color;
        entry.appendChild(dot);
        entry.appendChild(el("span", "chart-legend-label", mark.label));
        entry.style.left = "0px";
        entry.style.top = "0px";
        entry.style.visibility = "hidden";
        overlay.appendChild(entry);
        return entry;
      });
      var widths = nodes.map(function (node) { return node.offsetWidth; });
      var heights = nodes.map(function (node) { return node.offsetHeight || 20; });
      var flow = core.layoutLegendRows(widths, {
        left: left, right: right, gap: 24,
      });
      var rowHeights = [];
      flow.placements.forEach(function (placement, index) {
        rowHeights[placement.row] = Math.max(
          rowHeights[placement.row] || 0, heights[index]
        );
      });
      /* Anchor the block 8px above the stage bottom and stack rows upward, so no row is clipped
         at the bottom and extra wrapped rows grow into the bottom rail band (below the plot). */
      var rowTops = [];
      var cursor = Math.max(0, stage.clientHeight - 8);
      for (var row = flow.rowCount - 1; row >= 0; row -= 1) {
        cursor -= rowHeights[row];
        rowTops[row] = cursor;
        cursor -= 4;
      }
      nodes.forEach(function (node, index) {
        var placement = flow.placements[index];
        node.style.left = placement.left + "px";
        node.style.top = rowTops[placement.row] + "px";
        node.style.visibility = "";
      });
    }

    function drawTitle() {
      if (!spec.title) {
        return;
      }
      overlay.appendChild(el("div", "chart-title", spec.title));
    }

    /* Whether a data point carries an annotation; such points use a "dotted underline on the label" as the entry point
       instead of adding a ring around the sphere. */
    function annotationAtPoint(markId, index, points) {
      var found = null;
      (spec.annotations || []).forEach(function (annotation) {
        var at = annotation.at || {};
        if (at.series !== markId) {
          return;
        }
        if (typeof at.index === "number" && at.index === index) {
          found = annotation;
        } else if (typeof at.x === "number" && points[index] && points[index][0] === at.x) {
          found = annotation;
        }
      });
      return found;
    }

    function addPoint3(mark, points, color, fraction, scale, size) {
      var count = Math.round(points.length * fraction);
      var interactive = core.pointMarkIsInteractive(mark);
      for (var i = 0; i < count; i += 1) {
        var point = points[i];
        var geometry = new THREE.SphereGeometry(size || 0.06, 24, 16);
        var material = new THREE.MeshBasicMaterial({ color: color });
        var mesh = new THREE.Mesh(geometry, material);
        mesh.position.copy(toWorld(scale.x(point[0]), scale.y(point[1]), scale.z(point[2])));
        /* Farther dots are scaled up more to cancel perspective shrink, so dot size stays consistent on screen. */
        mesh.scale.setScalar(camera.position.distanceTo(mesh.position) / HOME_DISTANCE);
        scene.add(mesh);
        if (interactive) {
          pointTargets.push({
            key: "point:" + mark.id + ":" + i,
            world: mesh.position.clone(),
            label: core.formatPointTooltip(mark, point, i, spec.axes, "3d"),
          });
        }
        if (point[3]) {
          var label = el("span", "chart-point-label is-3d", point[3]);
          overlay.appendChild(label);
          anchors.push({ el: label, pos: mesh.position.clone() });
          var annotation = annotationAtPoint(mark.id, i, points);
          if (annotation) {
            label.dataset.annotationId = annotation.id;
            label.classList.add("has-annotation");
            label.style.pointerEvents = "auto";
            label.style.cursor = "pointer";
            label.addEventListener("click", function (event) {
              event.stopPropagation();
              var target = annotationsById[this.dataset.annotationId];
              if (!target || !annotationOn[target.id]) {
                return;
              }
              targetState.toggle(core.annotationTarget(target));
              refreshCallouts();
            });
          }
        }
      }
    }

    function addPath3(points, color, fraction, scale) {
      if (points.length < 2) {
        return;
      }
      var geometry = new THREE.BufferGeometry().setFromPoints(
        points.map(function (point) {
          return toWorld(scale.x(point[0]), scale.y(point[1]), scale.z(point[2]));
        })
      );
      geometry.setDrawRange(0, Math.max(2, Math.round(points.length * fraction)));
      /* Trajectories must remain visible through the surface: disable depth testing and raise draw order,
         otherwise a dense surface wireframe would cover the optimization path. */
      var material = new THREE.LineBasicMaterial({ color: color });
      material.depthTest = false;
      var line = new THREE.Line(geometry, material);
      line.renderOrder = 10;
      scene.add(line);
    }

    function addSurface(surface, color, fraction, scale) {
      var xs = surface.xs;
      var ys = surface.ys;
      var vertices = [];
      var colors = [];
      var indices = [];
      var max = 0;
      surface.zs.forEach(function (row) {
        row.forEach(function (value) { max = Math.max(max, value); });
      });
      ys.forEach(function (y, j) {
        xs.forEach(function (x, i) {
          var vertex = toWorld(scale.x(x), scale.y(y), scale.z(surface.zs[j][i]));
          vertices.push(vertex.x, vertex.y, vertex.z);
          var t = max ? surface.zs[j][i] / max : 0;
          colors.push(0.35 + 0.25 * (1 - t), 0.55 - 0.3 * t, 0.95 - 0.5 * t);
        });
      });
      for (var j = 0; j < ys.length - 1; j += 1) {
        for (var i = 0; i < xs.length - 1; i += 1) {
          var a = j * xs.length + i;
          var b = a + 1;
          var c = a + xs.length;
          var d = c + 1;
          indices.push(a, c, b, b, c, d);
        }
      }
      var geometry = new THREE.BufferGeometry();
      geometry.setAttribute("position", new THREE.Float32BufferAttribute(vertices, 3));
      geometry.setAttribute("color", new THREE.Float32BufferAttribute(colors, 3));
      geometry.setIndex(indices);
      geometry.computeVertexNormals();
      var material = new THREE.MeshBasicMaterial({
        vertexColors: true, wireframe: true, transparent: true, opacity: 0.4,
      });
      var mesh = new THREE.Mesh(geometry, material);
      mesh.visible = fraction >= 1;
      scene.add(mesh);
    }

    function drawAnnotations(scale) {
      /* Annotation dot world coordinates are rebuilt every frame: hit testing and leader lines both use them. */
      anchorPoints = {};
      ringVisible = {};
      pointAnnotation = {};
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
        var pointIndex = -1;
        if (typeof at.index === "number") {
          point = mark.points[at.index];
          pointIndex = at.index;
        } else if (typeof at.x === "number") {
          mark.points.forEach(function (candidate, index) {
            if (candidate[0] === at.x) {
              point = candidate;
              pointIndex = index;
            }
          });
        }
        if (!point) {
          return;
        }
        var world = toWorld(scale.x(point[0]), scale.y(point[1]), scale.z(point[2]));
        anchorPoints[annotation.id] = world.clone();
        /* If an annotation is attached to a clickable data point, do not draw a ring: a ring and the sphere are concentric
           and look like several dots stacked together. The annotation is instead triggered by the dotted underline on the point label
           (see addPoint3); the data point itself only pops up the coordinate panel. */
        var pointKey = pointIndex >= 0 ? "point:" + at.series + ":" + pointIndex : null;
        var hasPoint = pointKey && pointTargets.some(function (target) {
          return target.key === pointKey;
        });
        if (hasPoint) {
          pointAnnotation[pointKey] = annotation;
          return;
        }
        var screen = projectPoint(world);
        if (screen.z <= 1) {
          var ring = el(
            "span",
            "chart-annotation-ring is-3d" + (annotation.tone === "warn" ? " is-warn" : "")
          );
          ring.style.left = screen.x + "px";
          ring.style.top = screen.y + "px";
          overlay.appendChild(ring);
          ringVisible[annotation.id] = true;
        }
      });
    }

    /* Framing: fit "axes + data points" into the viewport as a whole.

       Previously the camera distance was hard-coded to 3.98, so the near bottom corner of the cube fell outside the viewport
       (ndc.y reached -1.25): dots were half-clipped by the WebGL viewport,
       while HTML-layer annotation rings are not clipped by the viewport, so rings and dots misaligned and dots were cut off.

       Now distance is computed from actual content: the camera backs off along the view direction until everything "just fits".
       Under perspective projection, a point leaves the frame when
           depth >= |lateral component| / tan(half field of view)
       and depth grows linearly with distance, so simply take the maximum required over all points;
       no binary search needed. Any data and any canvas aspect ratio stays in frame,
       and the view is not left with large empty areas due to a fixed distance. */
    function fitCamera() {
      var halfV = THREE.MathUtils.degToRad(camera.fov) / 2;
      /* Horizontal field of view is determined by the aspect ratio: on a narrow canvas, the horizontal direction is the limiting one. */
      var halfH = Math.atan(Math.tan(halfV) * (camera.aspect || 1));
      var dir = camera.position.clone().sub(target).normalize();
      var basis = cameraBasis(dir);
      var points = framingPoints();
      /* Keep the view target at the origin: the reader's mental "origin" is the screen center,
         and drag-rotation should also orbit the origin for the right feel. */
      var distance = requiredDistance(points, basis, target, halfV, halfH);
      /* Leave a 4% margin: axis labels, the origin label, and point labels also need room. */
      baseDistance = distance * 1.04;
      camera.position.copy(target).add(dir.multiplyScalar(baseDistance));
      camera.lookAt(target);
    }

    /* The camera's three basis vectors: view direction, right vector, up vector.
       They depend only on orientation, not distance, so the framing math can reuse them. */
    function cameraBasis(dir) {
      var z = dir.clone().normalize();
      var up = new THREE.Vector3(0, 1, 0);
      var x = new THREE.Vector3().crossVectors(up, z);
      if (x.lengthSq() < 1e-8) {
        x = new THREE.Vector3(1, 0, 0);
      }
      x.normalize();
      var y = new THREE.Vector3().crossVectors(z, x);
      return { x: x, y: y, z: z };
    }

    /* Points that must stay in frame: all data points and trajectory points.
       Do not filter by animation progress: the animation draws points in stages, so framing must be computed for the final state,
       otherwise the view would zoom in and out during the animation.
       The axes and floor grid extend to the cube boundary and are only background, so they do not participate in framing —
       otherwise the huge empty grid would shrink the view.
       When there are no point marks (surface-only charts), fall back to the cube's 8 corners to at least keep the coordinate system complete. */
    function framingPoints() {
      var points = [];
      var scale = scales();
      marks.forEach(function (mark) {
        if (mark.type === "surface") {
          /* A surface has no point series; use the bounding-box corners of its grid for framing. */
          var xs = mark.xs || [];
          var ys = mark.ys || [];
          if (!xs.length || !ys.length) {
            return;
          }
          var zMin = Infinity;
          var zMax = -Infinity;
          mark.zs.forEach(function (row) {
            row.forEach(function (value) {
              zMin = Math.min(zMin, value);
              zMax = Math.max(zMax, value);
            });
          });
          [xs[0], xs[xs.length - 1]].forEach(function (x) {
            [ys[0], ys[ys.length - 1]].forEach(function (y) {
              [zMin, zMax].forEach(function (z) {
                points.push(
                  toWorld(scale.x(x), scale.y(y), scale.z(z))
                );
              });
            });
          });
          return;
        }
        if ((mark.type !== "point3" && mark.type !== "path3" && mark.type !== "line3")
          || !mark.points) {
          return;
        }
        for (var i = 0; i < mark.points.length; i += 1) {
          var point = mark.points[i];
          points.push(
            toWorld(scale.x(point[0]), scale.y(point[1]), scale.z(point[2]))
          );
        }
      });
      if (!points.length) {
        [-1, 1].forEach(function (a) {
          [-1, 1].forEach(function (b) {
            [-1, 1].forEach(function (c) {
              points.push(toWorld(a, b, c));
            });
          });
        });
      }
      return points;
    }

    /* Minimum distance needed to fit all points. */
    function requiredDistance(points, basis, look, halfV, halfH) {
      var tanV = Math.tan(halfV);
      var tanH = Math.tan(halfH);
      var need = 0.5;
      points.forEach(function (point) {
        var v = point.clone().sub(look);
        var along = v.dot(basis.z);
        var lateral = Math.abs(v.dot(basis.x));
        var vertical = Math.abs(v.dot(basis.y));
        /* depth = distance − along; need depth ≥ lateral component / tan(half field of view). */
        need = Math.max(need, along + lateral / tanH, along + vertical / tanV);
      });
      return need;
    }

    /* How far the content is off-center: how much the view target must be translated to center it.
       Under perspective, translating the camera shifts content on screen by roughly the same amount in reverse. */
    function centerFraming(points, basis, look, distance, halfV, halfH) {
      var tanV = Math.tan(halfV);
      var tanH = Math.tan(halfH);
      var minX = Infinity;
      var maxX = -Infinity;
      var minY = Infinity;
      var maxY = -Infinity;
      points.forEach(function (point) {
        var v = point.clone().sub(look);
        var depth = distance - v.dot(basis.z);
        if (depth <= 0.01) {
          return;
        }
        var nx = v.dot(basis.x) / (depth * tanH);
        var ny = v.dot(basis.y) / (depth * tanV);
        minX = Math.min(minX, nx);
        maxX = Math.max(maxX, nx);
        minY = Math.min(minY, ny);
        maxY = Math.max(maxY, ny);
      });
      if (!isFinite(minX)) {
        return new THREE.Vector3();
      }
      var cx = (minX + maxX) / 2;
      var cy = (minY + maxY) / 2;
      return basis.x.multiplyScalar(cx * distance * tanH)
        .add(basis.y.multiplyScalar(cy * distance * tanV));
    }

    /* Projected center of the cube's 8 corners on screen (NDC). */
    function projectedCenter() {
      var corners = [];
      [-1, 1].forEach(function (sx) {
        [-1, 1].forEach(function (sy) {
          [-1, 1].forEach(function (sz) {
            corners.push(toWorld(sx, sy, sz));
          });
        });
      });
      var minX = Infinity;
      var maxX = -Infinity;
      var minY = Infinity;
      var maxY = -Infinity;
      corners.forEach(function (corner) {
        var projected = corner.clone().project(camera);
        minX = Math.min(minX, projected.x);
        maxX = Math.max(maxX, projected.x);
        minY = Math.min(minY, projected.y);
        maxY = Math.max(maxY, projected.y);
      });
      return new THREE.Vector2((minX + maxX) / 2, (minY + maxY) / 2);
    }

    /* Required line-of-sight translation: move the projected center back to the NDC origin.
       Approximation: divide the offset by the projection scale, then convert back to world units. */
    function worldShiftFor(center) {
      var scale = Math.tan(THREE.MathUtils.degToRad(camera.fov) / 2);
      var worldPerNdcY = baseDistance * scale;
      var worldPerNdcX = worldPerNdcY * (camera.aspect || 1);
      var right = new THREE.Vector3(1, 0, 0).applyQuaternion(camera.quaternion);
      var up = new THREE.Vector3(0, 1, 0).applyQuaternion(camera.quaternion);
      return right.multiplyScalar(-center.x * worldPerNdcX)
        .add(up.multiplyScalar(-center.y * worldPerNdcY));
    }

    /* Camera distance = framing reference distance × user zoom factor.
       The reference distance varies with viewport aspect ratio, while the user's zoom intent should be preserved. */
    function applyCamera() {
      var dir = camera.position.clone().sub(target).normalize();
      camera.position.copy(target).add(dir.multiplyScalar(baseDistance * userZoom));
      camera.lookAt(target);
      /* Normalize dot size against the reference distance: distances vary but on-screen size stays consistent. */
      HOME_DISTANCE = baseDistance;
    }

    /* The scene renders in the upper part of the canvas; projection math uses the plot width (full width). */
    function plotWidth() {
      return Math.max(120, stage.clientWidth);
    }

    /* Title and axis names occupy the top edge of the canvas: the 3D scene starts below them so dots do not cover the text. */
    function plotTop() {
      if (!spec.title) {
        return 26;
      }
      /* Single-line titles keep the original 56px top; wrapped titles push the scene down. */
      return Math.max(56, TITLE_TOP + titleHeight() + TITLE_GAP);
    }

    /* The scene renders in the upper part of the canvas (below axis names, above the tooltip rail). */
    function plotHeight() {
      return Math.max(120, stage.clientHeight - railHeight() - plotTop());
    }

    function plotBottom() {
      return plotTop() + plotHeight();
    }

    /* Axis names include "x-axis / y-axis / z-axis"; skip the prefix when the label itself is already x, y, or z. */
    function axisName(axis, label) {
      var text = label == null ? "" : String(label);
      if (text === axis || text === axis + "-axis") {
        return axis + "-axis";
      }
      return axis + "-axis: " + text;
    }

    /* World coordinates -> canvas pixels (same mapping as placeLabels / placeCallouts). */
    function projectPoint(point) {
      var projected = point.clone().project(camera);
      return {
        x: (projected.x * 0.5 + 0.5) * plotWidth(),
        y: plotTop() + (-projected.y * 0.5 + 0.5) * plotHeight(),
        z: projected.z,
      };
    }

    /* Bottom tooltip rail: reserve space only when the chart actually has annotations. */
    function railHeight() {
      var list = spec.annotations || [];
      return list.length ? RAIL_HEIGHT : 0;
    }

    function calloutBubble(annotation) {
      var bubble = callouts[annotation.id];
      if (!bubble) {
        bubble = el("span", "chart-callout", annotation.label);
        if (annotation.tone === "warn") {
          bubble.classList.add("is-warn");
        }
        if (annotation.isPoint) {
          bubble.classList.add("is-point");
        }
        rail.appendChild(bubble);
        callouts[annotation.id] = bubble;
      }
      bubble.style.display = "";
      return bubble;
    }

    function pushCallout(entries, annotation, px, py) {
      var bubble = calloutBubble(annotation);
      entries.push({
        key: annotation.id,
        annotation: annotation,
        bubble: bubble,
        px: px,
        py: py,
        width: bubble.offsetWidth || 180,
        height: bubble.offsetHeight || 36,
        /* Bubble horizontal position is fixed: while rotating, only the leader line moves with the dot; the bubble does not slide. */
        desired: slots[annotation.id] != null ? slots[annotation.id] : px,
      });
    }

    function updateHint(hasCallout) {
      if (hasCallout) {
        if (hintNode) {
          hintNode.hidden = true;
        }
        return;
      }
      if (!(spec.annotations || []).length && !pointTargets.length) {
        if (hintNode) {
          hintNode.hidden = true;
        }
        return;
      }
      var hintText = pointTargets.length
        ? "Click a data point to view its tooltip"
        : "Click a hollow dot to view its annotation";
      if (!hintNode) {
        hintNode = el("div", "chart-hint", hintText);
        rail.appendChild(hintNode);
      }
      hintNode.textContent = hintText;
      hintNode.hidden = false;
    }

    /* Tooltips sit in the rail below the canvas and connect back to dots in 3D space with thin leader lines.
       Projected positions change every frame, so leader lines are redrawn each frame. */
    function placeCallouts() {
      var activeTarget = targetState.get();
      var entries = [];
      (spec.annotations || []).forEach(function (annotation) {
        var active = activeTarget
          && activeTarget.kind === "annotation"
          && activeTarget.id === annotation.id;
        if (!active) {
          hideAnnotation(annotation.id);
          return;
        }
        var world = anchorPoints[annotation.id];
        if (!world) {
          hideAnnotation(annotation.id);
          return;
        }
        var screen = projectPoint(world);
        if (screen.z > 1) {
          hideAnnotation(annotation.id);
          return;
        }
        pushCallout(entries, annotation, screen.x, screen.y);
      });
      if (activeTarget && activeTarget.kind === "point") {
        var target = null;
        for (var i = 0; i < pointTargets.length; i += 1) {
          if (pointTargets[i].key === activeTarget.key) {
            target = pointTargets[i];
            break;
          }
        }
        if (target) {
          var projected = target.world.clone().project(camera);
          if (projected.z <= 1) {
            pushCallout(
              entries,
              { id: activeTarget.id, label: activeTarget.label, tone: "default", isPoint: true },
              (projected.x * 0.5 + 0.5) * plotWidth(),
              plotTop() + (-projected.y * 0.5 + 0.5) * plotHeight()
            );
          } else {
            hideAnnotation(activeTarget.id);
          }
        } else {
          hideAnnotation(activeTarget.id);
        }
      }
      var placed = core.layoutCallouts(
        entries, { min: 10, max: stage.clientWidth - 10 }, 12, "x"
      );
      placed.forEach(function (entry) {
        if (slots[entry.annotation.id] == null) {
          slots[entry.annotation.id] = entry.left;
        }
        entry.bubble.style.left = slots[entry.annotation.id] + "px";
        entry.bubble.style.top = "12px";
        var line = leaderOf(entry.annotation);
        /* The leader line starts at the bubble's top edge, exits the rail, and points at the projected dot position */
        line.setAttribute("points", [
          entry.left + entry.width / 2 + "," + (plotBottom() + 12),
          entry.left + entry.width / 2 + "," + (plotBottom() - 6),
          entry.px + "," + entry.py,
        ].join(" "));
        line.style.display = "";
      });
      updateHint(entries.length > 0);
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
      /* Clear the horizontal slot once hidden: the next time it opens, the bubble is laid out directly below the dot again. */
      if (slots[id] != null) {
        delete slots[id];
      }
    }

    /* Reproject annotations every frame: while the 3D view rotates, tooltips and leader lines stay attached to the dots. */
    function refreshCallouts() {
      placeCallouts();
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

    /* Point labels: collect all projected positions first, then pick a spot for each that covers neither dots nor already-placed labels.
       In 3D, different points can nearly coincide (for example, the rabbit and bird in the vector similarity chart),
       so labels inevitably sit farther away; a thin leader line then connects the dot back to the label box
       so readers can tell at a glance which point the text belongs to. */
    function placeLabels(scale) {
      var w = plotWidth();
      var h = plotHeight();
      var top = plotTop();

      var items = [];
      anchors.forEach(function (anchor) {
        var screen = projectPoint(anchor.pos);
        if (screen.z > 1) {
          anchor.el.style.display = "none";
          return;
        }
        anchor.el.style.display = "";
        items.push({
          anchor: anchor,
          x: screen.x,
          y: screen.y,
          w: anchor.el.offsetWidth || 60,
          h: anchor.el.offsetHeight || 14,
        });
      });

      /* Screen bounding boxes of data dots: no label may cover any dot. */
      var avoid = items.map(function (item) {
        return { x0: item.x - 9, y0: item.y - 9, x1: item.x + 9, y1: item.y + 9 };
      });

      items.forEach(function (item) {
        var candidates = [];
        /* When points sit very close together (e.g., rabbit and bird), labels placed too near each other become confusing;
           in that case start from a larger gap tier and pull the text back to the dot with a leader line. */
        var crowded = items.some(function (other) {
          if (other === item) {
            return false;
          }
          var dx = other.x - item.x;
          var dy = other.y - item.y;
          return Math.sqrt(dx * dx + dy * dy) < 14;
        });
        (crowded ? [24, 38, 54] : [10, 24, 38]).forEach(function (gap) {
          var right = item.x + gap;
          var left = item.x - gap - item.w;
          var up = item.y - gap - item.h;
          var down = item.y + gap;
          [
            { x: right, y: item.y - item.h / 2 },
            { x: left, y: item.y - item.h / 2 },
            { x: item.x - item.w / 2, y: up },
            { x: item.x - item.w / 2, y: down },
            { x: right, y: up },
            { x: right, y: down },
            { x: left, y: up },
            { x: left, y: down },
          ].forEach(function (spot) {
            candidates.push({
              x: Math.min(Math.max(spot.x, 4), w - item.w - 4),
              y: Math.min(Math.max(spot.y, top + 2), top + h - item.h - 4),
              width: item.w,
              height: item.h,
            });
          });
        });
        var pick = core.pickLabelSpot(candidates, avoid, { min: 4, max: w - 4 });
        var box = candidates[pick];
        item.box = box;
        item.anchor.el.style.left = box.x + "px";
        item.anchor.el.style.top = (box.y + item.h / 2) + "px";
        avoid.push({
          x0: box.x, y0: box.y, x1: box.x + box.width, y1: box.y + box.height,
        });
      });

      refreshPointLeaders(items);
      /* Axis-name labels are placed after point labels so they can avoid the placed point labels and data dots. */
      placeAxisLabels(scale);
      /* Annotation leader lines are redrawn every frame too: they always point at the dots while rotating. */
      refreshCallouts();
    }

    /* Point-label leader lines: draw only lines for point labels, never touching annotation tooltip leader lines.
       When a label is within 6px of its dot, do not draw one, to avoid a clutter of short lines beside the dot. */
    function refreshPointLeaders(items) {
      Array.prototype.slice.call(
        leaders.querySelectorAll(".chart-point-leader")
      ).forEach(function (line) {
        line.parentNode.removeChild(line);
      });
      items.forEach(function (item) {
        var box = item.box;
        var lx = Math.min(Math.max(item.x, box.x), box.x + box.width);
        var ly = Math.min(Math.max(item.y, box.y), box.y + box.height);
        var dx = lx - item.x;
        var dy = ly - item.y;
        if (Math.sqrt(dx * dx + dy * dy) < 6) {
          return;
        }
        var line = document.createElementNS("http://www.w3.org/2000/svg", "line");
        line.setAttribute("class", "chart-point-leader");
        line.setAttribute("x1", item.x);
        line.setAttribute("y1", item.y);
        line.setAttribute("x2", lx);
        line.setAttribute("y2", ly);
        leaders.appendChild(line);
      });
    }

    function labelBoxAt(el, cx, cy) {
      var halfW = el.offsetWidth / 2;
      var halfH = el.offsetHeight / 2;
      return { x0: cx - halfW, x1: cx + halfW, y0: cy - halfH, y1: cy + halfH };
    }

    function overlapArea(a, b) {
      var ox = Math.min(a.x1, b.x1) - Math.max(a.x0, b.x0);
      var oy = Math.min(a.y1, b.y1) - Math.max(a.y0, b.y0);
      return ox > 0 && oy > 0 ? ox * oy : 0;
    }

    /* Collect screen bounding boxes of visible data dots in the current frame: axis-name labels must not cover them. */
    function collectDotBoxes(scale) {
      var boxes = [];
      marks.forEach(function (mark) {
        if (mark.type !== "point3" || !mark.points) {
          return;
        }
        var fraction = progress[mark.id] == null ? 1 : progress[mark.id];
        var count = Math.round(mark.points.length * fraction);
        for (var i = 0; i < count; i += 1) {
          var point = mark.points[i];
          var screen = projectPoint(
            toWorld(scale.x(point[0]), scale.y(point[1]), scale.z(point[2]))
          );
          if (screen.z > 1) {
            continue;
          }
          var radius = 14;
          boxes.push({
            x0: screen.x - radius,
            x1: screen.x + radius,
            y0: screen.y - radius,
            y1: screen.y + radius,
          });
        }
      });
      return boxes;
    }

    /* Place axis-name labels outside one end of the axis; if that would cover point labels or data dots,
       try the other end, offset vertically, and increase the outward offset in turn, picking the position with the least overlap area. */
    function placeAxisLabels(scale) {
      var pointBoxes = [];
      anchors.forEach(function (anchor) {
        if (anchor.el.style.display === "none") {
          return;
        }
        var left = parseFloat(anchor.el.style.left) || 0;
        var top = parseFloat(anchor.el.style.top) || 0;
        pointBoxes.push({
          x0: left,
          x1: left + anchor.el.offsetWidth,
          y0: top - anchor.el.offsetHeight / 2,
          y1: top + anchor.el.offsetHeight / 2,
        });
      });
      var dotBoxes = collectDotBoxes(scale);
      var placedBoxes = [];
      axisLabelItems.forEach(function (item) {
        var w = item.el.offsetWidth;
        var h = item.el.offsetHeight;
        var candidates = [];
        item.ends.forEach(function (end, endIndex) {
          if (end.z > 1) {
            return;
          }
          var dx = end.x - item.origin.x;
          var dy = end.y - item.origin.y;
          var distance = Math.sqrt(dx * dx + dy * dy);
          var ox = distance > 1 ? dx / distance : 0;
          var oy = distance > 1 ? dy / distance : -1;
          var px = -oy;
          var py = ox;
          [0, 1, -1].forEach(function (side) {
            [22, 40, 58].forEach(function (offset) {
              var cx = end.x + ox * offset;
              var cy = end.y + oy * offset;
              if (side) {
                cx += px * (w / 2 + 10) * side;
                cy += py * (w / 2 + 10) * side;
              }
              cx = Math.min(Math.max(cx, w / 2 + 4), plotWidth() - w / 2 - 4);
              cy = Math.min(
                Math.max(cy, plotTop() + h / 2 + 2),
                plotBottom() - h / 2 - 4
              );
              var box = labelBoxAt(item.el, cx, cy);
              var score = 0;
              pointBoxes.concat(placedBoxes, dotBoxes).forEach(function (other) {
                score += overlapArea(box, other);
              });
              /* Non-overlap is not enough: sitting too close also reads as one continuous phrase.
                 Leave an 8px gap, otherwise labels can mash together like "expert 0x-axis: …". */
              pointBoxes.concat(placedBoxes).forEach(function (other) {
                var gapX = Math.max(other.x0 - box.x1, box.x0 - other.x1);
                var gapY = Math.max(other.y0 - box.y1, box.y0 - other.y1);
                var horizontal = gapX < 0;
                var vertical = gapY < 0;
                if (horizontal && vertical) {
                  return;
                }
                if (horizontal && gapY < 8) {
                  score += (8 - gapY) * 40;
                }
                if (vertical && gapX < 8) {
                  score += (8 - gapX) * 40;
                }
              });
              candidates.push({
                score: score,
                priority: endIndex * 1000 + (side ? 200 : 0) + offset,
                cx: cx,
                cy: cy,
              });
            });
          });
        });
        candidates.sort(function (a, b) {
          return a.score - b.score || a.priority - b.priority;
        });
        var best = candidates[0];
        if (!best) {
          item.el.style.display = "none";
          return;
        }
        item.el.style.left = best.cx + "px";
        item.el.style.top = best.cy + "px";
        placedBoxes.push(labelBoxAt(item.el, best.cx, best.cy));
      });
      /* The origin label is placed after axis names so it avoids them and readers do not confuse the two. */
      if (zeroLabelItem) {
        var zeroEl = zeroLabelItem.el;
        var zeroW = zeroEl.offsetWidth;
        var zeroH = zeroEl.offsetHeight;
        var zeroOrigin = projectPoint(toWorld(0, 0, 0));
        var zeroCandidates = [];
        [
          { dx: 14, dy: -16 }, { dx: -14, dy: -16 },
          { dx: 14, dy: 16 }, { dx: -14, dy: 16 },
          { dx: 0, dy: -22 }, { dx: 0, dy: 22 },
        ].forEach(function (offset) {
          var cx = Math.min(
            Math.max(zeroOrigin.x + offset.dx, zeroW / 2 + 4),
            plotWidth() - zeroW / 2 - 4
          );
          var cy = Math.min(
            Math.max(zeroOrigin.y + offset.dy, plotTop() + zeroH / 2 + 2),
            plotBottom() - zeroH / 2 - 4
          );
          zeroCandidates.push({
            x: cx - zeroW / 2,
            y: cy - zeroH / 2,
            width: zeroW,
            height: zeroH,
          });
        });
        var zeroPick = core.pickLabelSpot(
          zeroCandidates,
          pointBoxes.concat(placedBoxes, dotBoxes),
          { min: 4, max: plotWidth() - 4 }
        );
        zeroEl.style.left = (zeroCandidates[zeroPick].x + zeroW / 2) + "px";
        zeroEl.style.top = (zeroCandidates[zeroPick].y + zeroH / 2) + "px";
      }
    }

    function render() {
      scene.background.set(themeColors().bg);
      var scale = scales();
      /* placeLabels / placeCallouts use project() for screen coordinates;
         project() depends on camera.matrixWorldInverse, which is only updated inside renderer.render().
         Without updating it manually first, the first frame's projection uses stale matrices (and tooltip slots go wrong too). */
      camera.updateMatrixWorld();
      clearScene();
      /* Rebuild the overlay every frame: labels are appended on each render and would pile up if not cleared. */
      overlay.innerHTML = "";
      anchors = [];
      pointTargets = [];
      drawAxes(scale);
      drawTitle();
      marks.forEach(function (mark) {
        var fraction = progress[mark.id] == null ? 1 : progress[mark.id];
        var color = focusId && focusId !== mark.id ? "#B9BFC9" : mark.color;
        if (mark.type === "point3") {
          addPoint3(mark, mark.points, color, fraction, scale, mark.size);
        } else if (mark.type === "path3" || mark.type === "line3") {
          addPath3(mark.points, color, fraction, scale);
        } else if (mark.type === "surface") {
          addSurface(mark, color, fraction, scale);
        }
      });
      drawAnnotations(scale);
      placeLabels(scale);
      drawLegend();
      renderer.render(scene, camera);
    }

    function resize() {
      /* Use the real stage width: a 360px viewport leaves ~307px, and a 320px floor made the
         canvas viewport and the overlay's plotWidth() disagree. */
      var w = Math.max(240, stage.clientWidth);
      var h = Math.max(240, stage.clientHeight);
      renderer.setSize(w, h);
      /* The 3D scene draws in the band "below axis names, above the tooltip rail".
         WebGL's y-axis points up; the viewport starts at the rail height from the bottom and the height excludes the top title area. */
      var rail = railHeight();
      var plotH = Math.max(120, h - rail - plotTop());
      renderer.setViewport(0, rail, w, plotH);
      camera.aspect = w / plotH;
      camera.updateProjectionMatrix();
      /* When the viewport aspect ratio changes, framing distance must be recomputed, or a narrow canvas would push content out of frame again. */
      fitCamera();
    }

    function requestRender() {
      /* No persistent loop: event handlers call render directly on interaction. */
    }

    function applyCommand(step, value) {
      if (step.do === "draw") {
        (step.series || []).forEach(function (id) {
          progress[id] = value;
        });
      } else if (step.do === "mark") {
        annotationOn[step.id] = value > 0;
      } else if (step.do === "focus") {
        focusId = (step.series || [])[0] || null;
      } else if (step.do === "inset") {
        if (value > 0) {
          drawInset();
        } else if (insetNode) {
          insetNode.hidden = true;
        }
      }
    }

    /* Lightweight orbit controls: drag to rotate, wheel to zoom, redraw only on interaction. */
    var dragging = false;
    var lastX = 0;
    var lastY = 0;
    canvas.style.cursor = "grab";

    /* Hit radius for annotation dots (CSS pixels). */
    var HIT_RADIUS = 18;

    function hitAnnotation(event) {
      var rect = canvas.getBoundingClientRect();
      if (!rect.width || !rect.height) {
        return null;
      }
      var px = (event.clientX - rect.left) * (plotWidth() / rect.width);
      var py = (event.clientY - rect.top) * (stage.clientHeight / rect.height);
      var best = null;
      var bestDist = HIT_RADIUS;
      Object.keys(anchorPoints).forEach(function (id) {
        /* Annotations attached to data points have no ring and do not take part in ring hit testing;
           those annotations are entered through the point label. */
        if (!ringVisible[id]) {
          return;
        }
        var projected = anchorPoints[id].clone().project(camera);
        if (projected.z > 1) {
          return;
        }
        var x = (projected.x * 0.5 + 0.5) * plotWidth();
        var y = plotTop() + (-projected.y * 0.5 + 0.5) * plotHeight();
        var dx = px - x;
        var dy = py - y;
        var distance = Math.sqrt(dx * dx + dy * dy);
        if (distance <= bestDist) {
          bestDist = distance;
          best = id;
        }
      });
      return best ? { id: best, distance: bestDist } : null;
    }

    /* Hit radius for data points; the annotation ring itself is larger and still uses HIT_RADIUS. */
    var POINT_HIT_RADIUS = 16;

    function hitPoint(event) {
      var rect = canvas.getBoundingClientRect();
      if (!rect.width || !rect.height) {
        return null;
      }
      var px = (event.clientX - rect.left) * (plotWidth() / rect.width);
      var py = (event.clientY - rect.top) * (stage.clientHeight / rect.height);
      var screenTargets = [];
      pointTargets.forEach(function (target) {
        var projected = target.world.clone().project(camera);
        if (projected.z > 1) {
          return;
        }
        screenTargets.push({
          key: target.key,
          label: target.label,
          x: (projected.x * 0.5 + 0.5) * plotWidth(),
          y: plotTop() + (-projected.y * 0.5 + 0.5) * plotHeight(),
        });
      });
      return core.nearestTarget(screenTargets, px, py, POINT_HIT_RADIUS);
    }

    function hitTarget(event) {
      return core.resolveTarget(hitAnnotation(event), annotationsById, hitPoint(event), 10);
    }

    /* Click vs. drag threshold (CSS pixels). */
    var DRAG_THRESHOLD = 4;
    var pressStart = null;

    canvas.addEventListener("pointerdown", function (event) {
      pressStart = { x: event.clientX, y: event.clientY, dragging: false };
      canvas.setPointerCapture(event.pointerId);
    });

    canvas.addEventListener("pointermove", function (event) {
      if (pressStart && !pressStart.dragging) {
        var moveX = event.clientX - pressStart.x;
        var moveY = event.clientY - pressStart.y;
        if (Math.sqrt(moveX * moveX + moveY * moveY) > DRAG_THRESHOLD) {
          pressStart.dragging = true;
          dragging = true;
          lastX = event.clientX;
          lastY = event.clientY;
          canvas.style.cursor = "grabbing";
        }
      }
      if (dragging) {
        var dx = event.clientX - lastX;
        var dy = event.clientY - lastY;
        lastX = event.clientX;
        lastY = event.clientY;
        var offset = camera.position.clone().sub(target);
        var spherical = new THREE.Spherical().setFromVector3(offset);
        spherical.theta -= dx * 0.008;
        spherical.phi = THREE.MathUtils.clamp(
          spherical.phi - dy * 0.008, 0.15, Math.PI - 0.15
        );
        /* Only change orientation; distance is still decided by the framing algorithm — rotating the view should not push the chart out of frame. */
        spherical.radius = baseDistance * userZoom;
        camera.position.copy(target).add(new THREE.Vector3().setFromSpherical(spherical));
        camera.lookAt(target);
        render();
      }
      if (!dragging) {
        canvas.style.cursor = hitTarget(event) ? "pointer" : "grab";
      }
    });

    canvas.addEventListener("pointerup", function (event) {
      if (!pressStart) {
        return;
      }
      var wasDragging = pressStart.dragging;
      pressStart = null;
      dragging = false;
      var targetHit = hitTarget(event);
      if (!wasDragging) {
        if (targetHit) {
          targetState.toggle(targetHit);
          render();
        } else if (targetState.get()) {
          targetState.clear();
          render();
        }
      }
      canvas.style.cursor = targetHit ? "pointer" : "grab";
    });

    canvas.addEventListener("dblclick", function (event) {
      /* Annotations without point labels (e.g., expert points, points on the optimization trajectory) open on double-click,
         avoiding a ring concentric with the sphere. */
      var hit = hitPoint(event);
      if (!hit) {
        return;
      }
      var annotation = pointAnnotation[hit.target.key];
      if (!annotation || !annotationOn[annotation.id]) {
        return;
      }
      targetState.toggle(core.annotationTarget(annotation));
      render();
    });

    canvas.addEventListener("pointercancel", function () {
      pressStart = null;
      dragging = false;
      canvas.style.cursor = "grab";
    });

    canvas.addEventListener("pointerleave", function () {
      if (!dragging) {
        canvas.style.cursor = "grab";
      }
    });

    canvas.addEventListener("wheel", function (event) {
      event.preventDefault();
      /* Zoom is expressed as a factor: the reference distance is set by the framing algorithm, and the factor only says how close the user wants to look. */
      userZoom = THREE.MathUtils.clamp(
        userZoom * (1 + Math.sign(event.deltaY) * 0.1), 0.45, 4
      );
      applyCamera();
      render();
    }, { passive: false });

    resize();
    return {
      applyCommand: applyCommand,
      render: render,
      resize: resize,
      requestRender: requestRender,
      setTheme: render,
    };
  }

  window.LLMLabChart3D = { create: create };
})();
