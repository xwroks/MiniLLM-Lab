/* 交互演示的白天 / 夜晚主题：与教程站点共用 localStorage键。
   在样式表之前执行，避免首屏闪白；按钮在 DOM 就绪后注入。 */
(function () {
  "use strict";

  var root = document.documentElement;
  var KEY = "minillm-theme";
  var initial = window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches
    ? "dark"
    : "light";
  try {
    var saved = localStorage.getItem(KEY);
    if (saved === "dark" || saved === "light") {
      initial = saved;
    }
  } catch (error) {
    /* file:// 或隐私模式下 localStorage 可能不可用，跟随系统即可。 */
  }
  var requested = new URLSearchParams(location.search).get("theme");
  if (requested === "dark" || requested === "light") {
    initial = requested;
  }
  root.setAttribute("data-theme", initial);

  function mountToggle() {
    var button = document.createElement("button");
    button.type = "button";
    button.className = "demo-theme-toggle";
    button.innerHTML = '<span class="demo-theme-icon" aria-hidden="true">☾</span>'
      + '<span class="demo-theme-label">深色</span>';
    var wrap = document.querySelector(".wrap") || document.body;
    wrap.insertBefore(button, wrap.firstChild);

    function sync() {
      var dark = root.getAttribute("data-theme") === "dark";
      button.querySelector(".demo-theme-icon").textContent = dark ? "☀" : "☾";
      button.querySelector(".demo-theme-label").textContent = dark ? "浅色" : "深色";
      button.setAttribute("aria-pressed", dark ? "true" : "false");
      button.setAttribute(
        "aria-label", dark ? "切换到浅色主题" : "切换到深色主题"
      );
    }

    button.addEventListener("click", function () {
      var next = root.getAttribute("data-theme") === "dark" ? "light" : "dark";
      root.setAttribute("data-theme", next);
      try {
        localStorage.setItem(KEY, next);
      } catch (error) {
        /* 存不进去也不影响本次切换。 */
      }
      sync();
      window.dispatchEvent(new CustomEvent("llmlab:themechange", {
        detail: { theme: next },
      }));
    });

    sync();
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", mountToggle);
  } else {
    mountToggle();
  }
})();
