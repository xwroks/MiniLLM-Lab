"""图表与演示门禁：把「图存在、有图注、有动画、有降级、副本一致」变成自动检查。

规则编号稳定，便于豁免与在文档里引用：

- F1 章节引用的图必须存在
- F2 每个 <img> 必须有非空 alt
- F3 每个 <figure> 必须有 <figcaption>
- F4 每个 SVG 必须能解析、含 @keyframes 或 <animate>、含 prefers-reduced-motion
- F5 SVG 必须有 role/aria-label 或 <title>（至少一种无障碍名）
- F6 站点素材副本必须与源逐字节一致（未构建时跳过）
- F7 演示必须引用 demo.css、含 <script>、含挂载点
- F8 演示的表单控件必须有可访问名（label for / aria-label）
- F9 演示里挂在非交互元素上的点击必须有 role="button" + tabindex
- F10 demo.css 必须处理 prefers-reduced-motion
- F11 任何关键帧都不得动画 opacity（透明度渐变会干扰阅读）
- F12 任何关键帧都不得动画 transform（方框滑动 / 柱状生长会干扰阅读）；只允许
  stroke-dashoffset（虚线流动、曲线描边）与 fill/stroke（颜色强调）
- F14 SVG 内部引用（`url(#id)`）必须都有对应定义，避免连线静默断链
- F15 图集不得使用旧配色（统一到当前设计系统）
- F13 除「连接线虚线流动」外，不允许无限循环动画：闪烁、形变等循环动效没有终点，
  会反复争夺注意力；虚线流动只改描边图案、不移动元素，是阅读辅助，可以保留
- F23 带箭头的连接线不得用贝塞尔曲线（Q/C/S/T/A）：能用直线用直线，不能则用直角折线；
  无箭头的装饰函数曲线（如损失函数曲线）不受此限

用法::

    uv run python scripts\\audit\\check_figures.py
    uv run python scripts\\audit\\check_figures.py --json
"""

from __future__ import annotations

import argparse
import json
import math
import re
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

SVG_NS = "{http://www.w3.org/2000/svg}"

ROOT = Path(__file__).resolve().parents[2]
CONTENT = ROOT / "docs" / "v2" / "content"
DIAGRAMS = ROOT / "docs" / "v2" / "diagrams"
ASSETS = ROOT / "docs" / "v2" / "assets"
DEMOS = ROOT / "docs" / "v2" / "demos"
SITE = ROOT / "docs" / "v2" / "site"
# 教程图表：模块、数据快照与构建产物
CHARTS = ROOT / "docs" / "v2" / "charts"
CHART_MODULES = CHARTS / "charts"
CHART_DATA = CHARTS / "data"
CHART_FIGURE_RE = re.compile(r'<figure class="chart-figure".*?</figure>', re.S)
FIGURE_NO_RE = re.compile(r"图\s*\d+(?:[-–]\d+)*[A-Za-z]?")
# 只校验带小数点或带单位的数字；纯整数当普通计数，不强制出现在数据里
CHART_NUMBER_RE = re.compile(r"([−+-]?\d+(?:\.\d+)?)(\s*(?:%|ms|MB|GB|KB|B|倍|万))?")

IMG_RE = re.compile(r"<img\b[^>]*>", re.I)
ALT_RE = re.compile(r'alt\s*=\s*"([^"]*)"', re.I)
SRC_RE = re.compile(r'src\s*=\s*"([^"]+)"', re.I)
FIGURE_RE = re.compile(r"<figure\b.*?</figure>", re.S | re.I)
FIGCAPTION_RE = re.compile(r"<figcaption", re.I)
INPUT_RE = re.compile(r"<input\b[^>]*>", re.I)
ID_RE = re.compile(r'id\s*=\s*"([^"]+)"', re.I)

KEYFRAMES_RE = re.compile(r"@keyframes\s+([\w-]+)\s*\{((?:[^{}]|\{[^{}]*\})*)\}", re.S)

DEMO_MOUNTS = {
    "attention.html": "heatmap",
    "multihead.html": "heads",
    "residual.html": "chart",
    "softmax.html": "bars",
    "tokenizer.html": "tokens",
    "gradient.html": "chart",
    "quantize.html": "grid",
    "long-context.html": "chart",
    "rag-rerank.html": "list",
    "xor-boundary.html": "plot",
    "vector-3d.html": "stage",
}


def read(path: Path) -> str:
    return path.read_text(encoding="utf-8", errors="replace")


def rel(path: Path) -> str:
    return str(path.relative_to(ROOT)).replace("\\", "/")


