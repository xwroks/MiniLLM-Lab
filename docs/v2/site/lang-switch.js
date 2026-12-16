/*
 * MiniLLM-Lab tutorial / engineering-course language switch helper.
 *
 * Contract (shared with the training console):
 * - localStorage key "llm-lab.lang" stores "zh" (default) or "en".
 * - Chinese pages live at the site root; English pages live under en/ with
 *   the same file names. Every page includes this script in <head>.
 * - On a Chinese page, a saved "en" preference redirects to en/<page>
 *   before content renders, preserving query and hash. English pages stay
 *   English; the switch link sets the preference and navigates directly.
 * - The console reads/writes the same key, so the preference is shared when
 *   the surfaces are served from the same origin.
 */
(function () {
  "use strict";
  var KEY = "llm-lab.lang";
  var root = document.documentElement;
  var lang = (root.getAttribute("lang") || "zh-CN").toLowerCase();
  var isEnglish = lang === "en" || lang.indexOf("en-") === 0;

  function readPreference() {
    try {
      var value = window.localStorage.getItem(KEY);
      return value === "en" || value === "zh" ? value : null;
    } catch (error) {
      return null;
    }
  }

  function writePreference(value) {
    try {
      window.localStorage.setItem(KEY, value);
    } catch (error) {
      /* file:// or privacy mode: navigation still follows the link */
    }
  }

  if (!isEnglish && readPreference() === "en") {
    var name = window.location.pathname.split("/").pop() || "index.html";
    if (name === "") name = "index.html";
    window.location.replace("en/" + name + window.location.search + window.location.hash);
    return;
  }

  document.addEventListener("click", function (event) {
    var target = event.target;
    var link = target && target.closest ? target.closest("a[data-lang-switch]") : null;
    if (!link) return;
    var next = link.getAttribute("data-lang-switch");
    if (next !== "en" && next !== "zh") return;
    writePreference(next);
    var href = link.getAttribute("href") || "";
    if (window.location.hash && href.indexOf("#") < 0) {
      link.setAttribute("href", href + window.location.hash);
    }
  });
})();
