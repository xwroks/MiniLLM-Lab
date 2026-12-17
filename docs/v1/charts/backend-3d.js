/* 3D 坐标图后端：透视相机 + 自写轨道控制。
   文字用 HTML overlay，每帧按相机投影重新定位，保证清晰与可读。 */
(function () {
  "use strict";

  var Core = window.LLMLabChartCore;
  var BG = "#FAF8F5";
  var GRID = "#E2DED7";
  /* 轴线用灰蓝：数据系列常用红/绿/蓝，轴线若也用这三色就会和轨迹撞色。 */
  var AXIS_COLORS = { x: "#8A93A6", y: "#A8B0BF", z: "#C3CAD6" };

  /* 三维底色、网格和轴线也跟随主题 token。 */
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
  /* 底部注解栏高度：提示框放这里，用引线连回三维空间里的球点。 */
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
    /* 提示框放在底部的「注解栏」，不压着三维场景；用细引线连回它指的球点。 */
    var rail = el("div", "chart-rail");
    stage.appendChild(canvas);
    stage.appendChild(leaders);
    stage.appendChild(rail);
    stage.appendChild(overlay);
    var callouts = {};
    /* 提示框的横向位置：记下来后不再变，旋转时只有引线跟着球点走。 */
    var slots = {};
    /* 注解锚点的三维坐标：每帧重新投影，引线才能跟上球点。 */
    var anchorPoints = {};
    /* 只有「没有数据点可依附」的注解才画空心环；挂在数据点上的注解
       不画环，避免圆点外面再套一圈、看着像几个点叠在一起。 */
    var ringVisible = {};
    /* 挂在数据点上的注解：点标签单击看注解；没有标签的点双击看注解。 */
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
    /* 初始机位只决定「从哪个角度看」，距离由取景算法按内容算出来（见 fitCamera）。 */
    var home = { x: 2.3, y: 1.8, z: 2.7 };
    camera.position.set(home.x, home.y, home.z);
    camera.lookAt(target);
    /* 取景算出来的相机距离。圆点大小按它归一化：
       透视相机会让近处的球点看起来更大、远处的更小，
       数据图里圆点大小不应该暗示数值大小，所以按「到相机的距离」等比缩放，
       让所有球点在屏幕上保持大致相同的大小。 */
    var HOME_DISTANCE = Math.sqrt(
      home.x * home.x + home.y * home.y + home.z * home.z
    );
    /* 取景基准距离：把整个坐标立方体收进视口所需的最短距离。
       用户滚轮缩放时按倍率叠加，不直接改这个值。 */
    var baseDistance = HOME_DISTANCE;
    /* 用户缩放倍率（滚轮）：1 表示刚好装下整个坐标系。 */
    var userZoom = 1;

    var marks = prepared.marks || [];
    var marksById = {};
    var annotationsById = {};
    var progress = {};
    var annotationOn = {};
    /* 当前提示目标：注解或普通数据点，同一时刻只有一个。 */
    var targetState = core.createTargetState(hideAnnotation);
    var focusId = null;
    var insetNode = null;
    var hintNode = null;
    /* 当前帧可点击的数据点：世界坐标 + 提示文案。 */
    var pointTargets = [];
    var anchors = [];
    /* 三根轴的轴名标签；每帧重建，位置在 placeAxisLabels() 里确定。 */
    var axisLabelItems = [];
    /* 原点标签：每帧跟着原点重新定位。 */
    var zeroLabelItem = null;
    var hidden = options.initialHidden || [];

    marks.forEach(function (mark) {
      marksById[mark.id] = mark;
      progress[mark.id] = hidden.indexOf(mark.id) >= 0 ? 0 : 1;
    });

    (spec.annotations || []).forEach(function (annotation) {
      annotationsById[annotation.id] = annotation;
    });

    /* 三条轴各自归一化到 [-1, 1]。
       损失曲面这类数据三条轴的量纲差几十倍（x 差 12、z 差 130），
       共用一个 span 会把 x、y 压成一条线；各自归一化后形状仍然正确可读。 */
    function scales() {
      function unit(name) {
        var axis = spec.axes[name];
        return core.scaleLinear([axis.min, axis.max], [-1, 1]);
      }
      return { x: unit("x"), y: unit("y"), z: unit("z") };
    }

    /* 图坐标 → 世界坐标。

       关键：图里的 z 轴（通常是「高度/层级」那一维）在屏幕上应该是竖直的，
       而 three.js 的「上」是世界 y。所以这里把图的 z 换到世界的 y，
       图的 y 换到世界的 z——底面网格才会真的是地面，三轴才真的过原点。
       归一化坐标（nx, ny, nz）都落在 [-1, 1]。 */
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

    /* 三轴过原点（经典三维坐标轴），底面网格铺在图的 z=-1 那一层。 */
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

      /* 轴名标签先创建，具体放在哪一端由 placeAxisLabels() 按点标签避让结果定。
         标签是 HTML overlay，随相机旋转每帧重新投影。 */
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

      /* 坐标零点：三轴交点就是原点，画一个小灰点标出来。
         三维里三根轴都过原点，所以这里只要点 + 文字，不必再画准星。 */
      var zeroDot = new THREE.Mesh(
        new THREE.SphereGeometry(0.028, 12, 10),
        new THREE.MeshBasicMaterial({ color: "#5A6172" })
      );
      scene.add(zeroDot);
      /* 三维坐标系的原点有三个分量，写「(0,0)」会让人以为是二维的。 */
      var zeroLabel = el("span", "chart-zero-label", "原点 (0,0,0)");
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
      /* 原点标签每帧都要重排：三维里点会动，标签不能被数据点压住。 */
      zeroLabelItem = { el: zeroLabel, origin: origin };
    }

    /* 标题：HTML 覆盖层，不是 canvas 文字。 */
    /* 三维图没有坐标轴刻度图例，多条序列仅靠颜色无法辨认；
       在底部注解栏里放一行图例，和二维图共用同一套样式。 */
    function drawLegend() {
      var entries = marks.filter(function (mark) {
        return !mark.hideLegend && mark.label;
      });
      if (!entries.length) {
        return;
      }
      var top = Math.max(plotTop() + plotHeight() - 18, stage.clientHeight - 22);
      entries.forEach(function (mark, index) {
        var entry = el("span", "chart-legend-item");
        var dot = el("span", "chart-legend-dot");
        dot.style.background = mark.color;
        entry.appendChild(dot);
        entry.appendChild(document.createTextNode(mark.label));
        entry.style.left = (14 + index * 180) + "px";
        entry.style.top = top + "px";
        overlay.appendChild(entry);
      });
    }

    function drawTitle() {
      if (!spec.title) {
        return;
      }
      overlay.appendChild(el("div", "chart-title", spec.title));
    }

    /* 某个数据点身上是否挂着注解；挂着的点用「标签虚线下划线」作为入口，
       不再在球点外面套一个环。 */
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
        /* 距离越远放大越多，抵消透视缩小，屏幕上的圆点大小才一致。 */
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
      /* 轨迹要能穿过曲面看得见：关掉深度测试并提高绘制顺序，
         否则密集的曲面线框会把优化路径盖掉。 */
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
      /* 注解圆点的世界坐标每帧重建：点击判定与引线都用它。 */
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
        /* 注解若正好挂在某个可点击数据点上，就不再画环：环和球同心，
           看起来像几个圆点堆在一起。注解改由点标签上的虚线下划线触发
           （见 addPoint3），数据点本身只负责弹坐标面板。 */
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

    /* 取景：把「坐标轴 + 数据点」整体收进视口。

       之前相机距离写死为 3.98，立方体的近侧下角会落到视口外面
       （ndc.y 到 -1.25）：球点被 WebGL 视口切掉一半，
       而 HTML 层的注解环不受视口裁剪，于是环和球错位、球是残缺的。

       现在按实际内容算距离：相机沿视线方向后退到「刚好装下」为止。
       透视投影下，一个点出框的条件是
           depth >= |横向分量| / tan(半视场角)
       而 depth 随距离线性增长，所以直接取所有点要求的最大值即可，
       不需要二分试错。任何数据、任何画布宽高比都不会出框，
       画面也不会因为固定距离而留下大片空白。 */
    function fitCamera() {
      var halfV = THREE.MathUtils.degToRad(camera.fov) / 2;
      /* 水平视场角由宽高比决定：窄画布时水平方向才是限制。 */
      var halfH = Math.atan(Math.tan(halfV) * (camera.aspect || 1));
      var dir = camera.position.clone().sub(target).normalize();
      var basis = cameraBasis(dir);
      var points = framingPoints();
      /* 视点保持原点：读者心里的「原点」就是屏幕中心，
         拖动旋转也绕原点转，手感才对。 */
      var distance = requiredDistance(points, basis, target, halfV, halfH);
      /* 留 4% 余量：轴名标签、原点标注、点标签也要有地方放。 */
      baseDistance = distance * 1.04;
      camera.position.copy(target).add(dir.multiplyScalar(baseDistance));
      camera.lookAt(target);
    }

    /* 相机的三个基向量：视线方向、右向量、上向量。
       只依赖朝向，不随距离变化，所以取景计算里可以复用。 */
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

    /* 要保证在画面里的点：所有数据点与轨迹点。
       不按动画进度筛：动画会把点逐步画出来，取景要按最终状态算，
       否则画面会在动画过程中忽大忽小。
       坐标轴与底面网格延伸到立方体边界，只作为背景，不参与取景——
       否则画面会被大片的空白网格挤小。
       没有点数据时（纯曲面图）退回立方体的 8 个角，至少保证坐标系完整。 */
    function framingPoints() {
      var points = [];
      var scale = scales();
      marks.forEach(function (mark) {
        if (mark.type === "surface") {
          /* 曲面图没有点序列，用网格的包围盒角点参与取景。 */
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

    /* 装下所有点所需的最短距离。 */
    function requiredDistance(points, basis, look, halfV, halfH) {
      var tanV = Math.tan(halfV);
      var tanH = Math.tan(halfH);
      var need = 0.5;
      points.forEach(function (point) {
        var v = point.clone().sub(look);
        var along = v.dot(basis.z);
        var lateral = Math.abs(v.dot(basis.x));
        var vertical = Math.abs(v.dot(basis.y));
        /* depth = 距离 − along；要 depth ≥ 横向分量 / tan(半视场角)。 */
        need = Math.max(need, along + lateral / tanH, along + vertical / tanV);
      });
      return need;
    }

    /* 内容在画面里偏了多少：把它摆正需要平移视点多少。
       透视下平移相机，内容在屏幕上的位置近似反向平移同样的量。 */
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

    /* 立方体 8 个角在屏幕上的投影中心（NDC）。 */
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

    /* 需要的视线平移量：把投影中心移回 NDC 原点。
       近似做法：把偏移量除以投影缩放，再换算回世界单位。 */
    function worldShiftFor(center) {
      var scale = Math.tan(THREE.MathUtils.degToRad(camera.fov) / 2);
      var worldPerNdcY = baseDistance * scale;
      var worldPerNdcX = worldPerNdcY * (camera.aspect || 1);
      var right = new THREE.Vector3(1, 0, 0).applyQuaternion(camera.quaternion);
      var up = new THREE.Vector3(0, 1, 0).applyQuaternion(camera.quaternion);
      return right.multiplyScalar(-center.x * worldPerNdcX)
        .add(up.multiplyScalar(-center.y * worldPerNdcY));
    }

    /* 相机距离 = 取景基准距离 × 用户缩放倍率。
       基准距离随视口宽高比变化，用户的缩放意图要保留下来。 */
    function applyCamera() {
      var dir = camera.position.clone().sub(target).normalize();
      camera.position.copy(target).add(dir.multiplyScalar(baseDistance * userZoom));
      camera.lookAt(target);
      /* 球点大小按基准距离归一化：远近不同但屏幕大小一致。 */
      HOME_DISTANCE = baseDistance;
    }

    /* 场景渲染在画布的上半部分，投影换算按它的宽（整幅宽度）。 */
    function plotWidth() {
      return Math.max(120, stage.clientWidth);
    }

    /* 标题与轴名占住画布上沿：三维场景从它们下方开始画，球点才不会压住文字。 */
    function plotTop() {
      return spec.title ? 56 : 26;
    }

    /* 场景渲染在画布的上半部分（轴名之下、提示框条带之上）。 */
    function plotHeight() {
      return Math.max(120, stage.clientHeight - railHeight() - plotTop());
    }

    function plotBottom() {
      return plotTop() + plotHeight();
    }

    /* 轴名带上「x 轴 / y 轴 / z 轴」；标签本身就叫 x、y、z 时不再重复。 */
    function axisName(axis, label) {
      var text = label == null ? "" : String(label);
      if (text === axis || text === axis + " 轴") {
        return axis + " 轴";
      }
      return axis + " 轴：" + text;
    }

    /* 世界坐标 → 画布像素（与 placeLabels / placeCallouts 同一套换算）。 */
    function projectPoint(point) {
      var projected = point.clone().project(camera);
      return {
        x: (projected.x * 0.5 + 0.5) * plotWidth(),
        y: plotTop() + (-projected.y * 0.5 + 0.5) * plotHeight(),
        z: projected.z,
      };
    }

    /* 底部提示框条带：只有图上真的有注解时才留位置。 */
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
        /* 气泡横向位置固定：旋转时只有引线跟着球点走，气泡不跟着滑。 */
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
        ? "点击数据点查看提示"
        : "点击空心圆点查看注解";
      if (!hintNode) {
        hintNode = el("div", "chart-hint", hintText);
        rail.appendChild(hintNode);
      }
      hintNode.textContent = hintText;
      hintNode.hidden = false;
    }

    /* 提示框排在画布下方的条带里，用细引线连回三维空间里的球点。
       球的投影位置每帧都变，所以引线每帧重画。 */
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
        /* 引线从气泡上沿出发，穿出条带指向球点的投影位置 */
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
      /* 收起后清掉横向槽位：下次点开时气泡重新排到圆点正下方。 */
      if (slots[id] != null) {
        delete slots[id];
      }
    }

    /* 每帧把注解重新投影：三维旋转时提示框与引线始终跟着球点走。 */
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
        /* 关联示意面板挂在图外面（figure），不是画布容器里——
           容器有 overflow:hidden，挂里面会被裁掉。 */
        (stage.parentElement || stage).appendChild(insetNode);
      }
      insetNode.innerHTML = "";
      insetNode.appendChild(el("strong", "chart-inset-title", linked.title || "关联示意"));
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

    /* 点标签：先把所有投影位置收齐，再逐个挑一个不压圆点、不压已放标签的位置。
       三维里不同点可能几乎重合（例如向量相似度图里的兔子和鸟），
       标签难免要放远，所以再从圆点画一条细引线连回标签框，
       让读者一眼看出文字对应哪个点。 */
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

      /* 数据圆点的屏幕包围盒：任何标签都不能压住任何圆点。 */
      var avoid = items.map(function (item) {
        return { x0: item.x - 9, y0: item.y - 9, x1: item.x + 9, y1: item.y + 9 };
      });

      items.forEach(function (item) {
        var candidates = [];
        /* 点挨得很近时（例如兔子与鸟），标签贴太近会互相混淆；
           这种情况从更远的一档开始试，靠引线把文字拉回圆点。 */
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
      /* 轴名标签放在点标签之后定位：可以避开已经排好的点标签和数据圆点。 */
      placeAxisLabels(scale);
      /* 注解的引线同样每帧重画：旋转时始终指着球点。 */
      refreshCallouts();
    }

    /* 点标签引线：只画点标签自己的线，不动注解提示框的引线。
       标签贴着圆点时距离小于 6px，不画，免得圆点旁边多出一团短线。 */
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

    /* 收集当前帧可见数据圆点的屏幕包围盒：轴名标签不能压住它们。 */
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

    /* 轴名标签放在轴的一端外侧；若会压住点标签或数据圆点，
       就依次尝试另一端、沿垂直方向错开、加大外移距离，取重叠面积最小的位置。 */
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
              /* 不重叠还不够：离得太近读起来也像连成一句。
                 留出 8px 间隙，否则会出现「专家 0x 轴：…」这种糊在一起的效果。 */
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
      /* 原点标签排在轴名之后：这样它会避开轴名，读者不会把两者混为一谈。 */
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
      /* placeLabels / placeCallouts 用 project() 求屏幕坐标；
         project() 依赖 camera.matrixWorldInverse，而它只在 renderer.render() 里
         更新。不先手动更新，第一帧的投影会是旧矩阵的值（提示框槽位也会跟着错）。 */
      camera.updateMatrixWorld();
      clearScene();
      /* 覆盖层每帧重建：标签是每次 render 追加的，不清就会越堆越多。 */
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
      var w = Math.max(320, stage.clientWidth);
      var h = Math.max(240, stage.clientHeight);
      renderer.setSize(w, h);
      /* 三维场景画在「轴名之下、提示框条带之上」这条带子里。
         WebGL 的 y 轴朝上，视口从底部 rail 高度处开始，高度再去掉顶部标题区。 */
      var rail = railHeight();
      var plotH = Math.max(120, h - rail - plotTop());
      renderer.setViewport(0, rail, w, plotH);
      camera.aspect = w / plotH;
      camera.updateProjectionMatrix();
      /* 视口宽高比变了，取景距离要跟着重算，否则窄画布上又会出框。 */
      fitCamera();
    }

    function requestRender() {
      /* 没有常驻循环：交互时由事件处理器直接 render。 */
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

    /* 轻量轨道控制：拖拽旋转、滚轮缩放，只在交互时重绘。 */
    var dragging = false;
    var lastX = 0;
    var lastY = 0;
    canvas.style.cursor = "grab";

    /* 点中注解圆点的判定半径（CSS 像素）。 */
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
        /* 挂在数据点上的注解没有环，不再参与环的点击判定；
           这类注解从点标签进入。 */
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

    /* 数据点的命中半径；注解环本身更大，仍用 HIT_RADIUS。 */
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

    /* 点击与拖拽的判定阈值（CSS 像素）。 */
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
        /* 只改朝向，距离仍由取景算法决定——转视角不该把图转出框。 */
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
      /* 没有点标签的注解（如专家点、优化轨迹上的点）用双击打开，
         避免再画一个和球点同心的环。 */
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
      /* 缩放用倍率表达：基准距离由取景算法决定，倍率只表达用户想看多近。 */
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