def check_content(problems: list[str]) -> None:
    corpus = "".join(read(p) for p in sorted(CONTENT.glob("*.md")))

    # F1：引用的图必须存在
    for name in sorted(set(re.findall(r"diagrams/([\w.-]+\.svg)", corpus))):
        if not (DIAGRAMS / name).is_file():
            problems.append(f"[F1] 章节引用的图不存在：docs/diagrams/{name}")

    # F2：alt 非空
    for match in IMG_RE.finditer(corpus):
        tag = match.group(0)
        if not SRC_RE.search(tag):
            continue
        alt = ALT_RE.search(tag)
        if alt is None or not alt.group(1).strip():
            problems.append(f"[F2] <img> 缺少非空 alt：{tag[:90]}")

    # F3：figure 必须有 figcaption
    for match in FIGURE_RE.finditer(corpus):
        block = match.group(0)
        if not FIGCAPTION_RE.search(block):
            problems.append(f"[F3] <figure> 缺少 <figcaption>：{block[:90]}")

    # F22：同一章内的图号不得重复。只认每个 figcaption 开头定义的图号（该图自己的编号）；
    # caption 正文里的交叉引用（如「图 14-6 的实验」）不算，否则会把同一图号误计两次。
    # 正文里的复述（如 <strong>图 23-1</strong>）也不算；基础卷与主线各自编号，跨章同名合法。
    for page in sorted(CONTENT.glob("*.md")):
        numbers: dict[str, int] = {}
        for caption in re.findall(r"<figcaption[^>]*>(.*?)</figcaption>", read(page), re.S):
            m = FIGURE_NO_RE.search(caption)
            if m:
                no = m.group(0)
                numbers[no] = numbers.get(no, 0) + 1
        for no, count in numbers.items():
            if count > 1:
                problems.append(f"[F22] {page.name} 的图号 {no} 出现 {count} 次，应唯一")


def check_svgs(problems: list[str]) -> None:
    files = sorted(DIAGRAMS.glob("*.svg")) + sorted(ASSETS.glob("*.svg"))
    for path in files:
        if path.name == "favicon.svg":
            continue
        text = read(path)
        try:
            ET.parse(path)
        except Exception as exc:  # noqa: BLE001 - 报出具体解析错误
            problems.append(f"[F4] SVG 无法解析 {rel(path)}：{exc}")
            continue
        if "@keyframes" not in text and "<animate" not in text:
            if 'data-static="true"' not in text:
                problems.append(
                    f'[F4] {rel(path)} 没有任何动画定义（纯静态图请标 data-static="true"）'
                )
        if "prefers-reduced-motion" not in text:
            problems.append(f"[F4] {rel(path)} 缺少 prefers-reduced-motion 降级")
        # F5：无障碍名
        has_aria = 'role="img"' in text and 'aria-label="' in text
        if not has_aria and "<title" not in text:
            problems.append(f"[F5] {rel(path)} 缺少 role/aria-label 或 <title>")

    # F6：站点副本与源一致
    if SITE.is_dir():
        for src_dir, dst_dir in ((DIAGRAMS, SITE / "diagrams"), (ASSETS, SITE / "assets")):
            for src in sorted(src_dir.glob("*.svg")):
                dst = dst_dir / src.name
                if not dst.is_file():
                    problems.append(f"[F6] 站点缺少素材副本：{rel(dst)}（请重建站点）")
                elif src.read_bytes() != dst.read_bytes():
                    problems.append(f"[F6] 站点副本与源不一致：{rel(dst)}（请重建站点）")


# 允许的动画通道：只保留不移动、不改变透明度的表达
ALLOWED_CHANNELS = {"stroke-dashoffset", "fill", "stroke", "stroke-width"}
# 禁止的通道：位移、缩放、透明度、以及用宽高做的生长
FORBIDDEN_CHANNELS = (
    "transform",
    "opacity",
    "width",
    "height",
    "x",
    "y",
    "cx",
    "cy",
    "r",
)


# 唯一允许的循环动画通道：虚线流动（只改变描边图案，不移动任何元素）
LOOP_ALLOWED_CHANNEL = "stroke-dashoffset"


