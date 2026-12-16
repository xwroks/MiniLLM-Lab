/* Chart runtime (browser shell).
   Responsibilities: find mount points → lazy-load three.js / data / chart modules → build charts → render on demand.
   It only switches to rAF while the timeline is playing or the user is interacting; it stops when idle (corresponds to gates F13 / F17). */
(function () {
  "use strict";

  var registry = {};
  var mountedCharts = [];
  var SELF = document.currentScript ? document.currentScript.src : "";
  var CHART_BASE = SELF.substring(0, SELF.lastIndexOf("/") + 1);
  /* Site root = the parent of charts/. The runtime lives under site/charts/, while vendor and the figure collection are under site/. */
  var SITE_BASE = CHART_BASE.replace(/charts\/$/, "");
  var reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)");
  var threePromise = null;
  var backendPromises = {};

  window.LLMLabChartData = window.LLMLabChartData || {};

  /* core.js loads asynchronously, so it cannot be captured into a variable when this script runs —
     window.LLMLabChartCore is still undefined at that point. Read it when needed. */
  function core() {
    return window.LLMLabChartCore;
  }

  function registerChart(id, spec) {
    var problems = core().validateSpec(spec);
    if (problems.length) {
      console.error("Chart " + id + " has an invalid spec:", problems);
      return;
    }
    registry[id] = spec;
  }

  function loadScript(src) {
    return new Promise(function (resolve, reject) {
      var script = document.createElement("script");
      script.src = src;
      script.onload = function () { resolve(); };
      script.onerror = function () { reject(new Error("Failed to load: " + src)); };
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

  /* Without WebGL, fall back to the old SVG: static but complete.
     A non-empty reason means "this is not the reader's browser problem; the chart itself failed to load".
     In that case we must say so out loud — a figure is more likely than body text to be taken as fact,
     so silently falling back to the old figure would mislead. */
  function showFallback(figure, reason) {
    var stage = figure.querySelector(".chart-stage");
    var fallback = figure.getAttribute("data-fallback");
    if (!stage || !fallback || stage.querySelector("img")) {
      return;
    }
    var image = document.createElement("img");
    image.src = SITE_BASE + "/" + fallback;
    image.alt = stage.getAttribute("aria-label") || "Static version of the chart";
    /* The old SVG is a 1000×620 canvas; without scaling, the container's overflow:hidden would crop it. */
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
    /* The page may already have loaded three.js via <script> (the site template does).
       Loading another copy would create multiple instances: objects from the two THREE copies would fail instanceof checks.
       So check whether window.THREE exists first. */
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
    /* Series mentioned by a "draw" step in the timeline start at 0 (drawn in by the animation);
       series not mentioned start out complete. */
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
      /* While playing, the button is disabled and its text becomes "Playing";
         only when the animation ends does it return to "Replay". */
      replayButton.disabled = playing;
      replayButton.textContent = playing ? "Playing" : "Replay";
      replayButton.setAttribute(
        "aria-label", playing ? "Animation is playing" : "Replay this chart's animation"
      );
      replayButton.setAttribute("aria-busy", playing ? "true" : "false");
    }

    function finishPlayback() {
      /* rAF may be paused in a background tab; fall back to the total duration so the button is guaranteed to recover. */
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
      replay.textContent = "Replay";
      replay.setAttribute("aria-label", "Replay this chart's animation");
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

  /* The pure logic (core.js) must load first: chart modules call Core.validateSpec when registering. */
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
            throw new Error("No chart registered with id " + id);
          }
          return ensureBackend(spec.dim);
        })
        .then(function () {
          mount(figure, id);
        })
        .catch(function (error) {
          console.error("Chart " + id + " failed to load:", error);
          showFallback(figure, "(Interactive chart failed to load; showing the static fallback)");
        });
    });
  }

  window.LLMLabChart = { registerChart: registerChart, mountAll: bootstrap };

  /* Theme switches only redraw; they do not restart the timeline: the animation stays at its current progress. */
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
