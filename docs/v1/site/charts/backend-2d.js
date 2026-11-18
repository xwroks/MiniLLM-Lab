/* 2D 坐标图后端：正交相机 + 像素坐标系（x 向右、y 向下，与 SVG 一致）。
   文字一律用 HTML overlay，不用 3D 精灵，保证清晰、可选中、可访问。 */
(function () {
  "use strict";

  var Core = window.LLMLabChartCore;
  var BG = "#FAF8F5";
  var GRID = "#E2DED7";
  var AXIS = "#5A6172";
  /* 左右留白相同，坐标区才能水平居中；底部留给刻度、轴名、图例和提示框条带。 */
  var PAD = { left: 70, right: 70, top: 30, bottom: 60 };
  var LEGEND_HEIGHT = 18;
  /* 提示框条带的高度：提示框排在画布下方，坐标区才能在整幅画布里居中。 */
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
    /* 提示框放在底部的「注解栏」，不压着坐标；用细引线连回它指的圆点。 */
    var rail = el("div", "chart-rail");
    stage.appendChild(canvas);
    stage.appendChild(leaders);
    stage.appendChild(rail);
    stage.appendChild(overlay);
    var callouts = {};

    var renderer = new THREE.WebGLRenderer({ canvas: canvas, antialias: true });
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
    var scene = new THREE.Scene();
    scene.background = new THREE.Color(BG);
    var camera = new THREE.OrthographicCamera(0, 1, 1, 0, -100, 100);

    var width = 1;
    var height = 1;
    var marks = prepared.marks || [];
    var progress = {};
    var annotationOn = {};
    /* 提示框改为交互显示：初始化不显示，点中圆点才出现，鼠标离开圆点就收起。 */
    var activeCallout = null;
    /* 可点击的注解圆点：id -> 画布坐标（与鼠标事件同一套 CSS 像素坐标）。 */
    var markerPoints = {};
    var focusId = null;
    var insetNode = null;
    var marksById = {};
    var hidden = options.initialHidden || [];

    marks.forEach(function (mark) {
      marksById[mark.id] = mark;
      progress[mark.id] = hidden.indexOf(mark.id) >= 0 ? 0 : 1;
    });

    function plotArea() {
      /* 左右留白取一样宽，坐标区才在画布里居中。 */
      var margin = PAD.left;
      var area = {
        x0: margin,
        x1: width - margin,
        y0: spec.title ? PAD.top + 28 : PAD.top,
        y1: height - PAD.bottom - LEGEND_HEIGHT - railHeight(),
      };
      /* 等比例：缩窄（而不是拉宽）绘图区，让 1 个单位的 x 与 y 等长。
         把定义域拉宽会让坐标系里出现大片空白、图形缩成一小块。 */
      if (spec.equalAspect) {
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
      return area;
    }

    /* 底部提示框条带：只有图上真的有注解时才留位置。 */
    function railHeight() {
      var list = spec.annotations || [];
      return list.length ? RAIL_HEIGHT : 0;
    }

    /* 提示框放进底部注解栏，用细引线连回它指的圆点。
       先收集所有可见提示框想要的横向位置，再统一排布（彼此不压住）。 */
    function placeCallouts(items) {
      var entries = items.map(function (item) {
        var bubble = callouts[item.annotation.id];
        if (!bubble) {
          bubble = el("span", "chart-callout", item.annotation.label);
          if (item.annotation.tone === "warn") {
            bubble.classList.add("is-warn");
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
          /* 气泡尽量排在自己所指点的正下方，引线自然接近竖直 */
          desired: item.px,
        };
      });
      var placed = core.layoutCallouts(
        entries, { min: 10, max: width - 10 }, 12, "x"
      );
      placed.forEach(function (entry) {
        /* 气泡在底部条带里定位，坐标相对条带自身；引线在整幅画布里定位。 */
        entry.bubble.style.left = entry.left + "px";
        entry.bubble.style.top = "12px";
        var line = leaderOf(entry.annotation);
        /* 引线从气泡上沿出发，穿出条带指向圆点 */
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
        /* 第 4 个元素才是宽度：第 3 个留给标签文字（与 point 的约定一致）。 */
        /* 宽度按"1 个数据单位"打折：0.6 表示占 60% 的格位。 */
        var width = (typeof point[3] === "number" ? point[3] : 0.6)
          * (scale.x(1) - scale.x(0));
        var top = scale.y(point[1]);
        var bottom = scale.y(0);
        var height = Math.abs(bottom - top) * fraction;
        var geometry = new THREE.PlaneGeometry(width, Math.max(height, 0.5));
        /* 2D 相机把 y 轴翻转（top=0 / bottom=h），三角形环绕方向随之反转，
           单面材质会被背面剔除——这里必须双面，否则条形整片消失。 */
        var material = new THREE.MeshBasicMaterial({ color: color, side: THREE.DoubleSide });
        var bar = new THREE.Mesh(geometry, material);
        bar.position.set(scale.x(point[0]), bottom - height / 2, 0);
        scene.add(bar);
      });
    }

    /* 闭合多边形（矩阵变换里的方格）：描边 + 很淡的填充，fraction 控制"长出来"多少。 */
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
    }

    /* 点标签放在圆点边上：默认右侧，贴右边界时翻到左侧，避免压住圆点或出界。 */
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

    function addPoints(points, color, fraction, scale, size) {
      var count = Math.round(points.length * fraction);
      for (var i = 0; i < count; i += 1) {
        var point = points[i];
        var geometry = new THREE.CircleGeometry(size || 5, 20);
        var material = new THREE.MeshBasicMaterial({ color: color, side: THREE.DoubleSide });
        var dot = new THREE.Mesh(geometry, material);
        dot.position.set(scale.x(point[0]), scale.y(point[1]), 0);
        scene.add(dot);
        /* 点的第三个元素是标签文字（和 3D 后端的 point[3] 一个意思） */
        if (point[2]) {
          var label = el("span", "chart-point-label", point[2]);
          overlay.appendChild(label);
          placePointLabel(label, scale.x(point[0]), scale.y(point[1]));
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
      /* 一个格子就是 1 个数据单位——别再按行列数除一次，否则会变成细条。 */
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
          if (t <= 1e-9) {
            /* 零值（例如被掩码挡住的位置）画成近白底：让"带"之外的空白一眼可辨。 */
            material.color.setHex(0xEDF0F5);
          } else {
            material.color.setHSL(0.58 - 0.58 * t, 0.62, 0.88 - 0.32 * t);
          }
          var cell = new THREE.Mesh(geometry, material);
          cell.position.set(scale.x(c + 0.5), scale.y(rows - r - 0.5), 0);
          scene.add(cell);
        });
      });
    }

    /* 轴名带上「x 轴 / y 轴」；标签本身就叫 x、y 时不再重复。 */
    function axisName(axis, label) {
      var text = label == null ? "" : String(label);
      if (text === axis || text === axis + " 轴") {
        return axis + " 轴";
      }
      return axis + " 轴：" + text;
    }

    function drawAxes(scale) {
      var area = scale.area;
      var xAxis = spec.axes.x;
      var yAxis = spec.axes.y;
      var xTicks = core.niceTicks(scale.xDomain[0], scale.xDomain[1], xAxis.ticks || 6);
      var yTicks = core.niceTicks(scale.yDomain[0], scale.yDomain[1], yAxis.ticks || 6);

      var gridGeometry = new THREE.BufferGeometry();
      var gridPoints = [];
      xTicks.forEach(function (tick) {
        var px = scale.x(tick);
        gridPoints.push(new THREE.Vector3(px, area.y0, 0), new THREE.Vector3(px, area.y1, 0));
      });
      yTicks.forEach(function (tick) {
        var py = scale.y(tick);
        gridPoints.push(new THREE.Vector3(area.x0, py, 0), new THREE.Vector3(area.x1, py, 0));
      });
      gridGeometry.setFromPoints(gridPoints);
      scene.add(new THREE.LineSegments(
        gridGeometry, new THREE.LineBasicMaterial({ color: GRID })
      ));

      var axisGeometry = new THREE.BufferGeometry().setFromPoints([
        new THREE.Vector3(area.x0, area.y1, 0), new THREE.Vector3(area.x1, area.y1, 0),
        new THREE.Vector3(area.x0, area.y0, 0), new THREE.Vector3(area.x0, area.y1, 0),
      ]);
      scene.add(new THREE.LineSegments(
        axisGeometry, new THREE.LineBasicMaterial({ color: AXIS })
      ));

      overlay.innerHTML = "";
      if (spec.title) {
        overlay.appendChild(el("div", "chart-title", spec.title));
      }
      /* 有分类标签时不再画数字刻度：两套标在同一根轴上会互相压盖。 */
      if (!(xAxis.marks && xAxis.marks.length)) {
        xTicks.forEach(function (tick) {
          var label = el("span", "chart-tick", core.formatNumber(tick, 3));
          label.style.left = scale.x(tick) + "px";
          label.style.top = area.y1 + 8 + "px";
          overlay.appendChild(label);
        });
      }
      /* 分类轴：用文字标签替代数字刻度（例如「吃 / 苹果 / 香蕉」）。 */
      (xAxis.marks || []).forEach(function (item) {
        var label = el("span", "chart-tick chart-tick-category", item.text);
        label.style.left = scale.x(item.at) + "px";
        label.style.top = area.y1 + 8 + "px";
        overlay.appendChild(label);
      });
      yTicks.forEach(function (tick) {
        var label = el("span", "chart-tick", core.formatNumber(tick, 3));
        label.style.left = area.x0 - 10 + "px";
        label.style.top = scale.y(tick) + "px";
        overlay.appendChild(label);
      });

      /* 轴名带上「x 轴 / y 轴」，让读者一眼知道文字对应哪根轴。 */
      var xLabel = el("span", "chart-axis-label", axisName("x", xAxis.label));
      xLabel.style.left = (area.x0 + area.x1) / 2 + "px";
      xLabel.style.top = area.y1 + 30 + "px";
      overlay.appendChild(xLabel);

      /* 纵轴标题竖排：贴在纵轴左侧并旋转 90°，等比例图缩窄后也不会飘远。 */
      var yLabel = el(
        "span", "chart-axis-label chart-axis-label-y", axisName("y", yAxis.label)
      );
      yLabel.style.left = Math.max(14, Math.round(area.x0 - 30)) + "px";
      yLabel.style.top = (area.y0 + area.y1) / 2 + "px";
      overlay.appendChild(yLabel);

      /* 坐标零点：两个定义域都含 0 时，标出原点位置与文字。 */
      if (xAxis.min <= 0 && xAxis.max >= 0 && yAxis.min <= 0 && yAxis.max >= 0) {
        var zeroX = scale.x(0);
        var zeroY = scale.y(0);
        var zeroDot = new THREE.Mesh(
          new THREE.CircleGeometry(3, 16),
          new THREE.MeshBasicMaterial({ color: "#8A93A6" })
        );
        zeroDot.position.set(zeroX, zeroY, 2);
        scene.add(zeroDot);
        var zeroLabel = el("span", "chart-zero-label", "0");
        overlay.appendChild(zeroLabel);
        var zeroHalfW = zeroLabel.offsetWidth / 2;
        var zeroHalfH = zeroLabel.offsetHeight / 2;
        zeroLabel.style.left =
          Math.min(Math.max(zeroX + 12, zeroHalfW + 4), width - zeroHalfW - 4) + "px";
        zeroLabel.style.top =
          Math.min(
            Math.max(zeroY - 16, zeroHalfH + 4),
            height - railHeight() - zeroHalfH - 4
          ) + "px";
      }

      var legendTop = area.y1 + 52;
      marks.filter(function (mark) { return !mark.hideLegend; })
        .forEach(function (mark, index) {
        var entry = el("span", "chart-legend-item");
        var dot = el("span", "chart-legend-dot");
        dot.style.background = mark.color;
        entry.appendChild(dot);
        entry.appendChild(document.createTextNode(mark.label || mark.id));
        entry.style.left = (area.x0 + index * 170) + "px";
        entry.style.top = legendTop + "px";
        overlay.appendChild(entry);
      });
    }

    function drawAnnotations(scale) {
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
        var geometry = new THREE.CircleGeometry(6, 24);
        var material = new THREE.MeshBasicMaterial({
          color: annotation.tone === "warn" ? "#DC2626" : "#4F46E5",
        });
        var marker = new THREE.Mesh(geometry, material);
        marker.position.set(scale.x(point[0]), scale.y(point[1]), 1);
        scene.add(marker);

        /* 每个注解圆点都可点击；只有当前点开的那个显示提示框。 */
        markerPoints[annotation.id] = {
          x: scale.x(point[0]),
          y: scale.y(point[1]),
        };
        if (activeCallout === annotation.id) {
          calloutItems.push({
            annotation: annotation,
            px: scale.x(point[0]),
            py: scale.y(point[1]),
          });
        }
      });
      /* 同一时刻只显示一个提示框：其余的全部收起。 */
      (spec.annotations || []).forEach(function (annotation) {
        if (annotation.id !== activeCallout) {
          hideAnnotation(annotation.id);
        }
      });
      placeCallouts(calloutItems);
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

    function hideInset() {
      if (insetNode) {
        insetNode.hidden = true;
      }
    }

    function render() {
      var scale = scales();
      clearScene();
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
          addPoints(mark.points, color, fraction, scale, mark.size);
        } else if (mark.type === "band") {
          addBand(mark, color, scale);
        } else if (mark.type === "polygon") {
          addPolygon(mark.points, color, fraction, scale, mark.dashed);
        } else if (mark.type === "cells") {
          addCells(mark, color, fraction, scale);
        }
      });
      drawAnnotations(scale);
      renderer.render(scene, camera);
    }

    function resize() {
      width = Math.max(320, stage.clientWidth);
      height = Math.max(240, stage.clientHeight);
      renderer.setSize(width, height, false);
      camera.left = 0;
      camera.right = width;
      camera.top = 0;
      camera.bottom = height;
      camera.updateProjectionMatrix();
    }

    function requestRender() {
      /* 2D 后端没有常驻循环：外部改动后由调用方直接 render。 */
    }

    /* 点中注解圆点的判定半径（CSS 像素）。圆点本身半径 6px，留些余量更好点。 */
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
      return best;
    }

    /* 点击圆点显示提示框；鼠标离开圆点立刻收起。 */
    canvas.addEventListener("pointerdown", function (event) {
      var id = hitAnnotation(event);
      if (id) {
        activeCallout = id;
        render();
      } else if (activeCallout) {
        /* 点空白处同样收起（触摸设备没有「鼠标移开」这一事件）。 */
        activeCallout = null;
        render();
      }
    });
    canvas.addEventListener("pointermove", function (event) {
      var id = hitAnnotation(event);
      canvas.style.cursor = id ? "pointer" : "default";
      if (activeCallout && id !== activeCallout) {
        activeCallout = null;
        render();
      }
    });
    canvas.addEventListener("pointerleave", function () {
      if (activeCallout) {
        activeCallout = null;
        render();
      }
    });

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
    };
  }

  window.LLMLabChart2D = { create: create };
})();