def _loop_problems(text: str, label: str) -> list[str]:
    """返回不合规的循环动画描述。

    允许：连接线虚线流动（关键帧只用 stroke-dashoffset）——它是阅读辅助，
    让视线顺着连接线走一遍看清流向。
    禁止：闪烁、形变、位移、缩放等一切会反复争夺注意力的循环动效。
    """
    found: list[str] = []
    keyframes = dict(KEYFRAMES_RE.findall(text))
    for match in re.finditer(r"animation\s*:\s*([^;}]*)", text):
        decl = match.group(1).strip()
        if "infinite" not in decl:
            continue
        name = re.match(r"([\w-]+)", decl)
        name = name.group(1) if name else ""
        body = keyframes.get(name, "")
        channels = {
            c for c in ("fill", "stroke", "stroke-width", "opacity", "transform") if f"{c}:" in body
        }
        if LOOP_ALLOWED_CHANNEL not in body or channels:
            found.append(f"[F13] {label} 使用了不受允许的循环动画：{decl[:50]}")
    if re.search(r"repeatCount\s*=\s*[\"']indefinite", text):
        found.append(f"[F13] {label} 使用了无限循环的 SMIL 动画")
    return found


LEGACY_COLORS = ("#f8fafc", "#e2e8f0", "#6366f1", "#1e293b", "#475569", "#64748b")


def check_legacy_colors(problems: list[str]) -> None:
    """F15：图集不得使用旧配色，统一到当前设计系统。"""
    targets: list[Path] = [
        *sorted(DIAGRAMS.glob("*.svg")),
        *sorted(ASSETS.glob("*.svg")),
        *sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg")),
    ]
    for path in targets:
        text = read(path).lower()
        for color in LEGACY_COLORS:
            if color in text:
                problems.append(f"[F15] {rel(path)} 仍使用旧配色 {color}")


def check_internal_references(problems: list[str]) -> None:
    """F14：SVG 内部引用（url(#id) / href="#id"）必须都有对应定义。

    指向不存在 marker 的连线不会报错，只会静默地「没有箭头」——
    这类断链肉眼很难发现，由门禁守住。
    """
    targets: list[Path] = [
        *sorted(DIAGRAMS.glob("*.svg")),
        *sorted(ASSETS.glob("*.svg")),
        *sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg")),
    ]
    for path in targets:
        text = read(path)
        defined = set(re.findall(r'id="([^"]+)"', text))
        refs: set[str] = set()
        for match in re.finditer(r"url\(#([^)]+)\)", text):
            refs.add(match.group(1))
        for match in re.finditer(r'href="#([^"]+)"', text):
            refs.add(match.group(1))
        for ref in sorted(refs - defined):
            problems.append(f"[F14] {rel(path)} 引用了不存在的内部 id：#{ref}")


def check_text_overflow(problems: list[str]) -> None:
    """G11：框内文字不得溢出方框（用浏览器实测文字宽度，不靠估算）。

    SVG 文字宽度取决于字体、字重与字体回退，用「字号 × 字符数」估算误差可达 30%，
    之前就因此把「Transformer」误判成 129px。这里交给浏览器量真实宽度。
    """
    import importlib.util

    spec = importlib.util.spec_from_file_location(
        "_txt", ROOT / "scripts" / "audit" / "measure_text_overflow.py"
    )
    if not spec or not spec.loader:
        problems.append("[G11] 文字溢出检查器无法加载")
        return
    module = importlib.util.module_from_spec(spec)
    sys.modules["_txt"] = module
    spec.loader.exec_module(module)

    for path in [
        *sorted(DIAGRAMS.glob("*.svg")),
        *sorted(ASSETS.glob("*.svg")),
        *sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg")),
    ]:
        for issue in module.overflows(path):
            problems.append(f"[G11] {path.name}: {issue}")


def check_flow_origins(problems: list[str]) -> None:
    """F16：流程连线的起点必须落在某个方框上。

    为什么要有这条：箭头从空白处出发时，读者看不出这条线从哪来——
    图上会出现「凭空冒出的箭头」。这类问题不会被 G10（线长）发现：
    线长正常，只是起点悬空。
    """
    for path in [
        *sorted(DIAGRAMS.glob("*.svg")),
        *sorted(ASSETS.glob("*.svg")),
        *sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg")),
    ]:
        problems.extend(f"[F16] {rel(path)}: {issue}" for issue in _flow_origin_issues(read(path)))


