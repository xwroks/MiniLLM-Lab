/* 图表运行时（浏览器外壳）。
   职责：找到挂载点 → 按需加载 three.js / 数据 / 图表模块 → 建图 → 按需渲染。
   只在时间轴播放或用户交互时才转 rAF，静止即停（对应门禁 F13 / F17）。 */
(function () {
  "use strict";

  var registry = {};
  var mountedCharts = [];
  var SELF = document.currentScript ? document.currentScript.src : "";
  var CHART_BASE = SELF.substring(0, SELF.lastIndexOf("/") + 1);
  /* 站点根 = charts/ 的上一级。运行时在 site/charts/ 下，vendor 与图集在 site/ 下。 */
  var SITE_BASE = CHART_BASE.replace(/charts\/$/, "");
  var reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)");
  var threePromise = null;
  var backendPromises = {};

  window.LLMLabChartData = window.LLMLabChartData || {};

  /* core.js 是异步加载的，不能在脚本执行时就把它抓进变量——
     那时 window.LLMLabChartCore 还是 undefined。用的时候再取。 */
  function core() {
    return window.LLMLabChartCore;
  }

  function registerChart(id, spec) {
    var problems = core().validateSpec(spec);
    if (problems.length) {
      console.error("图表 " + id + " 的 spec 不合法：", problems);
      return;
    }
    registry[id] = spec;
  }

  function loadScript(src) {
    return new Promise(function (resolve, reject) {
      var script = document.createElement("script");
      script.src = src;
      script.onload = function () { resolve(); };
      script.onerror = function () { reject(new Error("加载失败：" + src)); };
      document.head.appendChild(script);
    });
  }

  function hasWebGL() {
    try {
      var probe = document.createElement("canvas");
      return !!(window.WebGLRenderingContext &&
        (probe.getContext("webgl") || probe.getContext("experimental-webgl")));
    } catch (error) {
      return false;
    }
  }

  /* 没有 WebGL 时退回旧 SVG：静态但信息完整。
     reason 非空表示「这不是读者的浏览器问题，是图本身加载失败」，
     这时要把话说出来——图比正文更容易被当成事实，静默退回旧图会误导人。 */
  function showFallback(figure, reason) {
    var stage = figure.querySelector(".chart-stage");
    var fallback = figure.getAttribute("data-fallback");
    if (!stage || !fallback || stage.querySelector("img")) {
      return;
    }
    var image = document.createElement("img");
    image.src = SITE_BASE + "/" + fallback;
    image.alt = stage.getAttribute("aria-label") || "图表的静态版本";
    /* 旧 SVG 是 1000×620 的画布，不缩放会被容器的 overflow:hidden 裁掉。 */
    image.style.width = "100%";
    image.style.height = "100%";
    image.style.objectFit = "contain";
    stage.appendChild(image);
    if (reason) {
      var note = document.createElement("span");
      note.className = "chart-fallback-note";
      note.textContent = reason;
      stage.appendChild(note);
    }
  }

  function ensureThree() {
    /* 页面里可能已经用 <script> 加载过 three.js（站点模板会加载）。
       再加载一份会变成「多实例」：两份 THREE 的对象互相 instanceof 失败。
       所以先看 window.THREE 在不在。 */
    if (window.THREE) {
      return Promise.resolve();
    }
    if (!threePromise) {
      threePromise = loadScript(SITE_BASE + "/vendor/three.min.js");
    }
    return threePromise;
  }

  function ensureBackend(dim) {
    var name = dim === "3d" ? "backend-3d.js" : "backend-2d.js";
    if (!backendPromises[name]) {
      backendPromises[name] = ensureThree().then(function () {
        return loadScript(CHART_BASE + name);
      });
    }
    return backendPromises[name];
  }

  function mount(figure, id) {
    var spec = registry[id];
    var stage = figure.querySelector(".chart-stage");
    var data = window.LLMLabChartData[id] || {};
    if (!spec || !stage) {
      return;
    }
    var prepared = spec.prepare ? spec.prepare(data) : { marks: spec.marks || [] };
    var backend = spec.dim === "3d" ? window.LLMLabChart3D : window.LLMLabChart2D;
    /* 时间轴里被 "draw" 提到的序列从 0 开始（由动画画出来）；
       没提到的序列一开始就该是完整的。 */
    var drawn = [];
    (spec.timeline || []).forEach(function (step) {
      if (step.do === "draw") {
        (step.series || []).forEach(function (id) {
          drawn.push(id);
        });
      }
    });
    var chart = backend.create(stage, spec, prepared, {
      core: core(),
      data: data,
      initialHidden: drawn,
    });
    mountedCharts.push({ figure: figure, chart: chart });

    var rafId = null;
    var startTime = null;
    var elapsed = 0;
    var replayButton = null;
    var finishTimer = null;
    var totalDuration = 0;
    (spec.timeline || []).forEach(function (step) {
      var at = step.at || 0;
      var duration = step.duration == null ? 600 : step.duration;
      totalDuration = Math.max(totalDuration, at + duration);
    });

    function setReplayState(playing) {
      if (!replayButton) {
        return;
      }
      /* 播放期间按钮不可点，文字也改成「播放中」；
         动画结束后才恢复「重播」。 */
      replayButton.disabled = playing;
      replayButton.textContent = playing ? "播放中" : "重播";
      replayButton.setAttribute(
        "aria-label", playing ? "动画正在播放" : "重播这张图的动画"
      );
      replayButton.setAttribute("aria-busy", playing ? "true" : "false");
    }

    function finishPlayback() {
      /* rAF 在后台标签页可能被暂停；用总时长兜底，保证按钮一定能恢复。 */
      if (rafId !== null) {
        cancelAnimationFrame(rafId);
        rafId = null;
      }
      if (finishTimer !== null) {
        clearTimeout(finishTimer);
        finishTimer = null;
      }
      elapsed = totalDuration;
      applyTimeline();
      chart.render();
      setReplayState(false);
    }

    function applyTimeline() {
      var steps = spec.timeline || [];
      var reduced = reduceMotion.matches;
      for (var i = 0; i < steps.length; i += 1) {
        var step = steps[i];
        var at = step.at || 0;
        var duration = step.duration == null ? 600 : step.duration;
        var progress;
        if (reduced || elapsed >= at + duration) {
          progress = 1;
        } else if (elapsed >= at) {
          progress = (elapsed - at) / duration;
        } else {
          continue;
        }
        chart.applyCommand(step, progress);
      }
    }

    function frame(now) {
      if (startTime === null) {
        startTime = now;
      }
      elapsed = now - startTime;
      applyTimeline();
      chart.render();
      var state = core().timelineState(spec.timeline, elapsed, reduceMotion.matches);
      if (state.done) {
        finishPlayback();
        return;
      }
      rafId = requestAnimationFrame(frame);
    }

    function play() {
      if (rafId !== null) {
        return;
      }
      setReplayState(true);
      startTime = null;
      elapsed = 0;
      if (finishTimer !== null) {
        clearTimeout(finishTimer);
      }
      finishTimer = setTimeout(finishPlayback, totalDuration + 50);
      rafId = requestAnimationFrame(frame);
    }

    if (spec.timeline && spec.timeline.length) {
      var replay = document.createElement("button");
      replay.type = "button";
      replay.className = "chart-replay";
      replay.textContent = "重播";
      replay.setAttribute("aria-label", "重播这张图的动画");
      replay.addEventListener("click", play);
      replayButton = replay;
      figure.appendChild(replay);
      if (reduceMotion.matches) {
        applyTimeline();
        chart.render();
        setReplayState(false);
      } else {
        play();
      }
    } else {
      chart.render();
    }

    if (window.ResizeObserver) {
      var observer = new ResizeObserver(function () {
        chart.resize();
        chart.render();
      });
      observer.observe(stage);
    }
  }

  var corePromise = null;

  /* 纯逻辑（core.js）必须先加载：图表模块注册时要调 Core.validateSpec。 */
  function ensureCore() {
    if (!corePromise) {
      corePromise = loadScript(CHART_BASE + "core.js");
    }
    return corePromise;
  }

  function bootstrap() {
    var figures = Array.prototype.slice.call(
      document.querySelectorAll(".chart-figure[data-chart]")
    );
    figures.forEach(function (figure) {
      var id = figure.getAttribute("data-chart");
      if (!hasWebGL()) {
        showFallback(figure);
        return;
      }
      ensureCore()
        .then(function () {
          return loadScript(CHART_BASE + "data/" + id + ".js");
        })
        .then(function () {
          return loadScript(CHART_BASE + "charts/" + id + ".js");
        })
        .then(function () {
          var spec = registry[id];
          if (!spec) {
            throw new Error("没有注册图表 " + id);
          }
          return ensureBackend(spec.dim);
        })
        .then(function () {
          mount(figure, id);
        })
        .catch(function (error) {
          console.error("图表 " + id + " 加载失败：", error);
          showFallback(figure, "（交互图表未能加载，已回退到静态图）");
        });
    });
  }

  window.LLMLabChart = { registerChart: registerChart, mountAll: bootstrap };

  /* 主题切换只重绘，不重启时间轴：动画停在当前进度。 */
  window.addEventListener("llmlab:themechange", function () {
    mountedCharts.forEach(function (item) {
      if (!item.figure.isConnected) {
        return;
      }
      if (item.chart.setTheme) {
        item.chart.setTheme();
      } else {
        item.chart.render();
      }
    });
  });

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", bootstrap);
  } else {
    bootstrap();
  }
})();
