"""调试：把图表页里的 console 报错与未捕获异常抓出来，落到 DOM 里再 dump。

用法：
    uv run python scripts/audit/debug_chart.py loss-curves
"""

from __future__ import annotations

import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SITE = ROOT / "docs" / "v2" / "site"

CHROME_CANDIDATES = [
    Path(r"C:\Program Files\Google\Chrome\Application\chrome.exe"),
    Path(r"C:\Program Files (x86)\Google\Chrome\Application\chrome.exe"),
    Path("/usr/bin/google-chrome"),
    Path("/usr/bin/chromium"),
]

TEMPLATE = """<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="UTF-8"><title>debug</title>
<link rel="stylesheet" href="charts/runtime.css"></head>
<body>
<div id="log"></div>
<figure class="chart-figure" data-chart="{chart_id}" data-fallback="diagrams/{chart_id}.svg">
  <div class="chart-stage" role="img" aria-label="debug"></div>
</figure>
<script>
  var LOG = [];
  function push(text) {{ LOG.push(String(text)); document.getElementById("log").textContent = LOG.join("\\n"); }}
  window.addEventListener("error", function (e) {{
    push("ERROR: " + e.message + " @ " + e.filename + ":" + e.lineno + ":" + e.colno);
  }});
  window.addEventListener("unhandledrejection", function (e) {{
    push("REJECT: " + (e.reason && (e.reason.stack || e.reason.message) || e.reason));
  }});
  var origError = console.error;
  console.error = function () {{
    push("console.error: " + Array.prototype.join.call(arguments, " "));
    origError.apply(console, arguments);
  }};
  var origWarn = console.warn;
  console.warn = function () {{
    push("console.warn: " + Array.prototype.join.call(arguments, " "));
    origWarn.apply(console, arguments);
  }};
</script>
<script src="vendor/three.min.js"></script>
<script src="charts/runtime.js"></script>
<script>
  /* file:// 下外部脚本的报错只显示 "Script error."，看不到细节；
     所以把模块源码内联进来跑，try/catch 才能拿到真正的堆栈。 */
  /* 内联的模块副本要等 core.js 加载完再跑，否则会先报一次「core 未定义」的假错。 */
  setTimeout(function () {{
    try {{
      {module}
    }} catch (err) {{
      push("MODULE ERROR: " + (err && (err.stack || err.message) || err));
    }}
  }}, 1500);
  setTimeout(function () {{
    push("HAS_THREE=" + (typeof window.THREE));
    var note = document.querySelector(".chart-fallback-note");
    push("FALLBACK=" + (note ? note.textContent : "none"));
    push("HAS_CORE=" + (typeof window.LLMLabChartCore));
    push("HAS_RUNTIME=" + (typeof window.LLMLabChart));
    push("CANVAS=" + document.querySelectorAll("canvas").length);
  }}, 2500);
</script>
</body>
</html>
"""


def find_chrome() -> Path | None:
    for candidate in CHROME_CANDIDATES:
        if candidate.is_file():
            return candidate
    found = shutil.which("google-chrome") or shutil.which("chromium")
    return Path(found) if found else None


def main() -> int:
    chart_id = sys.argv[1] if len(sys.argv) > 1 else "loss-curves"
    chrome = find_chrome()
    if chrome is None:
        print("找不到 Chrome")
        return 1
    page = SITE / f"_debug_{chart_id}.html"
    module = (ROOT / "docs" / "v2" / "charts" / "charts" / f"{chart_id}.js").read_text(
        encoding="utf-8"
    )
    page.write_text(
        TEMPLATE.format(chart_id=chart_id, module=module),
        encoding="utf-8",
    )
    try:
        result = subprocess.run(
            [
                str(chrome),
                "--headless=new",
                "--disable-gpu",
                "--virtual-time-budget=8000",
                *(["--force-prefers-reduced-motion"] if "--reduced" in sys.argv else []),
                "--dump-dom",
                page.resolve().as_uri(),
            ],
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=120,
        )
    finally:
        page.unlink(missing_ok=True)
    match = re.search(r'<div id="log">(.*?)</div>', result.stdout, re.S)
    print(match.group(1).strip() if match else "(没有捕获到日志)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