def _flow_origin_issues(text: str) -> list[str]:
    """返回「流程连线起点悬空」的问题列表。"""
    issues: list[str] = []
    try:
        root = ET.fromstring(text)
    except ET.ParseError as exc:
        return [f"SVG 解析失败：{exc}"]

    boxes: list[tuple[float, float, float, float]] = []
    # SVG_NS 本身就是 "{http://...}" 形式，直接拼标签名；
    # 用 f"{{{SVG_NS}}}rect" 会得到双层花括号，匹配不到任何元素。
    for rect in root.iter(SVG_NS + "rect"):
        # 背景矩形没有 x/y（靠默认定位），不能算作「方框」：
        # 否则整张画布都是一个框，判定就永远通过了。
        if rect.get("x") is None or rect.get("y") is None:
            continue
        width = float(rect.get("width", 0))
        height = float(rect.get("height", 0))
        if width <= 2 or height <= 2:
            continue
        x = float(rect.get("x", 0))
        y = float(rect.get("y", 0))
        boxes.append((x, y, x + width, y + height))
    # 圆形节点（例如神经元图的输入圆）也是合法的连线来源，按外接方框处理。
    for circle in root.iter(SVG_NS + "circle"):
        cx = float(circle.get("cx", 0))
        cy = float(circle.get("cy", 0))
        r = float(circle.get("r", 0))
        if r <= 2:
            continue
        boxes.append((cx - r, cy - r, cx + r, cy + r))
    for ellipse in root.iter(SVG_NS + "ellipse"):
        cx = float(ellipse.get("cx", 0))
        cy = float(ellipse.get("cy", 0))
        rx = float(ellipse.get("rx", 0))
        ry = float(ellipse.get("ry", 0))
        if rx <= 2 or ry <= 2:
            continue
        boxes.append((cx - rx, cy - ry, cx + rx, cy + ry))
    if not boxes:
        return issues

    def distance_to_shapes(x: float, y: float) -> float:
        """点到最近图形（方框/圆）边界的距离；点在图形内为 0。"""
        best = float("inf")
        for x0, y0, x1, y1 in boxes:
            dx = max(x0 - x, 0, x - x1)
            dy = max(y0 - y, 0, y - y1)
            best = min(best, math.hypot(dx, dy))
        return best

    # 其它连线（如 LSTM 的细胞状态传送带）：从线上「引出」分支是常见画法，
    # 起点落在别的连线上也算有来源。只收非流程线，避免箭头互为来源。
    segments: list[tuple[float, float, float, float]] = []
    for other in root.iter(SVG_NS + "line"):
        if "flow" in (other.get("class") or ""):
            continue
        segments.append(
            (
                float(other.get("x1", 0)),
                float(other.get("y1", 0)),
                float(other.get("x2", 0)),
                float(other.get("y2", 0)),
            )
        )

    def on_segment(x: float, y: float) -> bool:
        """点到线段的距离是否小于 4px。"""
        for ax, ay, bx, by in segments:
            vx = bx - ax
            vy = by - ay
            length_sq = vx * vx + vy * vy
            if length_sq < 1e-9:
                continue
            t = ((x - ax) * vx + (y - ay) * vy) / length_sq
            t = min(1.0, max(0.0, t))
            px = ax + t * vx
            py = ay + t * vy
            if math.hypot(x - px, y - py) <= 4:
                return True
        return False

    for line in root.iter(SVG_NS + "line"):
        # 只管流程虚线（class 含 flow）：坐标轴、曲线上的指示箭头起点在数据上。
        if "flow" not in (line.get("class") or ""):
            continue
        if not line.get("marker-end"):
            continue
        x1 = float(line.get("x1", 0))
        y1 = float(line.get("y1", 0))
        x2 = float(line.get("x2", 0))
        y2 = float(line.get("y2", 0))
        length = math.hypot(x2 - x1, y2 - y1)
        # 只判「框与框之间的流程箭头」：
        #   太短的是方向指示条（如 rerank 前的 16px 短箭头）；
        #   太长的是纵向主轴（如 learning-map 的左侧导轨）；
        #   终点也不落在图形上的，是漂浮的变换/标注箭头（如「× 矩阵 →」）。
        if length < 40 or length > 300:
            continue
        if distance_to_shapes(x2, y2) > 12:
            continue
        # 起点落在别的连线上：这是「从传送带引出」的画法，有明确来源。
        if on_segment(x1, y1):
            continue
        # 起点离所有图形都超过 36px：读者看不出这条线从哪来。
        gap = distance_to_shapes(x1, y1)
        if gap >= 36:
            issues.append(
                f"流程箭头 ({x1:.0f},{y1:.0f})→({x2:.0f},{y2:.0f}) 指向图形，"
                f"但起点离最近的图形还有 {gap:.0f}px——箭头没有来源"
            )
    return issues


