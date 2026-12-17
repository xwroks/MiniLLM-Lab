/* Light / dark theme for interactive demos: shares the localStorage key with the tutorial site.
   Runs before the stylesheet to avoid a white flash on first paint; the button is injected once the DOM is ready. */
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
    /* Under file:// or private mode, localStorage may be unavailable; just follow the system theme. */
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
      + '<span class="demo-theme-label">Dark</span>';
    var wrap = document.querySelector(".wrap") || document.body;
    wrap.insertBefore(button, wrap.firstChild);

    function sync() {
      var dark = root.getAttribute("data-theme") === "dark";
      button.querySelector(".demo-theme-icon").textContent = dark ? "☀" : "☾";
      button.querySelector(".demo-theme-label").textContent = dark ? "Light" : "Dark";
      button.setAttribute("aria-pressed", dark ? "true" : "false");
      button.setAttribute(
        "aria-label", dark ? "Switch to light theme" : "Switch to dark theme"
      );
    }

    button.addEventListener("click", function () {
      var next = root.getAttribute("data-theme") === "dark" ? "light" : "dark";
      root.setAttribute("data-theme", next);
      try {
        localStorage.setItem(KEY, next);
      } catch (error) {
        /* Failing to save does not affect this switch. */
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
