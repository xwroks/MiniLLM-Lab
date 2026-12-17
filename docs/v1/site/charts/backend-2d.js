/* 2D 坐标图后端：正交相机 + 像素坐标系（x 向右、y 向下，与 SVG 一致）。
   文字一律用 HTML overlay，不用 3D 精灵，保证清晰、可选中、可访问。 */
(function () {
  "use strict";

  var Core = window.LLMLabChartCore;
  var BG = "#FAF8F5";
  var GRID = "#E2DED7";
  var AXIS = "#5A6172";

  /* 画布底色、网格和轴线都从主题 token 取值；
     切换白天/夜晚时只重绘，不重建图表实例。 */
  function themeColors() {
    var styles = getComputedStyle(document.documentElement);
    return {
      bg: styles.getPropertyValue("--chart-bg").trim() || BG,
      grid: styles.getPropertyValue("--chart-grid").trim() || GRID,
      axis: styles.getPropertyValue("--chart-axis").trim() || AXIS,
    };
  }
  /* 左右留白相同，坐标区才能水平居中；底部留给刻度、轴名、图例和提示框条带。
     左边距要放得下纵轴刻度（可能是 500000 这样的六位数）和纵轴标题，
     所以实际用的时候按刻度宽度再加宽（见 plotArea）。 */
  var PAD = { left: 70, right: 70, top: 30, bottom: 60 };
  var LEGEND_HEIGHT = 18;
  /* 提示框条带的高度：提示框排在画布下方，坐标区才能在整幅画布里居中。 */
  var RAIL_HEIGHT = 92;

  /* 纵轴刻度有多宽（如 500000 约 44px），决定左边距要多宽，
     纵轴标题才有地方放、也不会和刻度叠在一起。 */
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
    scene.background = new THREE.Color(themeColors().bg);
    var camera = new THREE.OrthographicCamera(0, 1, 1, 0, -100, 100);

    var width = 1;
    var height = 1;
    var marks = prepared.marks || [];
    var progress = {};
    var annotationOn = {};
    /* 当前提示目标：注解或普通数据点，同一时刻只有一个。 */
    var targetState = core.createTargetState(hideAnnotation);
    /* 可点击的注解圆点：id -> 画布坐标（与鼠标事件同一套 CSS 像素坐标）。 */
    var markerPoints = {};
    /* 当前帧可点击的数据点：屏幕坐标 + 提示文案。 */
    var pointTargets = [];
    var focusId = null;
    var insetNode = null;
    /* 没有点开提示时，注解栏留白；这里放一句提示，读者才知道点可点。 */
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

    function plotArea() {
      /* 左右留白取一样宽，坐标区才在画布里居中。
         左边距按纵轴刻度宽度加宽：六位数刻度（如 500000）比默认 70px 宽，
         不加宽的话刻度数字会顶出画布、纵轴标题也会被挤掉。 */
      var yTicks = core.niceTicks(
        spec.axes.y.min, spec.axes.y.max, spec.axes.y.ticks || 6
      );
      var widest = 0;
      yTicks.forEach(function (tick) {
        widest = Math.max(widest, textWidth(core.formatNumber(tick, 3), 15));
      });
      /* 分类纵轴没有数字刻度，真正占宽度的是「头0·它」这类行标签。
         不把它们算进左边距，纵轴标题会被挤到刻度上，甚至压成一团。 */
      (spec.axes.y.marks || []).forEach(function (item) {
        widest = Math.max(widest, textWidth(item.text, 15));
      });
      /* 刻度宽 + 8px 间隙 + 纵轴标题宽（约 19px）+ 10px 间隙 */
      var margin = Math.max(PAD.left, Math.ceil(widest + 8 + 19 + 10));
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
      /* 顶点画成小圆点：线性变换图里「角点被推到哪去了」是重点，
         顶点必须一目了然。注解圆点落在哪个顶点，就看这里。
         重复的收尾点只画一次；跨形状的共用顶点先登记，等所有形状画完
         再统一出点（见 drawVertexDots）——否则后画的形状会把先画的点盖掉，
         例如四个形状共用原点时，缩放矩形的原点顶点就看不见了。 */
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

    /* 半平面底色：按一条直线和已知的正侧点，把绘图区裁成多边形并铺一层淡色。
       用来显示「直线上方判为 1 类」；不描边，边界交给单独的直线 mark 画。 */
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
      /* 放到网格和轴线后面，避免半透明色把线和点染红。 */
      mesh.position.z = -1;
      scene.add(mesh);
    }

    /* 一次渲染内所有多边形的顶点，按屏幕位置合并：
       同一个位置可能有多个形状的顶点（例如变换前后都经过原点）。 */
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

    /* 只有一个形状经过的顶点画实心圆点；多个形状共用的顶点画成
       按形状颜色均分的饼点。这样每个形状都在该点有一份颜色，
       不会被最后绘制的形状整块遮住。 */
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
          /* 扇形边界稍微多画一点点，避免抗锯齿在两块之间留下发丝缝。 */
          var wedge = new THREE.Mesh(
            new THREE.CircleGeometry(radius, 12, -Math.PI / 2 + index * share, share + 0.02),
            new THREE.MeshBasicMaterial({ color: color, side: THREE.DoubleSide })
          );
          wedge.position.set(spot.x, spot.y, 1.2);
          scene.add(wedge);
        });
      });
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
        /* 点的第三个元素是标签文字（和 3D 后端的 point[3] 一个意思） */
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
          /* 有时颜色表达的是语义而不是数值大小（例如混淆矩阵的 TP/FN/FP/TN）。
             允许逐格指定颜色，避免把「TN 很大」画成和「FN 错误」一样的红色。 */
          var custom = cells.cellColors && cells.cellColors[r] && cells.cellColors[r][c];
          if (custom) {
            material.color.set(custom);
          } else if (t <= 1e-9) {
            /* 零值（例如被掩码挡住的位置）画成近白底：让"带"之外的空白一眼可辨。 */
            material.color.setHex(0xEDF0F5);
          } else {
            /* 热力图用单色相由浅到深：色相不随数值变化，读者不会把
               「小/大」误读成两种类别；零值仍用近白底。 */
            material.color.setHSL(0.68, 0.65, 0.92 - 0.42 * t);
          }
          var cell = new THREE.Mesh(geometry, material);
          cell.position.set(scale.x(c + 0.5), scale.y(rows - r - 0.5), 0);
          scene.add(cell);
          /* 格子里直接写数值：热力图光靠颜色深浅读不出具体计数。 */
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

    /* 轴名带上「x 轴 / y 轴」；标签本身就叫 x、y 时不再重复。 */
    function axisName(axis, label) {
      var text = label == null ? "" : String(label);
      if (text === axis || text === axis + " 轴") {
        return axis + " 轴";
      }
      return axis + " 轴：" + text;
    }

    /* 给两个轴名找位置。
       轴线画到 0 之后，轴名原本的位置（底边中点 / 左边中点）可能正好压在
       数据或刻度上，所以挨个候选位置试，挑压得最少的一个。 */
    function placeAxisTitles(scale, axisX, axisY, widestTick, yTitleHalfWidth, xLabel, yLabel) {
      var area = scale.area;
      /* 已占用的区域：刻度文字 + 数据点。 */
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
      /* 多边形的顶点也是实打实画在图上的点，轴名要避开。 */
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

      /* x 轴名：优先贴在 x 轴线下方（刻度数字再往下 21px）；
         轴线在图内时退到绘图区底边下方。 */
      var xW = xLabel.offsetWidth;
      var xH = xLabel.offsetHeight;
      var xCandidates = [
        { x: (area.x0 + area.x1) / 2, y: axisY + 34 },
        { x: (area.x0 + area.x1) / 2, y: area.y1 + 34 },
        { x: axisX, y: axisY + 34 },
      ];
      var xSpots = xCandidates.map(function (candidate) {
        return {
          x: candidate.x - xW / 2,
          y: candidate.y - xH / 2,
          width: xW,
          height: xH,
        };
      });
      var xPick = core.pickLabelSpot(
        xSpots, avoid, { min: 4, max: width - 4 }
      );
      xLabel.style.left = (xSpots[xPick].x + xW / 2) + "px";
      xLabel.style.top = (xSpots[xPick].y + xH / 2) + "px";

      /* y 轴名：竖排在纵轴左侧，避开最宽的刻度
         （纵轴刻度现在右对齐，最宽刻度的左边界就是 axisX - 8 - widestTick）。
         左边距已按刻度宽度加宽，所以这里正常放得下。 */
      var yH = yLabel.offsetWidth;
      var yW = yTitleHalfWidth * 2;
      var yX = axisX - 8 - widestTick - 10 - yTitleHalfWidth;
      /* 纵轴落在绘图区内部（x 定义域跨 0）时，贴着纵轴放标题会压住数据曲线。
         这时优先把标题放到左侧留白，刻度仍留在纵轴上。 */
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
      /* 兜底：刻度太宽时（500000）所有候选都在画布外，
         这时把标题贴到画布左边缘内侧，宁可挨着刻度也不能被裁掉。 */
      var yLeft = ySpots[yPick].x;
      if (yLeft < 4) {
        yLeft = 4;
      }
      yLabel.style.left = (yLeft + yW / 2) + "px";
      yLabel.style.top = (ySpots[yPick].y + yH / 2) + "px";
    }

    function drawAxes(scale) {
      var area = scale.area;
      var theme = themeColors();
      var xAxis = spec.axes.x;
      var yAxis = spec.axes.y;
      var xTicks = core.niceTicks(scale.xDomain[0], scale.xDomain[1], xAxis.ticks || 6);
      var yTicks = core.niceTicks(scale.yDomain[0], scale.yDomain[1], yAxis.ticks || 6);

      /* 坐标系以 0 为原点：两根轴线画在 x=0 和 y=0 上，在原点交叉。
         定义域不含 0 的那一轴（例如 y 从 5000 起）退回画在绘图区边框上，
         否则那根轴无处可画。
         分类轴（吃 / 苹果 / 香蕉…）的 0 是「第一个类目」而不是数值零点，
         把竖轴画到那里会从第一个柱子中间穿过去，所以分类轴仍画在左边框。 */
      var isCategorical = !!(xAxis.marks && xAxis.marks.length);
      var isCategoricalY = !!(yAxis.marks && yAxis.marks.length);
      var hasZeroX = !isCategorical && xAxis.min <= 0 && xAxis.max >= 0;
      var hasZeroY = yAxis.min <= 0 && yAxis.max >= 0;
      var axisX = hasZeroX ? scale.x(0) : area.x0;
      var axisY = hasZeroY ? scale.y(0) : area.y1;

      var gridGeometry = new THREE.BufferGeometry();
      var gridPoints = [];
      /* hideNegative：负半轴只是留白、没有数据时不标刻度，
         网格线也一起去掉——留一条没有数字的网格线反而让人以为那里有值。 */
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

      /* 轴线：x 轴画在 y=0，y 轴画在 x=0，两者在原点交叉。
         轴线比网格深一档，读图时先看到坐标系再看曲线。 */
      var axisGeometry = new THREE.BufferGeometry().setFromPoints([
        new THREE.Vector3(area.x0, axisY, 0), new THREE.Vector3(area.x1, axisY, 0),
        new THREE.Vector3(axisX, area.y0, 0), new THREE.Vector3(axisX, area.y1, 0),
      ]);
      scene.add(new THREE.LineSegments(
        axisGeometry, new THREE.LineBasicMaterial({ color: theme.axis })
      ));

      /* 轴端箭头：标明每个轴的正方向，这是标准坐标图的必备元素。
         箭头画在绘图区之外（轴线末端再往外一点），
         免得和末端的刻度数字挤在一起。 */
      var arrowSize = 6;
      var arrowGeometry = new THREE.BufferGeometry().setFromPoints([
        /* x 轴正方向箭头 */
        new THREE.Vector3(area.x1 + arrowSize, axisY, 0),
        new THREE.Vector3(area.x1, axisY - arrowSize * 0.6, 0),
        new THREE.Vector3(area.x1 + arrowSize, axisY, 0),
        new THREE.Vector3(area.x1, axisY + arrowSize * 0.6, 0),
        /* y 轴正方向箭头 */
        new THREE.Vector3(axisX, area.y0 - arrowSize, 0),
        new THREE.Vector3(axisX - arrowSize * 0.6, area.y0, 0),
        new THREE.Vector3(axisX, area.y0 - arrowSize, 0),
        new THREE.Vector3(axisX + arrowSize * 0.6, area.y0, 0),
      ]);
      scene.add(new THREE.LineSegments(
        arrowGeometry, new THREE.LineBasicMaterial({ color: theme.axis })
      ));

      /* 轴上刻度短线：在轴线与网格线的交点画一小段，
         让人一眼看出这个刻度属于哪根轴。 */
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
      /* 有分类标签时不再画数字刻度：两套标在同一根轴上会互相压盖。 */
      if (!(xAxis.marks && xAxis.marks.length)) {
        xTicks.forEach(function (tick) {
          /* 同上：负半轴没有数据时，负刻度不标。 */
          if (xAxis.hideNegative && tick < 0) {
            return;
          }
          var label = el("span", "chart-tick", core.formatNumber(tick, 3));
          label.style.left = scale.x(tick) + "px";
          label.style.top = axisY + 13 + "px";
          overlay.appendChild(label);
        });
      }
      /* 分类轴：用文字标签替代数字刻度（例如「吃 / 苹果 / 香蕉」）。 */
      (xAxis.marks || []).forEach(function (item) {
        var label = el("span", "chart-tick chart-tick-category", item.text);
        label.style.left = scale.x(item.at) + "px";
        label.style.top = axisY + 13 + "px";
        overlay.appendChild(label);
      });
      var yTickLabels = [];
      if (!isCategoricalY) {
        yTicks.forEach(function (tick) {
          /* 有些图只要正向刻度：负半轴没有数据，标出来反而像有负值。 */
          if (yAxis.hideNegative && tick < 0) {
            return;
          }
          /* 纵轴刻度右对齐、贴着轴线：宽刻度（如 800）居中放会压到轴线。 */
          var label = el("span", "chart-tick chart-tick-y", core.formatNumber(tick, 3));
          label.style.left = axisX - 8 + "px";
          label.style.top = scale.y(tick) + "px";
          overlay.appendChild(label);
          yTickLabels.push(label);
        });
      }
      /* 纵轴分类标签（例如注意力矩阵的行 = query 词）。 */
      (yAxis.marks || []).forEach(function (item) {
        var label = el(
          "span", "chart-tick chart-tick-category chart-tick-y", item.text
        );
        label.style.left = axisX - 8 + "px";
        label.style.top = scale.y(item.at) + "px";
        overlay.appendChild(label);
        yTickLabels.push(label);
      });

      /* 轴名带上「x 轴 / y 轴」，让读者一眼知道文字对应哪根轴。 */
      var xLabel = el("span", "chart-axis-label", axisName("x", xAxis.label));
      overlay.appendChild(xLabel);

      /* 纵轴标题竖排：贴在纵轴左侧并旋转 90°，等比例图缩窄后也不会飘远。
         刻度数字可能有六位（500000），标题必须让开最宽的那个刻度，
         否则两者会叠在一起。 */
      var yLabel = el(
        "span", "chart-axis-label chart-axis-label-y", axisName("y", yAxis.label)
      );
      overlay.appendChild(yLabel);
      var widestTick = 0;
      yTickLabels.forEach(function (node) {
        widestTick = Math.max(widestTick, node.offsetWidth);
      });
      /* 旋转 90° 后标题在屏幕上的横向宽度就是字号高度（约 19px）。 */
      var yTitleHalfWidth = yLabel.offsetHeight / 2;
      placeAxisTitles(scale, axisX, axisY, widestTick, yTitleHalfWidth, xLabel, yLabel);

      /* 坐标零点：两个定义域都含 0 时，轴线就交叉在原点，
         这里只需补一句文字说明，免得读者把交叉处当成普通网格交点。
         分类轴的 0 是「第一个类目」而不是数值零点，不标原点。 */
      /* 热力图/掩码条这类「矩阵图」的坐标轴只是行列编号，
         原点 (0,0) 不是数据含义，标出来反而压住格子；由图表用 hideOrigin 关掉。 */
      if (!spec.hideOrigin
        && !isCategorical && !isCategoricalY
        && xAxis.min <= 0 && xAxis.max >= 0 && yAxis.min <= 0 && yAxis.max >= 0) {
        var zeroX = scale.x(0);
        var zeroY = scale.y(0);
        /* 文字写「原点 (0,0)」：光一个「0」和刻度上的 0 长得一样，分不清。 */
        var zeroLabel = el("span", "chart-zero-label", "原点 (0,0)");
        overlay.appendChild(zeroLabel);
        var zeroHalfW = zeroLabel.offsetWidth / 2;
        var zeroHalfH = zeroLabel.offsetHeight / 2;
        /* 原点常常紧挨着坐标轴的 0 刻度和数据点，文字要躲开它们，
           否则「原点 (0,0)」会和刻度上的「0」或某个数据点叠在一起。 */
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
        /* 数据点也要让开：原点附近常常正好有第一个数据点。 */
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
        /* 文字整个放进原点的一个象限里，不能压在轴线上：
           轴线画在 0 之后，正上/正下/正左/正右都会被线穿过。
           所以候选直接给出文字框的左上角，四种象限各一个。 */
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
        /* 注解标记画成空心环，套在数据点上：
           实心圆点会把顶点圆点盖住，读者看不出这个角属于哪个形状；
           空心环既能指出位置，又保留了底下顶点的颜色（= 形状归属）。
           环用中性深灰：数据系列有蓝/红/橙/绿/灰/浅蓝六种颜色，
           注解环若也用其中一种，就会被误认成那个系列的点。
           warn 用红色——红色是「这里有问题」的语义，不是某个系列的专属色。 */
        var outer = 7;
        var inner = 3.6;
        var geometry = new THREE.RingGeometry(inner, outer, 28);
        var material = new THREE.MeshBasicMaterial({
          color: annotation.tone === "warn" ? "#DC2626" : "#1A1F2E",
          /* 同上：单面圆片会被背面剔除，注解圆点就整个消失了。 */
          side: THREE.DoubleSide,
        });
        var marker = new THREE.Mesh(geometry, material);
        marker.position.set(scale.x(point[0]), scale.y(point[1]), 1);
        scene.add(marker);

        /* 每个注解圆点都可点击；只有当前点开的那个显示提示框。 */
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
      /* 同一时刻只显示一个提示框：其余注解全部收起。 */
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
          ? "点击数据点查看提示"
          : "点击空心圆点查看注解";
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
      width = Math.max(320, stage.clientWidth);
      height = Math.max(240, stage.clientHeight);
      renderer.setSize(width, height);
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

    /* 点击与拖拽的判定阈值（CSS 像素）。 */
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
        /* 显式声明 autoCallouts 的图表，时间轴按顺序播报注解：
           同一时刻只显示一个提示框；点击切换语义与普通点一致。 */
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