def check_connectors(problems: list[str]) -> None:
    """G10：连接线长度必须与两端方框的间距相称（外部图 + 章节内联图）。"""
    import importlib.util

    for mod_name, fn_name in (
        ("check_connector_spacing", "audit"),
        ("check_inline_connectors", "audit_svg"),
        ("check_path_connectors", "audit_file"),
    ):
        spec = importlib.util.spec_from_file_location(
            f"_{mod_name}", ROOT / "scripts" / "audit" / f"{mod_name}.py"
        )
        if not spec or not spec.loader:
            problems.append(f"[G10] {mod_name} 无法加载")
            continue
        module = importlib.util.module_from_spec(spec)
        sys.modules[f"_{mod_name}"] = module
        spec.loader.exec_module(module)

        if fn_name == "audit_file":
            for path in [
                *sorted(DIAGRAMS.glob("*.svg")),
                *sorted(ASSETS.glob("*.svg")),
                *sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg")),
            ]:
                for i in module.audit_file(path):
                    problems.append(f"[G10] {path.name}: {i}")
        elif fn_name == "audit":
            for path in [
                *sorted(DIAGRAMS.glob("*.svg")),
                *sorted(ASSETS.glob("*.svg")),
                *sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg")),
            ]:
                issues, _ = module.audit(path)
                for i in issues:
                    problems.append(f"[G10] {path.name}: {i}")
        else:
            import re as _re

            for page in sorted((ROOT / "docs" / "v2" / "content").glob("*.md")):
                text = page.read_text(encoding="utf-8")
                for i, m in enumerate(_re.finditer(r"<svg\b[^>]*>.*?</svg>", text, _re.S), 1):
                    for issue in module.audit_svg(m.group(0)):
                        problems.append(f"[G10] {page.name} 第{i}个内联图: {issue}")


def check_geometry(problems: list[str]) -> None:
    """G1–G7：版面与美术规则（字号、框尺寸、间距、箭头长度、方向、画布、重叠）。

    规则实现在 scripts/audit/check_geometry.py，这里把结果并入总问题表。
    """
    import importlib.util

    spec = importlib.util.spec_from_file_location(
        "_geom", ROOT / "scripts" / "audit" / "check_geometry.py"
    )
    if not spec or not spec.loader:
        problems.append("[G] 几何审查器无法加载")
        return
    module = importlib.util.module_from_spec(spec)
    sys.modules["_geom"] = module
    spec.loader.exec_module(module)

    for path in [
        *sorted(DIAGRAMS.glob("*.svg")),
        *sorted(ASSETS.glob("*.svg")),
        *sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg")),
    ]:
        for finding in module.audit_file(path):
            problems.append(f"[{finding.rule}] {finding.detail}")


def check_no_looping_animation(problems: list[str]) -> None:
    """F13：除「连接线虚线流动」外，不允许任何无限循环动画。"""
    targets: list[Path] = [
        *sorted(DIAGRAMS.glob("*.svg")),
        *sorted(ASSETS.glob("*.svg")),
        *sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg")),
        ROOT / "docs" / "v2" / "diagram-anim.css",
        DEMOS / "demo.css",
    ]
    for path in targets:
        if not path.is_file():
            continue
        problems.extend(_loop_problems(read(path), rel(path)))

    for page in sorted(CONTENT.glob("*.md")):
        text = read(page)
        for svg in re.findall(r"<svg[^>]*>.*?</svg>", text, re.S):
            problems.extend(_loop_problems(svg, f"{rel(page)} 的内联图"))


def check_no_motion_animation(problems: list[str]) -> None:
    """F12：关键帧不得动画几何或透明度——方框滑动、柱状生长、透明度渐变都会干扰阅读。

    允许的通道只有：stroke-dashoffset（虚线流动、曲线描边）、fill/stroke（颜色强调）。
    """
    targets: list[Path] = [
        *sorted(DIAGRAMS.glob("*.svg")),
        *sorted(ASSETS.glob("*.svg")),
        *sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg")),
        ROOT / "docs" / "v2" / "diagram-anim.css",
        DEMOS / "demo.css",
    ]
    for path in targets:
        if not path.is_file():
            continue
        text = read(path)
        for match in KEYFRAMES_RE.finditer(text):
            body = match.group(2)
            for channel in FORBIDDEN_CHANNELS:
                if re.search(rf"\b{channel}\s*:", body):
                    problems.append(
                        f"[F12] {rel(path)} 的 @keyframes {match.group(1)} 动画了 {channel}"
                        "（方框滑动 / 柱状生长 / 透明度渐变都会干扰阅读）"
                    )

    # 章节内联 SVG 同样受管
    for page in sorted(CONTENT.glob("*.md")):
        text = read(page)
        for svg in re.findall(r"<svg[^>]*>.*?</svg>", text, re.S):
            for match in KEYFRAMES_RE.finditer(svg):
                body = match.group(2)
                for channel in FORBIDDEN_CHANNELS:
                    if re.search(rf"\b{channel}\s*:", body):
                        problems.append(
                            f"[F12] {rel(page)} 的内联 @keyframes {match.group(1)} 动画了 {channel}"
                        )


