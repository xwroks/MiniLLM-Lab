/* 3D 坐标图后端：透视相机 + 自写轨道控制。
   文字用 HTML overlay，每帧按相机投影重新定位，保证清晰与可读。 */
(function () {
  "use strict";

  var Core = window.LLMLabChartCore;
  var BG = "#FAF8F5";
  var GRID = "#E2DED7";
  /* 轴线用灰蓝：数据系列常用红/绿/蓝，轴线若也用这三色就会和轨迹撞色。 */
  var AXIS_COLORS = { x: "#8A93A6", y: "#A8B0BF", z: "#C3CAD6" };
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

    var renderer = new THREE.WebGLRenderer({ canvas: canvas, antialias: true });
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
    var scene = new THREE.Scene();
    scene.background = new THREE.Color(BG);
    scene.add(new THREE.AmbientLight(0xffffff, 0.75));
    var key = new THREE.DirectionalLight(0xffffff, 0.55);
    key.position.set(3, 4, 2);
    scene.add(key);

    var camera = new THREE.PerspectiveCamera(42, 1, 0.1, 200);
    var target = new THREE.Vector3(0, 0, 0);
    var home = { x: 2.3, y: 1.8, z: 2.7 };
    camera.position.set(home.x, home.y, home.z);
    camera.lookAt(target);

    var marks = prepared.marks || [];
    var marksById = {};
    var progress = {};
    var annotationOn = {};
    /* 提示框改为交互显示：初始化不显示，点中圆点才出现，鼠标离开圆点就收起。 */
    var activeCallout = null;
    var focusId = null;
    var insetNode = null;
    var anchors = [];
    var hidden = options.initialHidden || [];

    marks.forEach(function (mark) {
      marksById[mark.id] = mark;
      progress[mark.id] = hidden.indexOf(mark.id) >= 0 ? 0 : 1;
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
          geometry, new THREE.LineBasicMaterial({ color: AXIS_COLORS[name] })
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
        gridGeometry, new THREE.LineBasicMaterial({ color: GRID })
      ));

      /* 三维场景里轴名常和数据点标签撞在一起，
         改成在标题下方一行写清三个轴名——保证不遮挡任何数据。 */
      var names = ["x", "y", "z"]
        .map(function (name) {
          return name + "：" + spec.axes[name].label;
        })
        .join("　·　");
      var label = el("span", "chart-axis-names", names);
      /* 与标题同一条中线 */
      label.style.left = "50%";
      label.style.top = (spec.title ? 34 : 8) + "px";
      overlay.appendChild(label);
    }

    /* 标题：HTML 覆盖层，不是 canvas 文字。 */
    function drawTitle() {
      if (!spec.title) {
        return;
      }
      overlay.appendChild(el("div", "chart-title", spec.title));
    }

    function addPoint3(points, color, fraction, scale, size) {
      var count = Math.round(points.length * fraction);
      for (var i = 0; i < count; i += 1) {
        var point = points[i];
        var geometry = new THREE.SphereGeometry(size || 0.06, 24, 16);
        var material = new THREE.MeshBasicMaterial({ color: color });
        var mesh = new THREE.Mesh(geometry, material);
        mesh.position.copy(toWorld(scale.x(point[0]), scale.y(point[1]), scale.z(point[2])));
        scene.add(mesh);
        if (point[3]) {
          var label = el("span", "chart-point-label", point[3]);
          overlay.appendChild(label);
          anchors.push({ el: label, pos: mesh.position.clone() });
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
        var geometry = new THREE.SphereGeometry(0.075, 20, 14);
        var material = new THREE.MeshBasicMaterial({
          color: annotation.tone === "warn" ? "#DC2626" : "#4F46E5",
        });
        var marker = new THREE.Mesh(geometry, material);
        marker.position.copy(toWorld(scale.x(point[0]), scale.y(point[1]), scale.z(point[2])));
        scene.add(marker);
        /* 每个注解圆点都可点击；只有当前点开的那个画提示框与引线。 */
        anchorPoints[annotation.id] = marker.position.clone();
      });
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

    /* 底部提示框条带：只有图上真的有注解时才留位置。 */
    function railHeight() {
      var list = spec.annotations || [];
      return list.length ? RAIL_HEIGHT : 0;
    }

    /* 提示框排在画布下方的条带里，用细引线连回三维空间里的球点。
       球的投影位置每帧都变，所以引线每帧重画。 */
    function placeCallouts() {
      var entries = [];
      (spec.annotations || []).forEach(function (annotation) {
        if (annotation.id !== activeCallout) {
          hideAnnotation(annotation.id);
          return;
        }
        var world = anchorPoints[annotation.id];
        if (!world) {
          return;
        }
        var bubble = callouts[annotation.id];
        if (!bubble) {
          bubble = el("span", "chart-callout", annotation.label);
          if (annotation.tone === "warn") {
            bubble.classList.add("is-warn");
          }
          rail.appendChild(bubble);
          callouts[annotation.id] = bubble;
        }
        bubble.style.display = "";
        var projected = world.clone().project(camera);
        var px = (projected.x * 0.5 + 0.5) * plotWidth();
        var py = plotTop() + (-projected.y * 0.5 + 0.5) * plotHeight();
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
      });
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

    function placeLabels() {
      var w = plotWidth();
      var h = plotHeight();
      var top = plotTop();
      anchors.forEach(function (anchor) {
        var projected = anchor.pos.clone().project(camera);
        if (projected.z > 1) {
          anchor.el.style.display = "none";
          return;
        }
        anchor.el.style.display = "";
        var x = (projected.x * 0.5 + 0.5) * w;
        var y = top + (-projected.y * 0.5 + 0.5) * h;
        /* 贴边收拢：标签别被容器裁掉；上下边界都在场景带内。 */
        var halfW = anchor.el.offsetWidth / 2;
        var halfH = anchor.el.offsetHeight / 2;
        anchor.el.style.left = Math.min(Math.max(x, halfW + 4), w - halfW - 4) + "px";
        anchor.el.style.top =
          Math.min(Math.max(y, top + halfH + 2), top + h - halfH - 4) + "px";
      });
      /* 注解的引线同样每帧重画：旋转时始终指着球点。 */
      refreshCallouts();
    }

    function render() {
      var scale = scales();
      /* placeLabels / placeCallouts 用 project() 求屏幕坐标；
         project() 依赖 camera.matrixWorldInverse，而它只在 renderer.render() 里
         更新。不先手动更新，第一帧的投影会是旧矩阵的值（提示框槽位也会跟着错）。 */
      camera.updateMatrixWorld();
      clearScene();
      /* 覆盖层每帧重建：标签是每次 render 追加的，不清就会越堆越多。 */
      overlay.innerHTML = "";
      anchors = [];
      drawAxes(scale);
      drawTitle();
      marks.forEach(function (mark) {
        var fraction = progress[mark.id] == null ? 1 : progress[mark.id];
        var color = focusId && focusId !== mark.id ? "#B9BFC9" : mark.color;
        if (mark.type === "point3") {
          addPoint3(mark.points, color, fraction, scale, mark.size);
        } else if (mark.type === "path3" || mark.type === "line3") {
          addPath3(mark.points, color, fraction, scale);
        } else if (mark.type === "surface") {
          addSurface(mark, color, fraction, scale);
        }
      });
      drawAnnotations(scale);
      placeLabels();
      renderer.render(scene, camera);
    }

    function resize() {
      var w = Math.max(320, stage.clientWidth);
      var h = Math.max(240, stage.clientHeight);
      renderer.setSize(w, h, false);
      /* 三维场景画在「轴名之下、提示框条带之上」这条带子里。
         WebGL 的 y 轴朝上，视口从底部 rail 高度处开始，高度再去掉顶部标题区。 */
      var rail = railHeight();
      var plotH = Math.max(120, h - rail - plotTop());
      renderer.setViewport(0, rail, w, plotH);
      camera.aspect = w / plotH;
      camera.updateProjectionMatrix();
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
      return best;
    }

    canvas.addEventListener("pointerdown", function (event) {
      /* 点在注解圆点上：显示提示框，不进入拖拽（否则旋转会把点移离鼠标）。 */
      var id = hitAnnotation(event);
      if (id) {
        activeCallout = id;
        canvas.style.cursor = "pointer";
        render();
        return;
      }
      /* 点空白处同样收起（触摸设备没有「鼠标移开」这一事件）。 */
      if (activeCallout) {
        activeCallout = null;
        render();
      }
      dragging = true;
      lastX = event.clientX;
      lastY = event.clientY;
      canvas.setPointerCapture(event.pointerId);
      canvas.style.cursor = "grabbing";
    });
    canvas.addEventListener("pointermove", function (event) {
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
        camera.position.copy(target).add(new THREE.Vector3().setFromSpherical(spherical));
        camera.lookAt(target);
        render();
      }
      var id = hitAnnotation(event);
      /* 鼠标离开当前圆点：立刻收起提示框。 */
      if (activeCallout && id !== activeCallout) {
        activeCallout = null;
        render();
      }
      if (!dragging) {
        canvas.style.cursor = id ? "pointer" : "grab";
      }
    });
    canvas.addEventListener("pointerleave", function () {
      if (activeCallout) {
        activeCallout = null;
        render();
      }
      if (!dragging) {
        canvas.style.cursor = "grab";
      }
    });
    function endDrag() {
      dragging = false;
      canvas.style.cursor = "grab";
    }
    canvas.addEventListener("pointerup", endDrag);
    canvas.addEventListener("pointercancel", endDrag);
    canvas.addEventListener("wheel", function (event) {
      event.preventDefault();
      var offset = camera.position.clone().sub(target);
      var spherical = new THREE.Spherical().setFromVector3(offset);
      spherical.radius = THREE.MathUtils.clamp(
        spherical.radius * (1 + Math.sign(event.deltaY) * 0.1), 1.6, 20
      );
      camera.position.copy(target).add(new THREE.Vector3().setFromSpherical(spherical));
      camera.lookAt(target);
      render();
      /* 缩放后圆点可能已经不在鼠标下：同样收起提示框。 */
      if (activeCallout && hitAnnotation(event) !== activeCallout) {
        activeCallout = null;
        render();
      }
    }, { passive: false });

    resize();
    return {
      applyCommand: applyCommand,
      render: render,
      resize: resize,
      requestRender: requestRender,
    };
  }

  window.LLMLabChart3D = { create: create };
})();