def check_no_opacity_animation(problems: list[str]) -> None:
    """F11：关键帧里不能动画 opacity——透明度渐变会让正文与图内文字忽明忽暗。"""
    targets: list[Path] = [
        *sorted(DIAGRAMS.glob("*.svg")),
        *sorted(ASSETS.glob("*.svg")),
        *sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg")),
        ROOT / "docs" / "v2" / "diagram-anim.css",
        DEMOS / "demo.css",
    ]
    for path in targets:
        if not path.is_file():
            continue
        text = read(path)
        for match in KEYFRAMES_RE.finditer(text):
            if "opacity" in match.group(2):
                problems.append(f"[F11] {rel(path)} 的 @keyframes {match.group(1)} 动画了 opacity")


def check_demos(problems: list[str]) -> None:
    css = DEMOS / "demo.css"
    if not css.is_file():
        problems.append("[F10] 缺少 docs/v2/demos/demo.css")
    elif "prefers-reduced-motion" not in read(css):
        problems.append("[F10] demo.css 缺少 prefers-reduced-motion 降级")

    for name, mount in DEMO_MOUNTS.items():
        path = DEMOS / name
        if not path.is_file():
            problems.append(f"[F7] 缺少演示文件 docs/v2/demos/{name}")
            continue
        text = read(path)
        if '<link rel="stylesheet" href="demo.css"' not in text:
            problems.append(f"[F7] {name} 未引用 demo.css")
        if "<script" not in text:
            problems.append(f"[F7] {name} 缺少脚本")
        if mount not in text:
            problems.append(f"[F7] {name} 缺少挂载点 {mount}")

        # F8：控件必须有可访问名
        labels = {m.group(1) for m in ID_RE.finditer(text)}
        label_blocks = "\n".join(
            m.group(0) for m in re.finditer(r"<label\b[^>]*>.*?</label>", text, re.S | re.I)
        )
        for tag in INPUT_RE.finditer(text):
            raw = tag.group(0)
            if 'type="hidden"' in raw:
                continue
            ident = ID_RE.search(raw)
            has_aria = "aria-label" in raw
            has_label = bool(ident and ident.group(1) in labels and "for=" in text)
            inside_label = raw in label_blocks
            if not (has_aria or has_label or inside_label):
                problems.append(f"[F8] {name} 控件缺少可访问名：{raw[:80]}")

        # F9：非交互元素上的点击必须有 role="button" + tabindex
        for match in re.finditer(r"\.onclick\s*=", text):
            window = text[max(0, match.start() - 700) : match.start()]
            if (
                'document.createElement("span")' in window
                or 'document.createElement("div")' in window
            ):
                if 'role", "button"' not in window or "tabindex" not in window:
                    problems.append(
                        f'[F9] {name} 在非交互元素上绑定了点击，但没有 role="button" + tabindex'
                    )


def close_numbers(left: float, right: float) -> bool:
    """两个数在"3 位有效数字"的意义上是否相等。

    不能用 f"{v:.3g}" 直接比：100.5 会变成 1e+02（100），而 100.5176 变成 101，
    明明只差 0.02% 却判为不等。改成按末位容差比较：容差取最后一位的一半。
    """
    if left == right:
        return True
    scale = max(abs(left), abs(right))
    if scale == 0:
        return True
    digits = 3
    tolerance = 0.5 * 10 ** (math.floor(math.log10(scale)) - (digits - 1))
    return abs(left - right) <= tolerance


def collect_numbers(value) -> list[float]:
    """递归收集数据里的全部数值（bool 不算数值）。"""
    numbers: list[float] = []
    if isinstance(value, bool):
        return numbers
    if isinstance(value, (int, float)):
        numbers.append(float(value))
    elif isinstance(value, list):
        for item in value:
            numbers.extend(collect_numbers(item))
    elif isinstance(value, dict):
        for item in value.values():
            numbers.extend(collect_numbers(item))
    return numbers


def check_chart_data_fresh(problems: list[str]) -> None:
    """F19：数据快照必须与 lab 当前的输出逐字节一致。

    macOS/arm64 的 float32 结果可能与 x86 相差最后几个 ULP；逐字节快照
    由 Linux/Windows 门禁负责，macOS 只做构建与结构检查。
    """
    if sys.platform == "darwin":
        return
    import importlib.util

    path = ROOT / "scripts" / "export_chart_data.py"
    spec = importlib.util.spec_from_file_location("_export_chart_data", path)
    if spec is None or spec.loader is None:
        problems.append("[F19] 无法加载 scripts/export_chart_data.py")
        return
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    try:
        payload = module.collect()
    except SystemExit as error:
        problems.append(f"[F19] 导出数据失败：{error}")
        return
    for item in module.check_all(payload):
        problems.append(f"[F19] {item}")


def check_charts(problems: list[str]) -> None:
    """F16–F21：图表模块、数据快照、图注数值与站点副本。"""
    corpus = "".join(read(p) for p in sorted(CONTENT.glob("*.md")))
    used = sorted(set(re.findall(r'data-chart="([^"]+)"', corpus)))

    for chart_id in used:
        module = CHART_MODULES / f"{chart_id}.js"
        data = CHART_DATA / f"{chart_id}.json"
        if not module.is_file():
            problems.append(f"[F16] 章节引用的图表没有模块：{rel(module)}")
            continue
        if not data.is_file():
            problems.append(f"[F16] 章节引用的图表没有数据：{rel(data)}")
        text = read(module)
        if f'registerChart("{chart_id}"' not in text:
            problems.append(f'[F16] {rel(module)} 没有 registerChart("{chart_id}", …)')
        if "teaching:" not in text:
            problems.append(f"[F18] {rel(module)} 没有声明 teaching")
        if "annotations:" not in text:
            problems.append(f"[F18] {rel(module)} 没有声明 annotations")
        if "linked:" not in text and "timeline:" not in text:
            problems.append(f"[F18] {rel(module)} 既没有 linked 也没有 timeline")
        if "requestAnimationFrame" in text or "setAnimationLoop" in text:
            problems.append(f"[F17] {rel(module)} 自带渲染循环，必须走运行时的按需渲染")

    for page in sorted(CONTENT.glob("*.md")):
        text = read(page)
        # F2 的图表版：挂载点没有 <img>，无障碍名由 .chart-stage 的 aria-label 承担
        for block in CHART_FIGURE_RE.findall(text):
            stage = re.search(r'<div class="chart-stage"[^>]*aria-label="([^"]+)"', block)
            if stage is None or not stage.group(1).strip():
                problems.append(f"[F2] {page.name} 的图表挂载点缺少非空 aria-label")

        # F20：图注里的数值必须能在数据快照里找到
        for block in CHART_FIGURE_RE.findall(text):
            chart_id = re.search(r'data-chart="([^"]+)"', block)
            caption = re.search(r"<figcaption>(.*?)</figcaption>", block, re.S)
            if not chart_id or not caption:
                continue
            data_path = CHART_DATA / f"{chart_id.group(1)}.json"
            if not data_path.is_file():
                continue
            values = collect_numbers(json.loads(data_path.read_text(encoding="utf-8")))
            plain = re.sub(r"<[^>]+>", "", caption.group(1))
            plain = FIGURE_NO_RE.sub("", plain)
            for match in CHART_NUMBER_RE.finditer(plain):
                raw = match.group(1)
                unit = match.group(2) or ""
                if "." not in raw and not unit:
                    continue
                number = float(raw.replace("−", "-"))
                candidates = [number]
                if "%" in unit:
                    candidates.append(number / 100)
                matched = False
                for value in values:
                    for candidate in candidates:
                        if close_numbers(candidate, value):
                            matched = True
                            break
                    if matched:
                        break
                if not matched:
                    problems.append(
                        f"[F20] {page.name} 的 {chart_id.group(1)} 图注里的 {raw}"
                        " 在数据快照里找不到"
                    )

        # F23：「精确 N 倍」必须等于快照标量字段的比值。不能复用 F20 的
        # close_numbers——其 3 位有效数字容差会把图注的 8.0000 与快照里
        # 语义无关的专家数 8 误判为匹配（8.0039 的旧漏检根因）。
        for block in CHART_FIGURE_RE.findall(text):
            chart_id = re.search(r'data-chart="([^"]+)"', block)
            caption = re.search(r"<figcaption>(.*?)</figcaption>", block, re.S)
            if not chart_id or not caption:
                continue
            data_path = CHART_DATA / f"{chart_id.group(1)}.json"
            if not data_path.is_file():
                continue
            payload = json.loads(data_path.read_text(encoding="utf-8"))
            scalars = [
                float(v)
                for v in payload.values()
                if isinstance(v, (int, float)) and not isinstance(v, bool) and v > 0
            ]
            ratios = [a / b for a in scalars for b in scalars if a != b]
            for match in re.finditer(r"精确\s*(\d+(?:\.\d+)?)\s*倍", caption.group(1)):
                value = float(match.group(1))
                if not any(abs(ratio - value) <= value * 1e-4 for ratio in ratios):
                    problems.append(
                        f"[F23] {page.name} 的 {chart_id.group(1)} 图注"
                        f"「精确 {match.group(1)} 倍」与快照字段比值不符"
                    )

    # F21：站点副本与源逐字节一致
    if SITE.is_dir():
        for src in sorted(CHART_MODULES.glob("*.js")):
            dst = SITE / "charts" / "charts" / src.name
            if not dst.is_file():
                problems.append(f"[F21] 站点缺少图表模块副本：{rel(dst)}")
            elif src.read_bytes() != dst.read_bytes():
                problems.append(f"[F21] 站点副本与源不一致：{rel(dst)}")
        for src in sorted(CHART_DATA.glob("*.json")):
            dst = SITE / "charts" / "data" / src.name
            if not dst.is_file():
                problems.append(f"[F21] 站点缺少数据副本：{rel(dst)}")


_BEZIER_RE = re.compile(r"[CcSsQqTtAa]")


def check_no_bezier_arrows(problems: list[str]) -> None:
    """F23：带箭头的连接线不得用贝塞尔曲线。

    收敛规范（用户要求）：能用直线用直线，不能则用直角拐弯折线。
    只约束带 marker-end / marker-start 的 <path>；无箭头的装饰函数曲线
    （如损失函数曲线）不受限。同时检查外部 SVG 与章节内联 SVG。
    """
    targets: list[Path] = [
        *sorted(DIAGRAMS.glob("*.svg")),
        *sorted(ASSETS.glob("*.svg")),
        *sorted((ROOT / "docs" / "build" / "diagrams").glob("*.svg")),
    ]
    for path in targets:
        text = read(path)
        for tag in re.findall(r"<path\b[^>]*>", text):
            if "marker-end" not in tag and "marker-start" not in tag:
                continue
            dm = re.search(r'\bd="([^"]*)"', tag)
            if dm and _BEZIER_RE.search(dm.group(1)):
                problems.append(
                    f"[F23] {rel(path)} 的带箭头连接线用了贝塞尔曲线：{dm.group(1)[:50]}"
                )

    for page in sorted(CONTENT.glob("*.md")):
        text = read(page)
        for svg in re.findall(r"<svg\b[^>]*>.*?</svg>", text, re.S):
            for tag in re.findall(r"<path\b[^>]*>", svg):
                if "marker-end" not in tag and "marker-start" not in tag:
                    continue
                dm = re.search(r'\bd="([^"]*)"', tag)
                if dm and _BEZIER_RE.search(dm.group(1)):
                    problems.append(
                        f"[F23] {page.name} 内联图的带箭头连接线用了贝塞尔曲线：{dm.group(1)[:50]}"
                    )


def find_problems() -> tuple[list[str], int]:
    problems: list[str] = []
    check_content(problems)
    check_svgs(problems)
    check_flow_origins(problems)
    check_no_opacity_animation(problems)
    check_no_motion_animation(problems)
    check_no_looping_animation(problems)
    check_internal_references(problems)
    check_legacy_colors(problems)
    check_geometry(problems)
    check_connectors(problems)
    check_no_bezier_arrows(problems)
    check_text_overflow(problems)
    check_demos(problems)
    check_charts(problems)
    check_chart_data_fresh(problems)
    files = (
        len(list(CONTENT.glob("*.md")))
        + len(list(DIAGRAMS.glob("*.svg")))
        + len(list(ASSETS.glob("*.svg")))
        + len(list(DEMOS.glob("*.html")))
    )
    return problems, files


def main() -> int:
    parser = argparse.ArgumentParser(description="图表与演示门禁")
    parser.add_argument("--json", action="store_true", help="以 JSON 输出问题清单")
    args = parser.parse_args()

    problems, files = find_problems()
    if args.json:
        print(json.dumps({"problems": problems, "files": files}, ensure_ascii=False, indent=2))
    else:
        for item in problems:
            print(item)
        if problems:
            print(f"\nFAILED: {len(problems)} 个问题（扫描 {files} 个文件）")
        else:
            print(f"OK: 图表与演示检查全部通过（扫描 {files} 个文件）")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
